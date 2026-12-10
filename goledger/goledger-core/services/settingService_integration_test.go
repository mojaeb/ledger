package services

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"goledger/goledger-core/dtos"
	"goledger/goledger-core/schemaHelper"
)

func TestUpdateAccountSettingsWritesShippingCodeToRequestedRow(t *testing.T) {
	tx := openPostgresTestTransaction(t)
	require.NoError(t, tx.Exec(`CREATE TEMP TABLE settings (
		id bigint PRIMARY KEY, updated_at timestamptz, deleted_at timestamptz,
		shipping_account_code integer, receivable_account_code integer, payable_account_code integer,
		tax_account_code integer, people_account_code integer, cash_account_code integer,
		bank_account_code integer, receivable_docs_account_code integer, payable_docs_account_code integer,
		passing_docs_account_code integer, return_cheque_account_code integer, earning_summary_account_code integer,
		retained_earning_account_code integer, default_operational_tax_percent integer, operational_tax_account_code integer,
		ending_account_code integer, opening_account_code integer
	) ON COMMIT DROP`).Error)
	require.NoError(t, tx.Exec("INSERT INTO settings (id, shipping_account_code) VALUES (10, 0), (11, 77)").Error)
	tx = tx.WithContext(context.WithValue(context.Background(), "meta", &schemaHelper.TransactionContext{IsTransaction: true}))
	service := NewSettingService(tx)
	code := 42
	require.NoError(t, service.UpdateAccountSetting(&dtos.AccountCodesSettingDto{Id: 10, ShippingAccountCode: &code}))
	require.NoError(t, service.UpdateAccountSetting(&dtos.AccountCodesSettingDto{Id: 10}))
	var saved []int
	require.NoError(t, tx.Table("pg_temp.settings").Order("id").Pluck("shipping_account_code", &saved).Error)
	require.Equal(t, []int{42, 77}, saved)
}
