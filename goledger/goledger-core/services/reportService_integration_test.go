package services

import (
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"goledger/goledger-core/dtos"
	"goledger/goledger-core/enums"
	"goledger/goledger-core/schemaHelper"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func openPostgresReportTestDatabase(t *testing.T) (*gorm.DB, int64) {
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

	tenantID := int64(900000000 + time.Now().UnixNano()%1000000000)
	schema := fmt.Sprintf("tenant_%d", tenantID)
	require.NoError(t, db.Exec("CREATE SCHEMA "+schema).Error)
	t.Cleanup(func() { _ = db.Exec("DROP SCHEMA " + schema + " CASCADE").Error })
	return db, tenantID
}

func TestOpeningJournalFlowsThroughTrialBalanceBalanceSheetAndProfitAndLoss(t *testing.T) {
	db, tenantID := openPostgresReportTestDatabase(t)
	schema := fmt.Sprintf("tenant_%d", tenantID)
	statements := []string{
		fmt.Sprintf(`CREATE TABLE %s.account_groups (id bigint PRIMARY KEY, name text NOT NULL, type text NOT NULL, deleted_at timestamptz)`, schema),
		fmt.Sprintf(`CREATE TABLE %s.accounts (id bigint PRIMARY KEY, code bigint NOT NULL, name text NOT NULL, type text NOT NULL, group_id bigint NOT NULL, level integer NOT NULL, parent_id bigint, extra_account_type_id bigint, deleted_at timestamptz)`, schema),
		fmt.Sprintf(`CREATE TABLE %s.journals (id bigint PRIMARY KEY, book_id bigint NOT NULL, type integer NOT NULL, deleted_at timestamptz)`, schema),
		fmt.Sprintf(`CREATE TABLE %s.transactions (id bigint PRIMARY KEY, journal_id bigint NOT NULL, book_id bigint NOT NULL, default_account_id bigint NOT NULL, general_account_id bigint NOT NULL, debit numeric NOT NULL, credit numeric NOT NULL, datetime timestamptz, memo text, deleted_at timestamptz)`, schema),
		fmt.Sprintf(`CREATE TABLE %s.settings (id bigint PRIMARY KEY, tax_account_code integer NOT NULL, created_at timestamptz, updated_at timestamptz, deleted_at timestamptz)`, schema),
		fmt.Sprintf(`INSERT INTO %s.account_groups (id, name, type) VALUES (1, 'Assets', 'Asset'), (2, 'Equity', 'Equity'), (3, 'Income', 'Income'), (4, 'Expenses', 'Expense')`, schema),
		fmt.Sprintf(`INSERT INTO %s.accounts (id, code, name, type, group_id, level) VALUES (1, '100', 'Cash', 'Asset', 1, 2), (2, '300', 'Opening equity', 'Equity', 2, 2), (3, '400', 'Sales', 'Income', 3, 2), (4, '500', 'Operating expense', 'Expense', 4, 2)`, schema),
		fmt.Sprintf(`INSERT INTO %s.journals (id, book_id, type) VALUES (1, 5, %d), (2, 5, %d)`, schema, enums.JournalTypes().StartJournal, enums.JournalTypes().NormalJournal),
		fmt.Sprintf(`INSERT INTO %s.transactions (id, journal_id, book_id, default_account_id, general_account_id, debit, credit, datetime) VALUES (1, 1, 5, 1, 1, 1000, 0, '2026-01-01'), (2, 1, 5, 2, 2, 0, 1000, '2026-01-01'), (3, 2, 5, 1, 1, 500, 0, '2026-02-01'), (4, 2, 5, 3, 3, 0, 500, '2026-02-01'), (5, 2, 5, 4, 4, 200, 0, '2026-02-01'), (6, 2, 5, 1, 1, 0, 200, '2026-02-01')`, schema),
		fmt.Sprintf(`INSERT INTO %s.settings (id, tax_account_code) VALUES (1, 999)`, schema),
	}
	for _, statement := range statements {
		require.NoError(t, db.Exec(statement).Error)
	}

	reportService := NewReportService(db)
	trialBalance, err := reportService.TrialBalanceReportManager.GetTrialBalanceReport(dtos.TrialBalanceReportInput{
		TenantId: int(tenantID), BookId: 5, Level: 2, IsSixColumnReport: true,
	})
	require.NoError(t, err)
	require.Equal(t, float64(1000), trialBalance.OpeningTotalDebit)
	require.Equal(t, float64(1000), trialBalance.OpeningTotalCredit)
	require.Equal(t, float64(700), trialBalance.TotalDebit)
	require.Equal(t, float64(700), trialBalance.TotalCredit)

	balanceSheet := reportService.BalanceSheetReportManager.GetBalanceSheetReport(int(tenantID), 5, 2, "", "")
	require.Len(t, balanceSheet.Assets, 1)
	require.InDelta(t, -1300, balanceSheet.Assets[0].Balance, 0.001)
	require.Len(t, balanceSheet.StockHolderEquities, 1)
	require.InDelta(t, 1000, balanceSheet.TotalStockHolderEquities, 0.001)

	profitAndLoss := reportService.ProfitAndLossReportManager.GetReport(uint64(tenantID), 5)
	require.InDelta(t, 500, profitAndLoss.IncomesTotal, 0.001)
	require.InDelta(t, -200, profitAndLoss.ExpensesTotal, 0.001)
	require.InDelta(t, 300, profitAndLoss.ResultBeforeTax, 0.001)
}

func TestTenantSearchPathsIsolateDataBetweenSchemas(t *testing.T) {
	db, firstTenantID := openPostgresReportTestDatabase(t)
	secondTenantID := firstTenantID + 2000000000
	firstSchema := fmt.Sprintf("tenant_%d", firstTenantID)
	secondSchema := fmt.Sprintf("tenant_%d", secondTenantID)
	require.NoError(t, db.Exec("CREATE SCHEMA "+secondSchema).Error)
	t.Cleanup(func() { _ = db.Exec("DROP SCHEMA " + secondSchema + " CASCADE").Error })
	require.NoError(t, db.Exec("CREATE TABLE "+firstSchema+".tenant_probe (value text NOT NULL)").Error)
	require.NoError(t, db.Exec("CREATE TABLE "+secondSchema+".tenant_probe (value text NOT NULL)").Error)
	require.NoError(t, db.Exec("INSERT INTO "+firstSchema+".tenant_probe (value) VALUES ('first-company')").Error)
	require.NoError(t, db.Exec("INSERT INTO "+secondSchema+".tenant_probe (value) VALUES ('second-company')").Error)

	readTenantValue := func(tenantID int64) string {
		tx := schemaHelper.Start(db, tenantID)
		var value string
		require.NoError(t, tx.Raw("SELECT value FROM tenant_probe").Scan(&value).Error)
		require.NoError(t, schemaHelper.Commit(tx).Error)
		return value
	}
	require.Equal(t, "first-company", readTenantValue(firstTenantID))
	require.Equal(t, "second-company", readTenantValue(secondTenantID))
}
