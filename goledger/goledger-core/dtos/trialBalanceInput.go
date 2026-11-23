package dtos

import "time"

type TrialBalanceReportInput struct {
	TenantId               int        `json:"-"`
	BookId                 int        `json:"book_id"`
	Level                  int        `json:"level"`
	Id                     int        `json:"account_group_id"`
	FromAccountCode        *int       `json:"from_account_code"`
	ToAccountCode          *int       `json:"to_account_code"`
	FromDate               *time.Time `json:"from_date"`
	ToDate                 *time.Time `json:"to_date"`
	ShowAllAccountsBalance bool       `json:"show_all_accounts_balance"`
	IsSixColumnReport      bool       `json:"is_six_column_report"`
}
