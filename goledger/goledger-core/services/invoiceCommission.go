package services

import (
	"errors"
	"math"

	"goledger/goledger-core/models"
	"gorm.io/gorm"
)

func applyInvoiceCommission(tx *gorm.DB, invoice, stored *models.Invoice) error {
	invoice.CommissionPercent = nil
	invoice.CommissionAmount = 0
	if invoice.VisitorId == 0 || (invoice.InvoiceType != models.InvoiceTypeSale &&
		invoice.InvoiceType != models.InvoiceTypeReturnSale && invoice.InvoiceType != models.InvoiceTypePerSale) {
		return nil
	}

	var rate float64
	if stored != nil && stored.VisitorId == invoice.VisitorId && stored.CommissionPercent != nil {
		rate = *stored.CommissionPercent
	} else {
		var visitor models.ExtraAccount
		if err := tx.Model(&models.ExtraAccount{}).Select("extra_accounts.id, extra_accounts.commission_percent").
			Joins("JOIN extra_account_types ON extra_account_types.id = extra_accounts.extra_account_type_id").
			Where("extra_accounts.id = ? AND extra_account_types.key = ? AND extra_account_types.deleted_at IS NULL", invoice.VisitorId, "person").
			First(&visitor).Error; err != nil {
			return err
		}
		rate = visitor.CommissionPercent
	}
	if rate < 0 || rate > 100 || math.IsNaN(rate) {
		return errors.New("visitor commission rate must be between 0 and 100")
	}
	if invoice.InvoiceType != models.InvoiceTypePerSale {
		invoice.CommissionPercent = &rate
		invoice.CommissionAmount = CommissionOf(math.Max(0, invoice.Amount-invoice.TaxAmount), rate)
	}
	return nil
}
