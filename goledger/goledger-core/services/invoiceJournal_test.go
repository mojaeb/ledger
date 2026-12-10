package services

import (
	"testing"

	"github.com/stretchr/testify/require"
	"goledger/goledger-core/models"
	"goledger/goledger-core/validators"
)

func TestPurchaseLandedCostFlowsIntoStockAndBalancedJournal(t *testing.T) {
	invoice := &models.Invoice{
		InvoiceType: models.InvoiceTypePurchase, BookId: 1,
		Amount: 115, DiscountAmount: 5, TaxAmount: 10, ExtraCostAmount: 11,
		Lines: []*models.InvoiceLine{
			{AmountNet: 35, AfterDiscountAmount: 30, Quantity: 2, Product: &models.Product{
				ExtraAccountID: 1, ExtraAccount: &models.ExtraAccount{Code: 41},
			}},
			{AmountNet: 60, AfterDiscountAmount: 60, Quantity: 3, Product: &models.Product{}},
			{AmountNet: 15, AfterDiscountAmount: 15, Quantity: 1, Product: &models.Product{IsService: true}},
		},
	}
	config := &models.InvoiceConfig{
		InvoiceType: invoice.InvoiceType, InventorySheetTypeId: 1,
		InventorySheetType: &models.InventorySheetType{Effect: models.InventoryEffectIncrease},
		GoodsAccountCode:   10, ServicesAccountCode: 11, DiscountAccountCode: 12, TaxAccountCode: 13,
	}
	require.NoError(t, applyPurchaseLandedCost(invoice))
	require.EqualValues(t, 126, invoice.Amount)
	require.EqualValues(t, 4, invoice.Lines[0].LandedCostShare)
	require.EqualValues(t, 7, invoice.Lines[1].LandedCostShare)
	require.Zero(t, invoice.Lines[2].LandedCostShare)

	err, sheet := makeInventorySheet(invoice, config)
	require.NoError(t, err)
	require.Len(t, sheet.Records, 2)
	require.EqualValues(t, 39, sheet.Records[0].Amount)
	require.EqualValues(t, 19.5, sheet.Records[0].UnitAmount)
	require.EqualValues(t, 67, sheet.Records[1].Amount)

	err, journal := makeInvoiceJournal(invoice, config, &models.Setting{PayableAccountCode: 21}, &models.ExtraAccount{Code: 30})
	require.NoError(t, err)
	require.NoError(t, (&validators.JournalValidator{}).Validate(journal))
	require.EqualValues(t, 39, journal.Transactions[0].Debit)
	require.EqualValues(t, 41, journal.Transactions[0].ExtraAccountID)
	require.EqualValues(t, 67, journal.Transactions[1].Debit)
	require.EqualValues(t, 126, journal.Transactions[4].Credit)
}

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

func TestSalesShippingWithDiscountAndTaxBalances(t *testing.T) {
	invoice := &models.Invoice{
		InvoiceType: models.InvoiceTypeSale, BookId: 1,
		Amount: 105, DiscountAmount: 5, TaxAmount: 10, ShippingAmount: 13.6,
		Lines: []*models.InvoiceLine{{AmountNet: 100, Product: &models.Product{}}},
	}
	config := &models.InvoiceConfig{
		InvoiceType: models.InvoiceTypeSale, InventorySheetType: &models.InventorySheetType{},
		GoodsAccountCode: 10, DiscountAccountCode: 12, TaxAccountCode: 13,
	}
	setting := &models.Setting{ReceivableAccountCode: 20}
	person := &models.ExtraAccount{Code: 30}
	require.Error(t, applySalesShipping(invoice, setting, true))
	require.EqualValues(t, 105, invoice.Amount)
	setting.ShippingAccountCode = 22
	require.NoError(t, applySalesShipping(invoice, setting, true))
	require.EqualValues(t, 119, invoice.Amount)

	err, journal := makeInvoiceJournal(invoice, config, setting, person)
	require.NoError(t, err)
	require.NoError(t, (&validators.JournalValidator{}).Validate(journal))
	require.EqualValues(t, 119, journal.Transactions[0].Debit)
	require.EqualValues(t, 22, journal.Transactions[1].DefaultAccountID)
	require.EqualValues(t, 14, journal.Transactions[1].Credit)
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
