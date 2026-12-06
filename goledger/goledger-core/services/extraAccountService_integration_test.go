package services

import (
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"goledger/goledger-core/enums"
	"goledger/goledger-core/error_messages"
	"goledger/goledger-core/models"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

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
