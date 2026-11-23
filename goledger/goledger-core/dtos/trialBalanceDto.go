package dtos

import (
	"goledger/goledger-core/models"
	"time"
)

type TrialBalanceReportDTO struct {
	Accounts []*TrialBalance `json:"accounts"`

	FromAccountCode     *int                    `json:"from_account_code"`
	ToAccountCode       *int                    `json:"to_account_code"`
	FromDate            *time.Time              `json:"from_date"`
	ToDate              *time.Time              `json:"to_date"`
	ReportDateTime      *time.Time              `json:"report_date_time"`
	TotalDebit          float64                 `json:"total_debit"`
	TotalCredit         float64                 `json:"total_credit"`
	Balance             float64                 `json:"balance"`
	Params              TrialBalanceReportInput `json:"params"`
	Tenant              *models.Tenant          `json:"tenant"`
	AccountGroupName    string                  `json:"account_group_name"`
	RootAccountName     string                  `json:"root_account_name"`
	DefiniteAccountName string                  `json:"definite_account_name"`

	IsSixColumn        bool    `json:"is_six_column"`
	OpeningTotalDebit  float64 `json:"opening_total_debit"`
	OpeningTotalCredit float64 `json:"opening_total_credit"`
	OpeningBalance     float64 `json:"opening_balance"`
}

type TrialBalance struct {
	AccountCode int     `json:"account_code"`
	AccountName string  `json:"account_name"`
	Debits      float64 `json:"debits"`
	Credits     float64 `json:"credits"`
	Balance     float64 `json:"balance"`

	AccountLevel   int `json:"account_level"`
	AccountId      int `json:"account_id"`
	ParentId       int `json:"parent_id"`
	GroupId        int `json:"group_id"`
	ExtraAccountId int `json:"extra_account_id"`

	// this fields uses in six column report
	OpeningCredits float64 `json:"opening_credits"`
	OpeningDebits  float64 `json:"opening_debits"`
	OpeningBalance float64 `json:"opening_balance"`
}
