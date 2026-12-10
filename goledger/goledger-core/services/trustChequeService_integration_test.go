package services

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"goledger/commons"
	"goledger/goledger-core/database"
	"goledger/goledger-core/models"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func TestConvertTrustChequePostsBalancedEntryAtomically(t *testing.T) {
	dsn := os.Getenv("LEDGER_TEST_POSTGRES_DSN")
	if dsn == "" {
		t.Skip("set LEDGER_TEST_POSTGRES_DSN to run PostgreSQL integration tests")
	}
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{DisableForeignKeyConstraintWhenMigrating: true})
	require.NoError(t, err)
	pool, err := db.DB()
	require.NoError(t, err)
	pool.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = pool.Close() })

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
		&models.Setting{}, &models.Account{}, &models.ExtraAccount{}, &models.Book{},
		&models.Journal{}, &models.Transaction{}, &models.Cheque{}, &models.ChequeHistory{}, &models.PeriodLock{},
	))
	date := time.Date(2026, 12, 10, 0, 0, 0, 0, time.UTC)
	for _, statement := range []string{
		"INSERT INTO settings (id, receivable_account_code, payable_account_code, receivable_docs_account_code, payable_docs_account_code) VALUES (1, 202, 204, 201, 203)",
		"INSERT INTO accounts (id, name, code, has_children) VALUES (1, 'Receivable documents', 201, false), (2, 'Receivable control', 202, false), (3, 'Payable documents', 203, false), (4, 'Payable control', 204, false)",
		"INSERT INTO extra_accounts (id, name, code, extra_account_type_id, status) VALUES (1, 'Customer', 1001, 1, 'active')",
		"INSERT INTO books (id, name, status, start_date, end_date) VALUES (1, 'Test', 'active', '2026-01-01', '2026-12-31')",
		"INSERT INTO cheques (id, cheque_number, person_id, cheque_type, cheque_status, amount, cheque_due_date, book_id, sayad_id, is_trust) VALUES (1, 'R-1', 1, 1, 1, 125, '2026-12-31', 1, '1234567890123456', true), (2, 'P-2', 1, 2, 1, 75, '2026-12-31', 1, '9876543210987654', true)",
	} {
		require.NoError(t, db.Exec(statement).Error)
	}

	service := NewChequeService(db)
	filters := []commons.Filtering{{FieldName: "sayad_id", Operator: "cn", Value: "123456789"}}
	filtered := service.FindAll(int(tenantID), 1, 20, nil, &filters)
	filteredCheques := filtered.Data.(*[]models.Cheque)
	require.Len(t, *filteredCheques, 1)
	require.Equal(t, "1234567890123456", (*filteredCheques)[0].SayadId)

	journalID, err := service.ConvertTrust(tenantID, 1, 1, &date)
	require.NoError(t, err)
	require.NotZero(t, journalID)
	var cheque models.Cheque
	require.NoError(t, db.Table(schema+".cheques").First(&cheque, 1).Error)
	require.False(t, cheque.IsTrust)
	var journal models.Journal
	require.NoError(t, db.Table(schema+".journals").First(&journal, journalID).Error)
	var transactions []models.Transaction
	require.NoError(t, db.Table(schema+".transactions").Where("journal_id = ?", journalID).Order("id").Find(&transactions).Error)
	require.Len(t, transactions, 2)
	require.EqualValues(t, 125, transactions[0].Debit)
	require.EqualValues(t, 125, transactions[1].Credit)
	var history models.ChequeHistory
	require.NoError(t, db.Table(schema+".cheque_histories").Where("cheque_id = ?", 1).First(&history).Error)
	require.EqualValues(t, journalID, history.JournalId)
	require.Equal(t, "تبدیل چک امانی به چک عادی", history.Description)

	// An update constraint fails after the journal insert; the transaction must undo the journal.
	require.NoError(t, db.Exec("ALTER TABLE "+schema+".cheques ADD CONSTRAINT injected_trust_conversion_failure CHECK (id <> 2 OR is_trust)").Error)
	_, err = service.ConvertTrust(tenantID, 1, 2, &date)
	require.Error(t, err)
	var journalCount int64
	require.NoError(t, db.Table(schema+".journals").Where("deleted_at IS NULL").Count(&journalCount).Error)
	require.EqualValues(t, 1, journalCount)
	cheque = models.Cheque{}
	require.NoError(t, db.Table(schema+".cheques").First(&cheque, 2).Error)
	require.True(t, cheque.IsTrust)
	var historyCount int64
	require.NoError(t, db.Table(schema+".cheque_histories").Where("cheque_id = ? AND deleted_at IS NULL", 2).Count(&historyCount).Error)
	require.Zero(t, historyCount)
	require.NoError(t, db.Exec("ALTER TABLE "+schema+".cheques DROP CONSTRAINT injected_trust_conversion_failure").Error)

	_, err = service.ConvertTrust(tenantID, 1, 2, &date)
	require.NoError(t, err)
	require.ErrorIs(t, func() error { _, err := service.ConvertTrust(tenantID, 1, 2, &date); return err }(), ErrNotTrustCheque)
}
