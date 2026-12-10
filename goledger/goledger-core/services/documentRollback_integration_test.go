package services

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"goledger/goledger-core/database"
	"goledger/goledger-core/models"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func TestDocumentUpdateRollsBackOnPostgresFailure(t *testing.T) {
	dsn := os.Getenv("LEDGER_TEST_POSTGRES_DSN")
	if dsn == "" {
		t.Skip("set LEDGER_TEST_POSTGRES_DSN to run PostgreSQL integration tests")
	}

	for _, document := range []string{"invoice", "payment"} {
		t.Run(document, func(t *testing.T) {
			db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
				DisableForeignKeyConstraintWhenMigrating: true,
			})
			require.NoError(t, err)
			pool, err := db.DB()
			require.NoError(t, err)
			t.Cleanup(func() { _ = pool.Close() })
			pool.SetMaxOpenConns(1)

			tenantID := time.Now().UnixNano()
			schema := fmt.Sprintf("tenant_%d", tenantID)
			require.NoError(t, db.Exec("CREATE SCHEMA "+schema).Error)
			t.Cleanup(func() {
				ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
				defer cancel()
				require.NoError(t, db.WithContext(ctx).Exec("DROP SCHEMA "+schema+" CASCADE").Error)
			})
			require.NoError(t, db.Exec("SET search_path TO "+schema).Error)

			originalDB := database.DB
			database.DB = db
			defer func() { database.DB = originalDB }()

			require.NoError(t, db.AutoMigrate(
				&models.Setting{}, &models.ExtraAccount{}, &models.Journal{}, &models.Transaction{},
				&models.InvoiceConfig{}, &models.Invoice{}, &models.InvoiceLine{}, &models.PaymentAllocation{},
				&models.Payment{}, &models.PaymentLine{}, &models.Book{}, &models.PeriodLock{}, &models.Account{},
			))
			date := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
			for _, sql := range []string{
				"INSERT INTO settings (cash_account_code, receivable_account_code) VALUES (101, 102)",
				"INSERT INTO extra_accounts (id, name, code) VALUES (3, 'Person', 1003), (4, 'Cash', 1004)",
				"INSERT INTO accounts (id, name, code) VALUES (101, 'Cash', 101), (102, 'Receivable', 102)",
				"INSERT INTO books (id, name, status, start_date, end_date) VALUES (1, 'Test book', 'active', '2026-01-01', '2026-12-31')",
				"INSERT INTO journals (id, status, memo, book_id, datetime) VALUES (10, 'pending', 'Before', 1, '2026-12-01T00:00:00Z')",
				"INSERT INTO transactions (id, journal_id, debit, book_id, default_account_id) VALUES (20, 10, 25, 1, 101)",
			} {
				require.NoError(t, db.Exec(sql).Error)
			}

			var statements []string
			var update func() error
			var table, lineTable string
			if document == "invoice" {
				table, lineTable = "invoices", "invoice_lines"
				require.NoError(t, db.AutoMigrate(&models.Product{}))
				statements = []string{
					"INSERT INTO invoice_configs (id, inventory_sheet_type_id, insert_journal) VALUES (1, 0, false)",
					"INSERT INTO products (id, title, is_service) VALUES (5, 'Service', true)",
					"INSERT INTO invoices (id, person_id, journal_id, payment_id, inventory_sheet_id, description, version, book_id) VALUES (1, 3, 10, 0, 0, 'Before', 1, 1)",
					"INSERT INTO invoice_lines (id, invoice_id, book_id) VALUES (2, 1, 1)",
					"ALTER TABLE invoices ADD CONSTRAINT injected_update_failure CHECK (version = 1)",
				}
				update = func() error {
					_, err := NewInvoiceService(db).Update(&models.Invoice{
						Model: models.Model{ID: 1}, PersonId: 3, Description: "After", Version: 1, DateTime: &date, BookId: 1,
						Lines: []*models.InvoiceLine{{ProductId: 5, QuantityUnit: 1, UnitPrice: 75}},
					}, 1, tenantID, false, false)
					return err
				}
			} else {
				table, lineTable = "payments", "payment_lines"
				statements = []string{
					"INSERT INTO payments (id, person_id, journal_id, description, amount, book_id) VALUES (1, 3, 10, 'Before', 25, 1)",
					"INSERT INTO payment_lines (id, payment_id, amount, book_id, extra_account_id, line_type) VALUES (2, 1, 25, 1, 4, 1)",
					"ALTER TABLE payments ADD CONSTRAINT injected_update_failure CHECK (amount < 100)",
				}
				update = func() error {
					_, err := NewPaymentService(db).Update(&models.Payment{
						Model: models.Model{ID: 1, TenantId: tenantID}, PersonId: 3, Description: "After",
						DateTime: &date, BookID: 1, Amount: 80, Lines: []*models.PaymentLine{{
							Model: models.Model{ID: 2}, Amount: 150, ExtraAccountId: 4, LineType: models.LineTypeCash,
						}},
					}, tenantID, nil)
					return err
				}
			}
			for _, sql := range statements {
				require.NoError(t, db.Exec(sql).Error)
			}

			tables := []string{table, lineTable, "journals", "transactions"}
			before := snapshotDocumentTables(t, db, schema, tables)
			err = update()
			require.Error(t, err)
			require.Contains(t, err.Error(), "injected_update_failure")
			require.Equal(t, before, snapshotDocumentTables(t, db, schema, tables))
		})
	}
}

func snapshotDocumentTables(t *testing.T, db *gorm.DB, schema string, tables []string) map[string]string {
	t.Helper()
	rowsByTable := make(map[string]string, len(tables))
	for _, table := range tables {
		var rows string
		query := "SELECT COALESCE(jsonb_agg(to_jsonb(row) ORDER BY row.id), '[]')::text FROM " + schema + "." + table + " AS row"
		require.NoError(t, db.Raw(query).Row().Scan(&rows))
		rowsByTable[table] = rows
	}
	return rowsByTable
}

func TestDocumentDeleteRollsBackOnPostgresFailure(t *testing.T) {
	dsn := os.Getenv("LEDGER_TEST_POSTGRES_DSN")
	if dsn == "" {
		t.Skip("set LEDGER_TEST_POSTGRES_DSN to run PostgreSQL integration tests")
	}

	for _, scenario := range []struct {
		name       string
		table      string
		lineTable  string
		deleteByID func(*gorm.DB) (int64, error)
	}{
		{"invoice", "invoices", "invoice_lines", func(db *gorm.DB) (int64, error) {
			return NewInvoiceService(db).DeleteById(1, 1)
		}},
		{"payment", "payments", "payment_lines", func(db *gorm.DB) (int64, error) {
			return NewPaymentService(db).DeleteById(1, 1, nil)
		}},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
			require.NoError(t, err)
			pool, err := db.DB()
			require.NoError(t, err)
			t.Cleanup(func() { _ = pool.Close() })

			pool.SetMaxOpenConns(1)
			originalDB := database.DB
			database.DB = db
			defer func() { database.DB = originalDB }()

			for _, sql := range []string{
				"CREATE TEMP TABLE journals (id bigint PRIMARY KEY, status text, datetime timestamptz, book_id bigint, type integer, deleted_at timestamptz)",
				"CREATE TEMP TABLE transactions (id bigint PRIMARY KEY, journal_id bigint, deleted_at timestamptz)",
				"CREATE TEMP TABLE payment_allocations (invoice_id bigint, deleted_at timestamptz)",
				"CREATE TEMP TABLE order_invoices (invoice_id bigint, deleted_at timestamptz)",
				"CREATE TEMP TABLE " + scenario.table + " (id bigint PRIMARY KEY, journal_id bigint, deleted_at timestamptz CONSTRAINT injected_delete_failure CHECK (deleted_at IS NULL))",
				"CREATE TEMP TABLE " + scenario.lineTable + " (id bigint PRIMARY KEY, " + scenario.name + "_id bigint, deleted_at timestamptz)",
				"INSERT INTO journals (id, status) VALUES (10, 'pending')",
				"INSERT INTO transactions (id, journal_id) VALUES (20, 10)",
				"INSERT INTO " + scenario.table + " (id, journal_id) VALUES (1, 10)",
				"INSERT INTO " + scenario.lineTable + " (id, " + scenario.name + "_id) VALUES (2, 1)",
			} {
				require.NoError(t, db.Exec(sql).Error)
			}

			_, err = scenario.deleteByID(db)
			require.Error(t, err)
			require.Contains(t, err.Error(), "injected_delete_failure")
			for _, table := range []string{scenario.table, scenario.lineTable, "journals", "transactions"} {
				var active int64
				require.NoError(t, db.Table("pg_temp."+table).Where("deleted_at IS NULL").Count(&active).Error)
				require.EqualValues(t, 1, active, table)
			}

		})
	}
}
