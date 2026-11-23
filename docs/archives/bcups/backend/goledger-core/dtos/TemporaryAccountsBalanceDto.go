package dtos

import "time"

type TemporaryAccountsBalanceDto struct {
	AccountId      uint64  `json:"account_id"`
	ExtraAccountId uint64  `json:"extra_account_id"`
	Debits         float64 `json:"debits"`
	Credits        float64 `json:"credits"`
	Balance        float64 `json:"balance"`
}

type EndingOperationDto struct {
	Datetime                  *time.Time `json:"datetime"`
	BookId                    uint64     `json:"book_id"`
	TenantId                  uint64     `json:"tenant_id"`
	TaxAmount                 float64    `json:"tax_amount"`
	UseDefaultTaxPercent      bool       `json:"use_default_tax_percent"`
	CloseBalanceSheetAccounts bool       `json:"close_balance_sheet_accounts"`

	CreateNewBook bool       `json:"create_new_book"`
	NewBookId     uint64     `json:"new_book_id"`
	StartDate     *time.Time `json:"start_date"`
	EndDate       *time.Time `json:"end_date"`
	NewBookName   string     `json:"new_book_name"`
}
