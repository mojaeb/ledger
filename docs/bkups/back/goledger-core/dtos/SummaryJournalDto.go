package dtos

import "time"

type SummaryJournalInput struct {
	TenantId uint64     `json:"tenant_id"`
	BookId   int        `json:"book_id"`
	FromDate *time.Time `json:"from_date"`
	ToDate   *time.Time `json:"to_date"`
}

type SummaryJournalTransaction struct {
	AccountId   uint64  `json:"account_id"`
	AccountCode uint    `json:"account_code"`
	AccountName string  `json:"account_name"`
	Debit       float64 `json:"debit"`
	Credit      float64 `json:"credit"`
}

type SummaryJournal struct {
	FromDate     *time.Time                  `json:"from_date"`
	ToDate       *time.Time                  `json:"to_date"`
	BookId       int                         `json:"book_id"`
	BookName     string                      `json:"book_name"`
	Transactions []SummaryJournalTransaction `json:"transactions"`
}
