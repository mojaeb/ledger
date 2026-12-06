package services

import (
	"errors"

	"goledger/goledger-core/models"
	"goledger/goledger-core/schemaHelper"
	"gorm.io/gorm"
)

var ErrInvalidGuardRequest = errors.New("invalid guard request: at least one line is expected")
var ErrPersonBlacklisted = errors.New("PersonBlacklisted")
var ErrCreditLimitExceeded = errors.New("CreditLimitExceeded")

// InvoiceGuardService answers, read-only, whether a (not yet saved) invoice would exceed the
// customer's credit limit or the available stock. It never changes any data; the frontend shows
// the result as a warning or blocks the save depending on the chosen mode.
type InvoiceGuardService struct {
	DB *gorm.DB
}

func NewInvoiceGuardService(db *gorm.DB) *InvoiceGuardService {
	return &InvoiceGuardService{DB: db}
}

type GuardLine struct {
	ProductID   uint64  `json:"product_id"`
	WarehouseID uint64  `json:"warehouse_id"`
	Quantity    float64 `json:"quantity"`
}

type InvoiceGuardRequest struct {
	PersonID    uint64             `json:"person_id"`
	InvoiceID   uint64             `json:"invoice_id,omitempty"`
	InvoiceType models.InvoiceType `json:"invoice_type"`
	Amount      float64            `json:"amount"`
	Lines       []GuardLine        `json:"lines"`
	CreditMode  string             `json:"credit_mode"`
	StockMode   string             `json:"stock_mode"`
}

type StockGuardResult struct {
	ProductID   uint64        `json:"product_id"`
	WarehouseID uint64        `json:"warehouse_id"`
	Available   float64       `json:"available"`
	Requested   float64       `json:"requested"`
	Decision    GuardDecision `json:"decision"`
}

type InvoiceGuardResult struct {
	CheckedCredit bool               `json:"checked_credit"`
	Blacklisted   bool               `json:"blacklisted"`
	Balance       float64            `json:"balance"`
	CreditLimit   float64            `json:"credit_limit"`
	Credit        GuardDecision      `json:"credit"`
	Stock         []StockGuardResult `json:"stock"`
	Allowed       bool               `json:"allowed"`
	Warning       bool               `json:"warning"`
}

// guardMode falls back to warn (advisory) for unknown or empty modes.
func guardMode(mode string) string {
	switch mode {
	case GuardAllow, GuardWarn, GuardBlock:
		return mode
	}
	return GuardWarn
}

// invoiceConsumesCredit covers sale invoices and pre-invoices that reserve a sale against the customer's limit.
func invoiceConsumesCredit(t models.InvoiceType) bool {
	return t == models.InvoiceTypeSale || t == models.InvoiceTypePerSale
}

// invoiceConsumesStock: sale and purchase-return invoices take goods out of the warehouse.
func invoiceConsumesStock(t models.InvoiceType) bool {
	return t == models.InvoiceTypeSale || t == models.InvoiceTypeReturnPurchase
}

// aggregateGuardLines merges lines of the same product and warehouse so a product that appears
// on several rows is checked against its total quantity. Order of first appearance is kept.
func aggregateGuardLines(lines []GuardLine) []GuardLine {
	type key struct{ product, warehouse uint64 }
	index := map[key]int{}
	var out []GuardLine
	for _, l := range lines {
		if l.ProductID == 0 || l.Quantity <= 0 {
			continue
		}
		k := key{l.ProductID, l.WarehouseID}
		if i, ok := index[k]; ok {
			out[i].Quantity += l.Quantity
			continue
		}
		index[k] = len(out)
		out = append(out, l)
	}
	return out
}

// Check evaluates credit and stock for the given invoice draft.
func (s *InvoiceGuardService) Check(tenantID int64, bookID uint64, req InvoiceGuardRequest) (*InvoiceGuardResult, error) {
	if len(req.Lines) == 0 {
		return nil, ErrInvalidGuardRequest
	}
	tx := schemaHelper.Start(s.DB, tenantID)
	result := &InvoiceGuardResult{Allowed: true, Credit: GuardDecision{Allowed: true}, Stock: []StockGuardResult{}}

	if invoiceConsumesCredit(req.InvoiceType) && req.PersonID > 0 {
		var person models.ExtraAccount
		if err := tx.First(&person, req.PersonID).Error; err != nil {
			schemaHelper.Rollback(tx)
			return nil, err
		}
		var excludeJournalID uint64
		if req.InvoiceID > 0 {
			var invoice models.Invoice
			if err := tx.Where("id = ? AND book_id = ? AND person_id = ? AND invoice_type = ?", req.InvoiceID, bookID, req.PersonID, req.InvoiceType).First(&invoice).Error; err != nil {
				schemaHelper.Rollback(tx)
				return nil, ErrInvalidGuardRequest
			}
			excludeJournalID = invoice.JournalId
		}
		var balance float64
		// receivable balance of the person in this book: everything debited to him minus credited
		balanceQuery := tx.Model(&models.Transaction{}).
			Where("extra_account_id = ? AND book_id = ? AND voided = ? AND approved = ?", req.PersonID, bookID, false, true)
		if excludeJournalID > 0 {
			balanceQuery = balanceQuery.Where("journal_id <> ?", excludeJournalID)
		}
		if err := balanceQuery.Select("COALESCE(SUM(debit),0) - COALESCE(SUM(credit),0)").Scan(&balance).Error; err != nil {
			schemaHelper.Rollback(tx)
			return nil, err
		}
		result.CheckedCredit = true
		result.Balance = balance
		result.CreditLimit = person.CreditLimit
		result.Blacklisted = person.IsBlacklisted
		result.Credit = EvaluateCredit(balance, person.CreditLimit, req.Amount, guardMode(person.CreditMode))
		if result.Blacklisted {
			result.Credit = GuardDecision{Allowed: false}
		}
	}

	if invoiceConsumesStock(req.InvoiceType) {
		for _, line := range aggregateGuardLines(req.Lines) {
			query := tx.Model(&models.InventoryRecord{}).Where("product_id = ? AND book_id = ?", line.ProductID, bookID)
			if line.WarehouseID != 0 {
				query = query.Where("warehouse_id = ?", line.WarehouseID)
			}
			var available float64
			if err := query.Select("COALESCE(SUM(quantity * inventory_effect),0)").Scan(&available).Error; err != nil {
				schemaHelper.Rollback(tx)
				return nil, err
			}
			result.Stock = append(result.Stock, StockGuardResult{
				ProductID: line.ProductID, WarehouseID: line.WarehouseID,
				Available: available, Requested: line.Quantity,
				Decision: EvaluateStock(available, line.Quantity, guardMode(req.StockMode)),
			})
		}
	}
	schemaHelper.Commit(tx)

	result.Allowed = result.Credit.Allowed
	result.Warning = result.Credit.Warning
	for _, st := range result.Stock {
		result.Allowed = result.Allowed && st.Decision.Allowed
		result.Warning = result.Warning || st.Decision.Warning
	}
	return result, nil
}

func enforcePersonInvoicePolicy(tx *gorm.DB, person *models.ExtraAccount, invoiceType models.InvoiceType, bookID uint64, amount float64, excludeJournalID uint64) error {
	isSalesDocument := invoiceType == models.InvoiceTypeSale || invoiceType == models.InvoiceTypePerSale
	if person == nil || !isSalesDocument {
		return nil
	}
	if person.IsBlacklisted {
		return ErrPersonBlacklisted
	}
	if person.CreditLimit <= 0 || guardMode(person.CreditMode) != GuardBlock {
		return nil
	}
	query := tx.Model(&models.Transaction{}).Where("extra_account_id = ? AND book_id = ? AND voided = ? AND approved = ?", person.ID, bookID, false, true)
	if excludeJournalID > 0 {
		query = query.Where("journal_id <> ?", excludeJournalID)
	}
	var balance float64
	if err := query.Select("COALESCE(SUM(debit),0) - COALESCE(SUM(credit),0)").Scan(&balance).Error; err != nil {
		return err
	}
	if !EvaluateCredit(balance, person.CreditLimit, amount, GuardBlock).Allowed {
		return ErrCreditLimitExceeded
	}
	return nil
}
