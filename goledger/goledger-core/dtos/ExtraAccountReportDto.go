package dtos

import "time"

type ExtraAccountSummaryReportInput struct {
	TenantId       uint64     `json:"tenant_id"`
	BookId         int        `json:"book_id"`
	FromDate       *time.Time `json:"from_date"`
	ToDate         *time.Time `json:"to_date"`
	ExtraAccountId int        `json:"extra_account_id"`
}

type ExtraAccountSummaryReportRecord struct {
	AccountId   int64   `json:"account_id"`
	AccountCode int64   `json:"account_code"`
	AccountName string  `json:"account_name"`
	Debit       float64 `json:"debit"`
	Credit      float64 `json:"credit"`
	Balance     float64 `json:"balance"`
}

type ExtraAccountSummaryReportOutput struct {
	Records        []ExtraAccountSummaryReportRecord `json:"records"`
	TotalDebit     float64                           `json:"total_debit"`
	TotalCredit    float64                           `json:"total_credit"`
	TotalBalance   float64                           `json:"total_balance"`
	BookId         int                               `json:"book_id"`
	FromDate       *time.Time                        `json:"from_date"`
	ToDate         *time.Time                        `json:"to_date"`
	ExtraAccountId int                               `json:"extra_account_id"`
}
