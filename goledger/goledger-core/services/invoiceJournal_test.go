package services

import (
	"testing"

	"goledger/goledger-core/models"
	"goledger/goledger-core/validators"
)

func TestGeneratedInvoiceJournalsAreBalanced(t *testing.T) {
	invoiceTypes := []struct {
		name        string
		invoiceType models.InvoiceType
	}{
		{name: "sale", invoiceType: models.InvoiceTypeSale},
		{name: "sale return", invoiceType: models.InvoiceTypeReturnSale},
		{name: "purchase", invoiceType: models.InvoiceTypePurchase},
		{name: "purchase return", invoiceType: models.InvoiceTypeReturnPurchase},
	}

	for _, tt := range invoiceTypes {
		t.Run(tt.name, func(t *testing.T) {
			invoice := &models.Invoice{
				InvoiceType:    tt.invoiceType,
				Amount:         105,
				DiscountAmount: 5,
				TaxAmount:      10,
				BookId:         1,
				Lines: []*models.InvoiceLine{
					{AmountNet: 60, Product: &models.Product{}},
					{AmountNet: 40, Product: &models.Product{IsService: true}},
				},
			}
			config := &models.InvoiceConfig{
				InvoiceType:         tt.invoiceType,
				InventorySheetType:  &models.InventorySheetType{},
				GoodsAccountCode:    10,
				ServicesAccountCode: 11,
				DiscountAccountCode: 12,
				TaxAccountCode:      13,
			}
			setting := &models.Setting{ReceivableAccountCode: 20, PayableAccountCode: 21}
			person := &models.ExtraAccount{Code: 30}

			_, journal := makeInvoiceJournal(invoice, config, setting, person)
			if journal == nil {
				t.Fatal("makeInvoiceJournal() returned a nil journal")
			}
			if err := (&validators.JournalValidator{}).Validate(journal); err != nil {
				t.Fatalf("generated journal is not balanced: %v", err)
			}
		})
	}
}

func TestGeneratedInventoryJournalIsBalanced(t *testing.T) {
	sheet := &models.InventorySheet{
		InventoryEffect: models.InventoryEffectIncrease,
		BookId:          1,
		Records: []*models.InventoryRecord{
			{
				CostAmount: 1.25,
				Product: &models.Product{
					ExtraAccountID: 1,
					ExtraAccount:   &models.ExtraAccount{Code: 41},
				},
			},
			{CostAmount: 2.75, Product: &models.Product{}},
		},
	}
	sheetType := &models.InventorySheetType{
		Effect:            models.InventoryEffectIncrease,
		DebitAccountCode:  10,
		CreditAccountCode: 11,
	}

	err, journal := makeInventoryJournal(sheet, sheetType)
	if err != nil {
		t.Fatalf("makeInventoryJournal() error = %v", err)
	}
	if journal == nil {
		t.Fatal("makeInventoryJournal() returned a nil journal")
	}
	if err := (&validators.JournalValidator{}).Validate(journal); err != nil {
		t.Fatalf("generated journal is not balanced: %v", err)
	}
}
