package services

import (
	"errors"
	"strings"
	"unicode/utf8"

	"goledger/goledger-core/models"
	"goledger/goledger-core/schemaHelper"
	"gorm.io/gorm/clause"
)

var ErrInvoiceFormSettings = errors.New("invalid invoice form settings")

type InvoiceFormSettings struct {
	GoodsAccountCode    uint64                  `json:"goods_account_code"`
	ServicesAccountCode uint64                  `json:"services_account_code"`
	DiscountAccountCode uint64                  `json:"discount_account_code"`
	TaxAccountCode      uint64                  `json:"tax_account_code"`
	DecimalRoundType    models.DecimalRoundType `json:"decimal_round_type"`
	FooterMessage       string                  `json:"footer_message"`
}

func (s *InvoiceConfigService) UpdateFormSettings(tenantID int64, invoiceType models.InvoiceType, settings InvoiceFormSettings) error {
	settings.FooterMessage = strings.TrimSpace(settings.FooterMessage)
	if settings.DecimalRoundType < models.DecimalRoundNone || settings.DecimalRoundType > models.DecimalRoundTruncate ||
		utf8.RuneCountInString(settings.FooterMessage) > 500 {
		return ErrInvoiceFormSettings
	}

	tx := schemaHelper.Start(s.DB, tenantID)
	defer tx.Rollback()
	var config models.InvoiceConfig
	if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("invoice_type = ?", invoiceType).First(&config).Error; err != nil {
		return err
	}
	for _, code := range []uint64{settings.GoodsAccountCode, settings.ServicesAccountCode, settings.DiscountAccountCode, settings.TaxAccountCode} {
		if code == 0 {
			continue
		}
		var count int64
		if err := tx.Model(&models.Account{}).Where("code = ? AND COALESCE(has_children, false) = false", code).Count(&count).Error; err != nil {
			return err
		}
		if count == 0 {
			return ErrInvoiceFormSettings
		}
	}
	if err := tx.Model(&config).Updates(map[string]interface{}{
		"goods_account_code": settings.GoodsAccountCode, "services_account_code": settings.ServicesAccountCode,
		"discount_account_code": settings.DiscountAccountCode, "tax_account_code": settings.TaxAccountCode,
		"decimal_round_type": settings.DecimalRoundType, "footer_message": settings.FooterMessage,
	}).Error; err != nil {
		return err
	}
	return schemaHelper.Commit(tx).Error
}
