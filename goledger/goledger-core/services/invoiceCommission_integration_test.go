package services

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"goledger/goledger-core/models"
	"goledger/goledger-core/schemaHelper"
)

func TestInvoiceCommissionUsesStoredRateAndReportCountsEachInvoiceOnce(t *testing.T) {
	tx := openPostgresTestTransaction(t)
	for _, statement := range []string{
		"CREATE TEMP TABLE extra_account_types (id bigint PRIMARY KEY, key text, deleted_at timestamptz) ON COMMIT DROP",
		"CREATE TEMP TABLE extra_accounts (id bigint PRIMARY KEY, name text, extra_account_type_id bigint, commission_percent numeric, deleted_at timestamptz) ON COMMIT DROP",
		"CREATE TEMP TABLE invoices (id bigint PRIMARY KEY, visitor_id bigint, invoice_type integer, book_id bigint, date_time timestamptz, commission_amount numeric, deleted_at timestamptz) ON COMMIT DROP",
		"CREATE TEMP TABLE invoice_lines (id bigint PRIMARY KEY, invoice_id bigint, quantity_unit numeric, amount_net numeric, deleted_at timestamptz) ON COMMIT DROP",
		"INSERT INTO extra_account_types (id, key) VALUES (1, 'person')",
		"INSERT INTO extra_accounts (id, name, extra_account_type_id, commission_percent) VALUES (4, 'Visitor', 1, 10)",
	} {
		require.NoError(t, tx.Exec(statement).Error)
	}
	invoice := &models.Invoice{InvoiceType: models.InvoiceTypeSale, VisitorId: 4, Amount: 115, TaxAmount: 15}
	require.NoError(t, applyInvoiceCommission(tx, invoice, nil))
	require.EqualValues(t, 10, *invoice.CommissionPercent)
	require.EqualValues(t, 10, invoice.CommissionAmount)
	require.NoError(t, tx.Exec("UPDATE extra_accounts SET commission_percent = 20 WHERE id = 4").Error)

	edited := &models.Invoice{InvoiceType: models.InvoiceTypeSale, VisitorId: 4, Amount: 220, TaxAmount: 20}
	require.NoError(t, applyInvoiceCommission(tx, edited, invoice))
	require.EqualValues(t, 10, *edited.CommissionPercent)
	require.EqualValues(t, 20, edited.CommissionAmount)

	require.NoError(t, tx.Exec("INSERT INTO invoices (id, visitor_id, invoice_type, book_id, date_time, commission_amount) VALUES (1, 4, 1, 1, '2026-12-01T12:00:00Z', ?), (2, 4, 3, 1, '2026-12-01T12:00:00Z', 3)",
		invoice.CommissionAmount).Error)
	require.NoError(t, tx.Exec("INSERT INTO invoice_lines (id, invoice_id, quantity_unit, amount_net) VALUES (1, 1, 1, 50), (2, 1, 1, 60), (3, 2, 1, 30)").Error)
	tx = tx.WithContext(context.WithValue(context.Background(), "meta", &schemaHelper.TransactionContext{IsTransaction: true}))
	first := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	report, err := NewAdvancedReportService(tx).Sales(1, 1, "visitor", ReportRange{From: first, To: first.AddDate(0, 0, 1)}, 1, 25, 0)
	require.NoError(t, err)
	require.Len(t, report.Rows, 1)
	require.EqualValues(t, 2, report.Rows[0].Invoices)
	require.EqualValues(t, 7, report.Rows[0].Commission)
}
