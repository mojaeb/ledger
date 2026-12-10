package services

import (
	"errors"

	"goledger/goledger-core/models"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var (
	ErrProformaMismatch  = errors.New("the proforma must be for the same customer and fiscal book as the sales invoice")
	ErrProformaConverted = errors.New("the proforma already has a sales invoice")
)

type ProformaConversion struct {
	InvoiceID uint64 `json:"invoice_id"`
	Version   int    `json:"version"`
}

func (conversion ProformaConversion) linkInvoice(tx *gorm.DB, invoice *models.Invoice) error {
	if conversion.InvoiceID == 0 || invoice.InvoiceType != models.InvoiceTypeSale {
		return ErrProformaMismatch
	}
	var source models.Invoice
	if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
		Select("id", "book_id", "person_id", "invoice_type", "version").First(&source, conversion.InvoiceID).Error; err != nil {
		return err
	}
	if source.InvoiceType != models.InvoiceTypePerSale || source.BookId != invoice.BookId || source.PersonId != invoice.PersonId {
		return ErrProformaMismatch
	}
	if err := CheckVersion(source.Version, conversion.Version, false); err != nil {
		return err
	}
	if err := ensureProformaUnconverted(tx, source.ID); err != nil {
		return err
	}
	invoice.SourceProformaID = &source.ID
	return nil
}

func ensureProformaUnconverted(tx *gorm.DB, sourceID uint64) error {
	var count int64
	if err := tx.Model(&models.Invoice{}).Where("source_proforma_id = ?", sourceID).Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return ErrProformaConverted
	}
	return nil
}
