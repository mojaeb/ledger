package services

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"goledger/goledger-core/database"
	"goledger/goledger-core/dtos"
	"goledger/goledger-core/enums"
	"goledger/goledger-core/models"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func TestFiscalCloseControlsPostingThroughYearEnd(t *testing.T) {
	dsn := os.Getenv("LEDGER_TEST_POSTGRES_DSN")
	if dsn == "" {
		t.Skip("set LEDGER_TEST_POSTGRES_DSN to run PostgreSQL integration tests")
	}
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{DisableForeignKeyConstraintWhenMigrating: true})
	require.NoError(t, err)
	pool, err := db.DB()
	require.NoError(t, err)
	t.Cleanup(func() { _ = pool.Close() })
	pool.SetMaxOpenConns(1)

	// reorder_journals accepts a PostgreSQL integer tenant ID.
	tenantID := 1_000_000_000 + time.Now().UnixNano()%1_000_000_000
	schema := fmt.Sprintf("tenant_%d", tenantID)
	require.NoError(t, db.Exec("CREATE SCHEMA "+schema).Error)
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		require.NoError(t, db.WithContext(ctx).Exec("DROP SCHEMA "+schema+" CASCADE").Error)
	})
	require.NoError(t, db.Exec("SET search_path TO "+schema).Error)
	require.NoError(t, db.Exec(database.ReorderFuncStr).Error)
	require.NoError(t, db.AutoMigrate(
		&models.Setting{}, &models.Account{}, &models.Book{}, &models.Journal{}, &models.Transaction{}, &models.PeriodLock{},
	))

	originalDB := database.DB
	database.DB = db
	defer func() { database.DB = originalDB }()

	for _, statement := range []string{
		"INSERT INTO settings (earning_summary_account_code, retained_earning_account_code) VALUES (103, 104)",
		"INSERT INTO accounts (id, name, code, type, parent_id) VALUES (101, 'Cash', 101, 'Asset', 0), (102, 'Sales', 102, 'Income', 0), (103, 'Summary', 103, 'Equity', 0), (104, 'Retained earnings', 104, 'Equity', 0)",
		"INSERT INTO books (id, name, status, start_date, end_date) VALUES (1, 'Closing test book', 'active', '2026-01-01T00:00:00Z', '2026-12-31T00:00:00Z'), (2, 'Following year', 'active', '2027-01-01T00:00:00Z', '2027-12-31T00:00:00Z')",
	} {
		require.NoError(t, db.Exec(statement).Error)
	}

	journals := NewJournalService(db)
	postSale := func(bookID uint64, date time.Time) (*models.Journal, error) {
		return journals.Create(models.Journal{
			Model: models.Model{TenantId: tenantID}, BookID: bookID, Datetime: &date, Memo: "Test sale",
			Transactions: []*models.Transaction{
				{DefaultAccountID: 101, Debit: 75},
				{DefaultAccountID: 102, Credit: 75},
			},
		}, nil)
	}

	yearEnd := time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC)
	sale, err := postSale(1, yearEnd)
	require.NoError(t, err)
	require.NotZero(t, sale.ID)
	require.NoError(t, NewFiscalService(db).CloseFiscalYear(dtos.EndingOperationDto{
		TenantId: uint64(tenantID), BookId: 1, Datetime: &yearEnd,
	}))
	var closingCount int64
	require.NoError(t, db.Table(schema+".journals").Where("book_id = 1 AND type = ? AND deleted_at IS NULL", enums.JournalTypes().EndJournal).Count(&closingCount).Error)
	require.EqualValues(t, 2, closingCount)
	var balances []struct {
		AccountID uint64
		Balance   float64
	}
	require.NoError(t, db.Table(schema+".transactions").
		Select("default_account_id AS account_id, SUM(credit) - SUM(debit) AS balance").
		Where("book_id = 1 AND default_account_id IN (?) AND deleted_at IS NULL", []uint64{102, 103, 104}).
		Group("default_account_id").Order("default_account_id").Scan(&balances).Error)
	require.Len(t, balances, 3)
	require.EqualValues(t, 102, balances[0].AccountID)
	require.Zero(t, balances[0].Balance)
	require.EqualValues(t, 103, balances[1].AccountID)
	require.Zero(t, balances[1].Balance)
	require.EqualValues(t, 104, balances[2].AccountID)
	require.EqualValues(t, 75, balances[2].Balance)

	locks := NewPeriodLockService(db)
	lock, err := locks.Get(tenantID, 1)
	require.NoError(t, err)
	require.NotNil(t, lock)
	require.True(t, yearEnd.Equal(*lock.LockedUntil))
	_, err = postSale(1, yearEnd)
	require.ErrorIs(t, err, ErrPeriodLocked)

	nextSale, err := postSale(2, yearEnd.AddDate(0, 0, 1))
	require.NoError(t, err)
	require.NotZero(t, nextSale.ID)

	require.NoError(t, locks.Remove(tenantID, 1))
	lock, err = locks.Get(tenantID, 1)
	require.NoError(t, err)
	require.Nil(t, lock)
	resumedSale, err := postSale(1, yearEnd)
	require.NoError(t, err)
	require.NotZero(t, resumedSale.ID)
}
