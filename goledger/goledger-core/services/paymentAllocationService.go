package services

import (
	"errors"

	"goledger/goledger-core/models"
	"goledger/goledger-core/schemaHelper"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// PaymentAllocationService settles invoices with payments/receipts. It never creates journals:
// the payment already has its own journal; the allocation only updates how much of each invoice is
// settled (PayedAmount / IsCleared) and remembers which payment settled what.
type PaymentAllocationService struct {
	DB *gorm.DB
}

func NewPaymentAllocationService(db *gorm.DB) *PaymentAllocationService {
	return &PaymentAllocationService{DB: db}
}

func toOpenInvoice(inv models.Invoice) OpenInvoice {
	return OpenInvoice{ID: inv.ID, DateTime: inv.DateTime, Amount: inv.Amount, Payed: inv.PayedAmount}
}

// OpenInvoices lists the not yet cleared invoices of a person, oldest first.
func (s *PaymentAllocationService) OpenInvoices(tenantID int64, bookID, personID uint64) ([]models.Invoice, error) {
	tx := schemaHelper.Start(s.DB, tenantID)
	var invoices []models.Invoice
	err := tx.Where("book_id = ? AND person_id = ? AND is_cleared = ? AND amount > payed_amount", bookID, personID, false).
		Order("date_time asc, id asc").Find(&invoices).Error
	if err != nil {
		schemaHelper.Rollback(tx)
		return nil, err
	}
	schemaHelper.Commit(tx)
	return invoices, nil
}

// Unallocated is the part of the payment not yet assigned to invoices (inside a transaction).
func unallocatedOf(tx *gorm.DB, payment *models.Payment) (float64, error) {
	var allocations []models.PaymentAllocation
	if err := tx.Where("payment_id = ?", payment.ID).Find(&allocations).Error; err != nil {
		return 0, err
	}
	used := 0.0
	for _, a := range allocations {
		used = AddPayed(used, a.Amount)
	}
	// money already used to pay installments is not available for invoice allocations either
	var installmentPayments []models.InstallmentPayment
	if err := tx.Where("payment_id = ?", payment.ID).Find(&installmentPayments).Error; err != nil {
		return 0, err
	}
	for _, ip := range installmentPayments {
		used = AddPayed(used, ip.Amount)
	}
	return AddPayed(payment.Amount, -used), nil
}

// Apply settles invoices with a payment. When lines is empty the oldest open invoices of the person are
// settled automatically. All checks and updates run in one transaction with row locks on the payment and
// the invoices, so two concurrent allocations can never over-settle an invoice or a payment.
func (s *PaymentAllocationService) Apply(tenantID int64, bookID, paymentID uint64, lines []AllocationLine) ([]models.PaymentAllocation, error) {
	tx := schemaHelper.Start(s.DB, tenantID)
	var payment models.Payment
	if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("book_id = ?", bookID).First(&payment, paymentID).Error; err != nil {
		schemaHelper.Rollback(tx)
		return nil, err
	}
	if payment.PersonId == 0 {
		schemaHelper.Rollback(tx)
		return nil, ErrAllocationPersonMismatch
	}
	unallocated, err := unallocatedOf(tx, &payment)
	if err != nil {
		schemaHelper.Rollback(tx)
		return nil, err
	}

	var candidates []models.Invoice
	query := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("book_id = ? AND person_id = ?", bookID, payment.PersonId)
	if len(lines) > 0 {
		ids := make([]uint64, 0, len(lines))
		for _, l := range lines {
			ids = append(ids, l.InvoiceID)
		}
		query = query.Where("id IN ?", ids)
	} else {
		query = query.Where("is_cleared = ? AND amount > payed_amount", false).Order("date_time asc, id asc")
	}
	if err := query.Find(&candidates).Error; err != nil {
		schemaHelper.Rollback(tx)
		return nil, err
	}
	byID := map[uint64]models.Invoice{}
	open := make(map[uint64]OpenInvoice, len(candidates))
	openList := make([]OpenInvoice, 0, len(candidates))
	for _, inv := range candidates {
		byID[inv.ID] = inv
		o := toOpenInvoice(inv)
		open[inv.ID] = o
		openList = append(openList, o)
	}

	if len(lines) == 0 {
		lines, _ = AutoAllocatePayment(unallocated, openList)
		if len(lines) == 0 {
			schemaHelper.Rollback(tx)
			return nil, ErrAllocationInvalid
		}
	}
	// invoices that were requested but belong to another person/book are simply absent from `open`
	if err := ValidateAllocations(unallocated, lines, open); err != nil {
		schemaHelper.Rollback(tx)
		return nil, err
	}

	created := make([]models.PaymentAllocation, 0, len(lines))
	for _, line := range lines {
		inv := byID[line.InvoiceID]
		allocation := models.PaymentAllocation{PaymentId: payment.ID, InvoiceId: inv.ID, Amount: line.Amount, BookId: bookID}
		var existing models.PaymentAllocation
		res := tx.Where("payment_id = ? AND invoice_id = ?", payment.ID, inv.ID).Limit(1).Find(&existing)
		if res.Error != nil {
			schemaHelper.Rollback(tx)
			return nil, res.Error
		}
		if res.RowsAffected > 0 {
			existing.Amount = AddPayed(existing.Amount, line.Amount)
			if err := tx.Model(&existing).Update("amount", existing.Amount).Error; err != nil {
				schemaHelper.Rollback(tx)
				return nil, err
			}
			allocation = existing
		} else if err := tx.Create(&allocation).Error; err != nil {
			schemaHelper.Rollback(tx)
			return nil, err
		}
		payed := AddPayed(inv.PayedAmount, line.Amount)
		if err := tx.Model(&models.Invoice{}).Where("id = ?", inv.ID).Updates(map[string]interface{}{
			"payed_amount": payed,
			"is_cleared":   InvoiceIsCleared(inv.Amount, payed),
		}).Error; err != nil {
			schemaHelper.Rollback(tx)
			return nil, err
		}
		created = append(created, allocation)
	}
	if err := schemaHelper.Commit(tx).Error; err != nil {
		return nil, err
	}
	return created, nil
}

// Remove undoes one allocation: the invoice becomes (partly) open again.
func (s *PaymentAllocationService) Remove(tenantID int64, bookID, allocationID uint64) error {
	tx := schemaHelper.Start(s.DB, tenantID)
	var allocation models.PaymentAllocation
	if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("book_id = ?", bookID).First(&allocation, allocationID).Error; err != nil {
		schemaHelper.Rollback(tx)
		return err
	}
	var invoice models.Invoice
	if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&invoice, allocation.InvoiceId).Error; err != nil {
		schemaHelper.Rollback(tx)
		return err
	}
	payed := AddPayed(invoice.PayedAmount, -allocation.Amount)
	if payed < 0 {
		payed = 0
	}
	if err := tx.Model(&models.Invoice{}).Where("id = ?", invoice.ID).Updates(map[string]interface{}{
		"payed_amount": payed,
		"is_cleared":   InvoiceIsCleared(invoice.Amount, payed),
	}).Error; err != nil {
		schemaHelper.Rollback(tx)
		return err
	}
	if err := tx.Unscoped().Delete(&allocation).Error; err != nil {
		schemaHelper.Rollback(tx)
		return err
	}
	return schemaHelper.Commit(tx).Error
}

// IsAllocationInputError reports whether err is caused by invalid user input.
func IsAllocationInputError(err error) bool {
	return errors.Is(err, ErrAllocationExceedsInvoice) || errors.Is(err, ErrAllocationExceedsPayment) ||
		errors.Is(err, ErrAllocationInvalid) || errors.Is(err, ErrAllocationPersonMismatch)
}
