package services

import (
	"os"
	"testing"

	"github.com/stretchr/testify/require"
	"goledger/commons"
	"goledger/goledger-core/models"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func TestOutstandingInvoicesTotalsFollowFiltersAndIgnorePagination(t *testing.T) {
	dsn := os.Getenv("LEDGER_TEST_POSTGRES_DSN")
	if dsn == "" {
		t.Skip("set LEDGER_TEST_POSTGRES_DSN to run PostgreSQL integration tests")
	}
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	require.NoError(t, err)
	pool, err := db.DB()
	require.NoError(t, err)
	pool.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = pool.Close() })

	for _, statement := range []string{
		`CREATE TEMP TABLE invoices (id bigint PRIMARY KEY, book_id bigint, person_id bigint,
			invoice_type integer, amount numeric, payed_amount numeric, serial bigint, date_time timestamptz,
			description text, tax_amount numeric, discount_amount numeric, journal_id bigint, payment_id bigint, deleted_at timestamptz)`,
		"CREATE TEMP TABLE extra_accounts (id bigint PRIMARY KEY, name text, deleted_at timestamptz)",
		"INSERT INTO extra_accounts (id, name) VALUES (10, 'Counterparty A'), (11, 'Counterparty B')",
		`INSERT INTO invoices (id, book_id, person_id, invoice_type, amount, payed_amount, deleted_at) VALUES
			(1, 1, 10, 1, 100, 25, NULL), (2, 1, 10, 1, 50, NULL, NULL),
			(3, 1, 10, 1, 80, 80, NULL), (4, 2, 10, 1, 90, 0, NULL),
			(5, 1, 10, 4, 60, 10, NULL), (6, 1, 11, 1, 35, 0, NULL),
			(7, 1, 10, 1, 40, 0, now()), (8, 1, 10, 2, 500, 0, NULL)`,
	} {
		require.NoError(t, db.Exec(statement).Error)
	}
	service := NewInvoiceService(db)
	filters := []commons.Filtering{{FieldName: "person_id", Operator: "eq", Value: 10}}
	order := &commons.Ordering{FieldName: "id", Sort: "asc"}
	result, totals, err := service.FindOutstanding(1, 1, models.InvoiceTypeSale, 2, 1, order, &filters)
	require.NoError(t, err)
	invoices := *result.Data.(*[]models.Invoice)
	require.Len(t, invoices, 1)
	require.EqualValues(t, 2, invoices[0].ID)
	require.Equal(t, "Counterparty A", invoices[0].Person.Name)
	require.EqualValues(t, 2, result.Pagination.Total)
	require.Equal(t, OutstandingInvoiceTotals{Invoiced: 150, Paid: 25, Balance: 125}, totals)

	result, totals, err = service.FindOutstanding(1, 1, models.InvoiceTypePurchase, 1, 1, nil, nil)
	require.NoError(t, err)
	require.EqualValues(t, 1, result.Pagination.Total)
	require.Equal(t, OutstandingInvoiceTotals{Invoiced: 60, Paid: 10, Balance: 50}, totals)
}
