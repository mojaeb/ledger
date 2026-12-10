package services

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"goledger/goledger-core/enums"
	"goledger/goledger-core/error_messages"
	"goledger/goledger-core/models"
	"goledger/goledger-core/schemaHelper"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func TestFindExtraAccountsByTypePage(t *testing.T) {
	tx := openPostgresTestTransaction(t)
	for _, statement := range []string{
		"CREATE TEMP TABLE extra_account_types (id bigint PRIMARY KEY, key text) ON COMMIT DROP",
		"CREATE TEMP TABLE extra_accounts (id bigint PRIMARY KEY, extra_account_type_id bigint, name text, deleted_at timestamptz) ON COMMIT DROP",
		"INSERT INTO extra_account_types VALUES (1, 'person'), (2, 'bank')",
		"INSERT INTO extra_accounts (id, extra_account_type_id, name) SELECT id, 1, 'Person ' || id FROM generate_series(1, 53) AS id",
		"UPDATE extra_accounts SET deleted_at = now() WHERE id = 2",
		"UPDATE extra_accounts SET extra_account_type_id = 2 WHERE id = 52",
	} {
		require.NoError(t, tx.Exec(statement).Error)
	}
	tx = tx.WithContext(context.WithValue(context.Background(), "meta", &schemaHelper.TransactionContext{IsTransaction: true}))
	service := NewExtraAccountService(tx)

	first, next, err := service.FindByTypePage("", "person", 1, 0)
	require.NoError(t, err)
	require.Len(t, first, 50)
	require.EqualValues(t, 51, next)
	require.EqualValues(t, 3, first[1].ID)

	last, next, err := service.FindByTypePage("", "person", 1, next)
	require.NoError(t, err)
	require.Len(t, last, 1)
	require.EqualValues(t, 53, last[0].ID)
	require.Zero(t, next)

	filtered, next, err := service.FindByTypePage("person 53", "person", 1, 0)
	require.NoError(t, err)
	require.Len(t, filtered, 1)
	require.EqualValues(t, last[0].ID, filtered[0].ID)
	require.Zero(t, next)
}

func openPostgresTestTransaction(t *testing.T) *gorm.DB {
	t.Helper()
	dsn := os.Getenv("LEDGER_TEST_POSTGRES_DSN")
	if dsn == "" {
		t.Skip("set LEDGER_TEST_POSTGRES_DSN to run PostgreSQL integration tests")
	}
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	require.NoError(t, err)
	conn, err := db.DB()
	require.NoError(t, err)
	t.Cleanup(func() { _ = conn.Close() })

	tx := db.Begin()
	require.NoError(t, tx.Error)
	t.Cleanup(func() { _ = tx.Rollback().Error })
	return tx
}

func TestEnsurePeriodOpenRejectsLockedDate(t *testing.T) {
	tx := openPostgresTestTransaction(t)
	require.NoError(t, tx.Exec(`CREATE TEMP TABLE period_locks (
		id bigserial PRIMARY KEY, book_id bigint NOT NULL UNIQUE, locked_until timestamptz,
		reason text, created_at timestamptz, updated_at timestamptz, deleted_at timestamptz
	) ON COMMIT DROP`).Error)
	lockedUntil := time.Date(2026, 12, 5, 0, 0, 0, 0, time.UTC)
	require.NoError(t, tx.Exec("INSERT INTO pg_temp.period_locks (book_id, locked_until) VALUES (?, ?)", 7, lockedUntil).Error)

	types := enums.JournalTypes()
	lockedDate := time.Date(2026, 12, 5, 23, 59, 0, 0, time.UTC)
	require.ErrorIs(t, EnsurePeriodOpen(tx, 7, lockedDate, types.NormalJournal), ErrPeriodLocked)
	require.NoError(t, EnsurePeriodOpen(tx, 7, lockedDate.AddDate(0, 0, 1), types.NormalJournal))
	require.NoError(t, EnsurePeriodOpen(tx, 7, lockedDate, types.StartJournal))
}

func TestClosedFiscalYearLocksPostingThroughBookEndDate(t *testing.T) {
	tx := openPostgresTestTransaction(t)
	require.NoError(t, tx.Exec(`CREATE TEMP TABLE books (
		id bigserial PRIMARY KEY, end_date timestamptz NOT NULL, deleted_at timestamptz
	) ON COMMIT DROP`).Error)
	require.NoError(t, tx.Exec(`CREATE TEMP TABLE period_locks (
		id bigserial PRIMARY KEY, book_id bigint NOT NULL UNIQUE, locked_until timestamptz,
		reason text, created_at timestamptz, updated_at timestamptz, deleted_at timestamptz
	) ON COMMIT DROP`).Error)
	bookEnd := time.Date(2026, 3, 20, 0, 0, 0, 0, time.UTC)
	require.NoError(t, tx.Exec("INSERT INTO pg_temp.books (id, end_date) VALUES (9, ?)", bookEnd).Error)
	require.NoError(t, lockClosedFiscalYear(tx, 9))
	require.ErrorIs(t, EnsurePeriodOpen(tx, 9, bookEnd, enums.JournalTypes().NormalJournal), ErrPeriodLocked)
	require.NoError(t, EnsurePeriodOpen(tx, 9, bookEnd.AddDate(0, 0, 1), enums.JournalTypes().NormalJournal))
}

func TestEnsureJournalMutableRejectsLockedAndPermanentJournals(t *testing.T) {
	tx := openPostgresTestTransaction(t)
	require.NoError(t, tx.Exec(`CREATE TEMP TABLE journals (
		id bigserial PRIMARY KEY, status text NOT NULL, datetime timestamptz,
		book_id bigint NOT NULL, type integer NOT NULL, deleted_at timestamptz
	) ON COMMIT DROP`).Error)
	require.NoError(t, tx.Exec(`CREATE TEMP TABLE period_locks (
		id bigserial PRIMARY KEY, book_id bigint NOT NULL UNIQUE, locked_until timestamptz,
		reason text, created_at timestamptz, updated_at timestamptz, deleted_at timestamptz
	) ON COMMIT DROP`).Error)
	lockedUntil := time.Date(2026, 12, 5, 0, 0, 0, 0, time.UTC)
	require.NoError(t, tx.Exec("INSERT INTO pg_temp.period_locks (book_id, locked_until) VALUES (?, ?)", 7, lockedUntil).Error)
	require.NoError(t, tx.Exec("INSERT INTO pg_temp.journals (id, status, datetime, book_id, type) VALUES (10, 'pending', ?, 7, ?), (11, 'absolute', ?, 7, ?)", lockedUntil, enums.JournalTypes().NormalJournal, lockedUntil.AddDate(0, 0, 1), enums.JournalTypes().NormalJournal).Error)

	require.ErrorIs(t, ensureJournalMutable(tx, 10), ErrPeriodLocked)
	require.NoError(t, ensureJournalMutable(tx, 10+2)) // missing journals remain a no-op for cleanup paths
	require.ErrorIs(t, ensureJournalMutable(tx, 11), ErrJournalAbsolute)
}

func TestDeleteExtraAccountWithTurnover(t *testing.T) {
	tx := openPostgresTestTransaction(t)
	require.NoError(t, tx.Exec(`CREATE TEMP TABLE extra_accounts (
		id bigint PRIMARY KEY, deleted_at timestamptz
	) ON COMMIT DROP`).Error)
	require.NoError(t, tx.Exec(`CREATE TEMP TABLE transactions (
		extra_account_id bigint NOT NULL, deleted_at timestamptz
	) ON COMMIT DROP`).Error)
	require.NoError(t, tx.Exec("INSERT INTO pg_temp.extra_accounts (id) VALUES (10), (20)").Error)
	require.NoError(t, tx.Exec("INSERT INTO pg_temp.transactions (extra_account_id) VALUES (10)").Error)

	service := NewExtraAccountService(tx)
	require.EqualError(t, service.DeleteById(10, 1, tx), error_messages.DeleteExtraAccountCodeNotAllowed)
	require.NoError(t, service.DeleteById(20, 1, tx))

	var activeIDs []uint64
	require.NoError(t, tx.Table("pg_temp.extra_accounts").Where("deleted_at IS NULL").Pluck("id", &activeIDs).Error)
	require.Equal(t, []uint64{10}, activeIDs)
}

func TestReplaceOpeningInventoryPreservesOtherBooks(t *testing.T) {
	tx := openPostgresTestTransaction(t)
	for _, statement := range []string{
		"CREATE TEMP TABLE inventory_sheet_types (id bigint PRIMARY KEY, category text, deleted_at timestamptz) ON COMMIT DROP",
		"CREATE TEMP TABLE inventory_sheets (id bigint PRIMARY KEY, journal_id bigint, book_id bigint, sheet_type_id bigint, deleted_at timestamptz) ON COMMIT DROP",
		"CREATE TEMP TABLE inventory_records (id bigint PRIMARY KEY, inventory_sheet_id bigint, book_id bigint, product_id bigint, quantity numeric, inventory_effect integer, cost_calculated boolean, deleted_at timestamptz) ON COMMIT DROP",
		"CREATE TEMP TABLE products (id bigint PRIMARY KEY, inventory numeric, updated_at timestamptz, deleted_at timestamptz) ON COMMIT DROP",
		"INSERT INTO pg_temp.inventory_sheet_types (id, category) VALUES (9, 'opening')",
		"INSERT INTO pg_temp.inventory_sheets (id, journal_id, book_id, sheet_type_id) VALUES (1, 10, 1, 9), (2, 20, 2, 9)",
		"INSERT INTO pg_temp.inventory_records (id, inventory_sheet_id, book_id, product_id, quantity, inventory_effect, cost_calculated) VALUES (1, 1, 1, 33, 5, 1, true), (2, 2, 2, 33, 8, 1, true)",
		"INSERT INTO pg_temp.products (id, inventory) VALUES (33, 5)",
	} {
		require.NoError(t, tx.Exec(statement).Error)
	}
	journal := &models.Journal{Model: models.Model{ID: 10}, BookID: 1}
	require.NoError(t, NewJournalService(tx).replaceOpeningInventorySheets(tx, journal, nil))
	var active []uint64
	require.NoError(t, tx.Table("pg_temp.inventory_records").Where("deleted_at IS NULL").Pluck("id", &active).Error)
	require.Equal(t, []uint64{2}, active)
	var inventory float64
	require.NoError(t, tx.Table("pg_temp.products").Select("inventory").Where("id = 33").Row().Scan(&inventory))
	require.Zero(t, inventory)
}

func TestReplaceOpeningInventoryFailureCanBeRolledBackAtomically(t *testing.T) {
	tx := openPostgresTestTransaction(t)
	for _, statement := range []string{
		"CREATE TEMP TABLE inventory_sheet_types (id bigint PRIMARY KEY, category text, deleted_at timestamptz) ON COMMIT DROP",
		"CREATE TEMP TABLE inventory_sheets (id bigint PRIMARY KEY, journal_id bigint, book_id bigint, sheet_type_id bigint, deleted_at timestamptz) ON COMMIT DROP",
		"CREATE TEMP TABLE inventory_records (id bigint PRIMARY KEY, inventory_sheet_id bigint, book_id bigint, product_id bigint, quantity numeric, inventory_effect integer, cost_calculated boolean, deleted_at timestamptz) ON COMMIT DROP",
		"CREATE TEMP TABLE products (id bigint PRIMARY KEY, inventory numeric, updated_at timestamptz, deleted_at timestamptz) ON COMMIT DROP",
		"INSERT INTO pg_temp.inventory_sheet_types (id, category) VALUES (9, 'opening')",
		"INSERT INTO pg_temp.inventory_sheets (id, journal_id, book_id, sheet_type_id) VALUES (1, 10, 1, 9)",
		"INSERT INTO pg_temp.inventory_records (id, inventory_sheet_id, book_id, product_id, quantity, inventory_effect, cost_calculated) VALUES (1, 1, 1, 33, 5, 1, true)",
		"INSERT INTO pg_temp.products (id, inventory) VALUES (33, 5)",
		`CREATE FUNCTION pg_temp.reject_product_inventory_update() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RAISE EXCEPTION 'injected update failure'; END $$`,
		"CREATE TRIGGER reject_product_inventory_update BEFORE UPDATE ON pg_temp.products FOR EACH ROW EXECUTE FUNCTION pg_temp.reject_product_inventory_update()",
		"SAVEPOINT opening_inventory_update",
	} {
		require.NoError(t, tx.Exec(statement).Error)
	}

	journal := &models.Journal{Model: models.Model{ID: 10}, BookID: 1}
	err := NewJournalService(tx).replaceOpeningInventorySheets(tx, journal, nil)
	require.Error(t, err)
	require.NoError(t, tx.Exec("ROLLBACK TO SAVEPOINT opening_inventory_update").Error)

	var records, sheets int64
	require.NoError(t, tx.Table("pg_temp.inventory_records").Where("deleted_at IS NULL").Count(&records).Error)
	require.NoError(t, tx.Table("pg_temp.inventory_sheets").Where("deleted_at IS NULL").Count(&sheets).Error)
	var inventory float64
	require.NoError(t, tx.Table("pg_temp.products").Select("inventory").Where("id = 33").Row().Scan(&inventory))
	require.EqualValues(t, 1, records)
	require.EqualValues(t, 1, sheets)
	require.Equal(t, float64(5), inventory)
}
