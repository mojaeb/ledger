package services

import (
	"errors"
	"fmt"
	"time"

	"goledger/goledger-core/models"
	"goledger/goledger-core/schemaHelper"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var (
	ErrInvalidInstallmentContract = errors.New("invalid installment contract: direction, person, plan and (when given) a matching unlinked invoice are required")
	ErrInstallmentPaymentInvalid  = errors.New("the payment does not exist, belongs to another person, or has not enough unallocated money")
	ErrContractHasPayments        = errors.New("an installment contract with payments cannot be deleted")
	ErrContractNotActive          = errors.New("the installment contract is not active")
)

// InstallmentService manages credit sales/purchases. The invoice journal already debits/credits the person
// for the whole amount; the contract only plans the settlement. Interest is booked once when the contract is
// created. Payments are real payments/receipts (phase 3) that are linked to installments here.
type InstallmentService struct {
	DB *gorm.DB
}

func NewInstallmentService(db *gorm.DB) *InstallmentService {
	return &InstallmentService{DB: db}
}

func contractParams(c *models.InstallmentContract) ScheduleParams {
	first := time.Time{}
	if c.StartDate != nil {
		first = *c.StartDate
	}
	return ScheduleParams{Total: c.TotalAmount, DownPayment: c.DownPayment, Count: c.Count, IntervalDays: c.IntervalDays,
		InterestPercent: c.InterestPercent, Method: c.InterestMethod, FirstDue: first}
}

// Preview calculates the table without saving anything.
func (s *InstallmentService) Preview(c *models.InstallmentContract) (*Schedule, error) {
	return BuildInstallmentSchedule(contractParams(c))
}

// Create saves the contract with its items. When the plan has interest, its journal is created in the same
// transaction; without the configured account the whole creation is rejected instead of skipping the interest.
func (s *InstallmentService) Create(tenantID int64, bookID uint64, c *models.InstallmentContract) error {
	if c == nil || (c.Direction != models.InstallmentReceivable && c.Direction != models.InstallmentPayable) || c.PersonId == 0 {
		return ErrInvalidInstallmentContract
	}
	tx := schemaHelper.Start(s.DB, tenantID)
	var person models.ExtraAccount
	if err := tx.First(&person, c.PersonId).Error; err != nil {
		schemaHelper.Rollback(tx)
		return err
	}
	if c.InvoiceId > 0 {
		var invoice models.Invoice
		if err := tx.Where("book_id = ?", bookID).First(&invoice, c.InvoiceId).Error; err != nil {
			schemaHelper.Rollback(tx)
			return err
		}
		wantSale := c.Direction == models.InstallmentReceivable
		isSale := invoice.InvoiceType == models.InvoiceTypeSale
		isPurchase := invoice.InvoiceType == models.InvoiceTypePurchase
		if invoice.PersonId != c.PersonId || (wantSale && !isSale) || (!wantSale && !isPurchase) {
			schemaHelper.Rollback(tx)
			return ErrInvalidInstallmentContract
		}
		var linked int64
		if err := tx.Model(&models.InstallmentContract{}).Where("invoice_id = ?", c.InvoiceId).Count(&linked).Error; err != nil {
			schemaHelper.Rollback(tx)
			return err
		}
		if linked > 0 {
			schemaHelper.Rollback(tx)
			return ErrInvalidInstallmentContract
		}
		c.TotalAmount = invoice.Amount // the contract always settles exactly the invoice amount
	}
	schedule, err := BuildInstallmentSchedule(contractParams(c))
	if err != nil {
		schemaHelper.Rollback(tx)
		return err
	}

	c.ID, c.BookId, c.Status, c.Version, c.JournalId = 0, bookID, models.InstallmentActive, 1, 0
	c.InterestAmount = schedule.Interest
	c.Items = nil
	for _, it := range schedule.Items {
		due := it.DueDate
		c.Items = append(c.Items, &models.InstallmentItem{Seq: it.Seq, DueDate: &due, Amount: it.Amount,
			Status: models.InstallmentItemPending, BookId: bookID})
	}

	if schedule.Interest > 0 {
		setting, err := NewSettingService(tx).FindByTenantId(uint(tenantID))
		if err != nil || setting == nil {
			schemaHelper.Rollback(tx)
			if err == nil {
				err = ErrMissingAccountSetup
			}
			return err
		}
		lines, err := installmentInterestLines(c.Direction, schedule.Interest,
			uint64(setting.ReceivableAccountCode), uint64(setting.PayableAccountCode),
			uint64(setting.InstallmentIncomeAccountCode), uint64(setting.InstallmentExpenseAccountCode), uint64(person.Code))
		if err != nil {
			schemaHelper.Rollback(tx)
			return err
		}
		date := nowIfNil(nil)
		journal, err := postTreasuryJournal(tx, tenantID, bookID, date, fmt.Sprintf("سود اقساط %s", person.Name), lines,
			map[string]interface{}{"installment_interest": true})
		if err != nil {
			schemaHelper.Rollback(tx)
			return err
		}
		c.JournalId = journal.ID
	}
	if err := tx.Create(c).Error; err != nil {
		schemaHelper.Rollback(tx)
		return err
	}
	return schemaHelper.Commit(tx).Error
}

// installmentInterestLines: receivable -> debit the person (receivable) / credit interest income;
// payable -> debit interest expense / credit the person (payable).
func installmentInterestLines(direction string, interest float64, receivable, payable, income, expense, personCode uint64) ([]treasuryLine, error) {
	if !validAmount(interest) {
		return nil, ErrInvalidInstallmentPlan
	}
	if direction == models.InstallmentReceivable {
		if receivable == 0 || income == 0 {
			return nil, ErrMissingAccountSetup
		}
		return []treasuryLine{
			{AccountCode: receivable, ExtraAccountCode: personCode, Debit: interest, Memo: "سود اقساط"},
			{AccountCode: income, Credit: interest, Memo: "سود اقساط"},
		}, nil
	}
	if payable == 0 || expense == 0 {
		return nil, ErrMissingAccountSetup
	}
	return []treasuryLine{
		{AccountCode: expense, Debit: interest, Memo: "سود اقساط"},
		{AccountCode: payable, ExtraAccountCode: personCode, Credit: interest, Memo: "سود اقساط"},
	}, nil
}

func (s *InstallmentService) Get(tenantID int64, bookID, id uint64, asOf time.Time) (*models.InstallmentContract, error) {
	tx := schemaHelper.Start(s.DB, tenantID)
	var c models.InstallmentContract
	err := tx.Preload("Items", func(db *gorm.DB) *gorm.DB { return db.Order("seq asc") }).
		Where("book_id = ?", bookID).First(&c, id).Error
	if err != nil {
		schemaHelper.Rollback(tx)
		return nil, err
	}
	schemaHelper.Commit(tx)
	decorateItems(&c, asOf)
	return &c, nil
}

func (s *InstallmentService) List(tenantID int64, bookID uint64, direction, status string, personID uint64) ([]models.InstallmentContract, error) {
	tx := schemaHelper.Start(s.DB, tenantID)
	query := tx.Where("book_id = ?", bookID)
	if direction != "" {
		query = query.Where("direction = ?", direction)
	}
	if status != "" {
		query = query.Where("status = ?", status)
	}
	if personID != 0 {
		query = query.Where("person_id = ?", personID)
	}
	var list []models.InstallmentContract
	if err := query.Order("id desc").Limit(200).Find(&list).Error; err != nil {
		schemaHelper.Rollback(tx)
		return nil, err
	}
	schemaHelper.Commit(tx)
	return list, nil
}

// decorateItems fills the computed status, the days late and the current penalty of unpaid items.
// The shown penalty is never lower than the one already charged.
func decorateItems(c *models.InstallmentContract, asOf time.Time) {
	for _, it := range c.Items {
		if it.DueDate == nil {
			continue
		}
		penalty := it.PenaltyAmount
		if it.Status != models.InstallmentItemPaid {
			if live := LatePenalty(AddPayed(it.Amount, -it.PaidAmount), c.PenaltyDaily, *it.DueDate, asOf); live > penalty {
				penalty = live
			}
			it.PenaltyAmount = penalty
		}
		it.ComputedStatus = InstallmentItemStatus(it.Amount, penalty, it.PaidAmount, *it.DueDate, asOf)
		if it.ComputedStatus == models.InstallmentItemOverdue {
			it.DaysLate = DaysLate(*it.DueDate, asOf)
		}
	}
}

// Overdue lists the unpaid installments of active contracts whose due date is before asOf.
func (s *InstallmentService) Overdue(tenantID int64, bookID uint64, direction string, asOf time.Time) ([]models.InstallmentItem, error) {
	tx := schemaHelper.Start(s.DB, tenantID)
	query := tx.Model(&models.InstallmentContract{}).Where("book_id = ? AND status = ?", bookID, models.InstallmentActive)
	if direction != "" {
		query = query.Where("direction = ?", direction)
	}
	var contracts []models.InstallmentContract
	if err := query.Preload("Items", "status <> ? AND due_date < ?", models.InstallmentItemPaid, dateOnly(asOf)).Find(&contracts).Error; err != nil {
		schemaHelper.Rollback(tx)
		return nil, err
	}
	schemaHelper.Commit(tx)
	var items []models.InstallmentItem
	for i := range contracts {
		decorateItems(&contracts[i], asOf)
		for _, it := range contracts[i].Items {
			if it.ComputedStatus == models.InstallmentItemOverdue {
				items = append(items, *it)
			}
		}
	}
	return items, nil
}

// Pay settles installments with an existing payment/receipt of the same person. The payment must have enough
// money not yet used by invoice allocations or other installment payments. The late penalty of the touched
// installments is fixed as of paidAt.
func (s *InstallmentService) Pay(tenantID int64, bookID, itemID, paymentID uint64, amount float64, paidAt time.Time) (*models.InstallmentContract, error) {
	if !validAmount(amount) {
		return nil, ErrInstallmentInvalidAmount
	}
	tx := schemaHelper.Start(s.DB, tenantID)
	var item models.InstallmentItem
	if err := tx.Where("book_id = ?", bookID).First(&item, itemID).Error; err != nil {
		schemaHelper.Rollback(tx)
		return nil, err
	}
	var contract models.InstallmentContract
	if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("book_id = ?", bookID).First(&contract, item.ContractId).Error; err != nil {
		schemaHelper.Rollback(tx)
		return nil, err
	}
	if contract.Status != models.InstallmentActive {
		schemaHelper.Rollback(tx)
		return nil, ErrContractNotActive
	}
	var payment models.Payment
	if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("book_id = ?", bookID).First(&payment, paymentID).Error; err != nil {
		schemaHelper.Rollback(tx)
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrInstallmentPaymentInvalid
		}
		return nil, err
	}
	if payment.PersonId != contract.PersonId {
		schemaHelper.Rollback(tx)
		return nil, ErrInstallmentPaymentInvalid
	}
	unallocated, err := unallocatedOf(tx, &payment)
	if err != nil {
		schemaHelper.Rollback(tx)
		return nil, err
	}
	if amount > unallocated {
		schemaHelper.Rollback(tx)
		return nil, ErrInstallmentPaymentInvalid
	}

	var items []*models.InstallmentItem
	if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("contract_id = ?", contract.ID).Order("seq asc").Find(&items).Error; err != nil {
		schemaHelper.Rollback(tx)
		return nil, err
	}
	start := -1
	dues := make([]ItemDue, len(items))
	for i, it := range items {
		if it.ID == item.ID {
			start = i
		}
		// the penalty is recalculated as of the payment date (replaced, never added twice)
		penalty := it.PenaltyAmount
		if it.Status != models.InstallmentItemPaid && it.DueDate != nil {
			penalty = LatePenalty(AddPayed(it.Amount, -it.PaidAmount), contract.PenaltyDaily, *it.DueDate, paidAt)
			if penalty < it.PenaltyAmount {
				penalty = it.PenaltyAmount // a penalty already charged is never reduced by a later payment
			}
		}
		it.PenaltyAmount = penalty
		dues[i] = ItemDue{Due: AddPayed(it.Amount, penalty), Paid: it.PaidAmount}
	}
	applied, err := PlanInstallmentPayment(dues, start, amount, contract.CarryOver)
	if err != nil {
		schemaHelper.Rollback(tx)
		return nil, err
	}
	allPaid := true
	for i, it := range items {
		it.PaidAmount = AddPayed(it.PaidAmount, applied[i])
		if !InstallmentItemFullyPaid(it.Amount, it.PenaltyAmount, it.PaidAmount) {
			allPaid = false
		}
		it.Status = models.InstallmentItemPending
		if InstallmentItemFullyPaid(it.Amount, it.PenaltyAmount, it.PaidAmount) {
			it.Status = models.InstallmentItemPaid
		} else if it.PaidAmount > 0 {
			it.Status = models.InstallmentItemPartiallyPaid
		}
		if err := tx.Model(it).Updates(map[string]interface{}{
			"paid_amount": it.PaidAmount, "penalty_amount": it.PenaltyAmount, "status": it.Status,
		}).Error; err != nil {
			schemaHelper.Rollback(tx)
			return nil, err
		}
		if applied[i] > 0 {
			if err := tx.Create(&models.InstallmentPayment{ItemId: it.ID, PaymentId: payment.ID, Amount: applied[i], BookId: bookID}).Error; err != nil {
				schemaHelper.Rollback(tx)
				return nil, err
			}
		}
	}
	status := models.InstallmentActive
	if allPaid {
		status = models.InstallmentCompleted
	}
	if err := tx.Model(&contract).Updates(map[string]interface{}{"status": status, "version": contract.Version + 1}).Error; err != nil {
		schemaHelper.Rollback(tx)
		return nil, err
	}
	if err := schemaHelper.Commit(tx).Error; err != nil {
		return nil, err
	}
	contract.Status, contract.Version, contract.Items = status, contract.Version+1, items
	decorateItems(&contract, paidAt)
	return &contract, nil
}

// InstallmentItemFullyPaid: the paid amount covers the installment and its penalty.
func InstallmentItemFullyPaid(amount, penalty, paid float64) bool {
	return !decimalOf(paid).LessThan(decimalOf(AddPayed(amount, penalty)))
}

// Delete removes a contract that has no payments, together with its interest journal.
func (s *InstallmentService) Delete(tenantID int64, bookID, id uint64) error {
	tx := schemaHelper.Start(s.DB, tenantID)
	var contract models.InstallmentContract
	if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Preload("Items").Where("book_id = ?", bookID).First(&contract, id).Error; err != nil {
		schemaHelper.Rollback(tx)
		return err
	}
	for _, it := range contract.Items {
		if it.PaidAmount > 0 {
			schemaHelper.Rollback(tx)
			return ErrContractHasPayments
		}
	}
	schemaHelper.Commit(tx)
	if contract.JournalId > 0 {
		if _, err := NewJournalService(s.DB).DeleteById(contract.JournalId, int(tenantID)); err != nil {
			return err
		}
	}
	tx = schemaHelper.Start(s.DB, tenantID)
	if err := tx.Unscoped().Where("contract_id = ?", contract.ID).Delete(&models.InstallmentItem{}).Error; err != nil {
		schemaHelper.Rollback(tx)
		return err
	}
	if err := tx.Unscoped().Delete(&contract).Error; err != nil {
		schemaHelper.Rollback(tx)
		return err
	}
	return schemaHelper.Commit(tx).Error
}
