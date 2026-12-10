package dtos

import "goledger/goledger-core/models"

type AccountSettingsDto struct {
	Id                     uint64          `json:"id"`
	TenantId               int64           `json:"tenant_id"`
	ReceivableAccount      *models.Account `json:"receivable_account"`
	PayableAccount         *models.Account `json:"payable_account"`
	TaxAccount             *models.Account `json:"tax_account"`
	PeopleAccount          *models.Account `json:"people_account"`
	CashAccount            *models.Account `json:"cash_account"`
	BankAccount            *models.Account `json:"bank_account"`
	ReceivableDocsAccount  *models.Account `json:"receivable_docs_account"`
	PayableDocsAccount     *models.Account `json:"payable_docs_account"`
	PassingDocsAccount     *models.Account `json:"passing_docs_account"`
	ReturnChequeAccount    *models.Account `json:"return_cheque_account"`
	EarningSummaryAccount  *models.Account `json:"earning_summary_account"`
	RetainedEarningAccount *models.Account `json:"retained_earning_account"`
	OperationalTaxAccount  *models.Account `json:"operational_tax_account"`
	EndingAccount          *models.Account `json:"ending_account"`
	OpeningAccount         *models.Account `json:"opening_account"`
}
type AccountCodesSettingDto struct {
	Id                    uint64 `json:"id"`
	TenantId              int64  `json:"tenant_id"`
	ReceivableAccountCode int    `json:"receivable_account_code"`

	PayableAccountCode int `json:"payable_account_code"`

	TaxAccountCode int `json:"tax_account_code"`

	PeopleAccountCode int `json:"people_account_code"`

	CashAccountCode     int  `json:"cash_account_code"`
	ShippingAccountCode *int `json:"shipping_account_code"`

	BankAccountCode int `json:"bank_account_code"`

	ReceivableDocsAccountCode int `json:"receivable_docs_account_code"`

	PayableDocsAccountCode       int `json:"payable_docs_account_code"`
	PassingDocsAccountCode       int `json:"passing_docs_account_code"`
	ReturnChequeAccountCode      int `json:"return_cheque_account_code"`
	EarningSummaryAccountCode    int `json:"earning_summary_account_code"`
	RetainedEarningAccountCode   int `json:"retained_earning_account_code"`
	DefaultOperationalTaxPercent int `json:"default_operational_tax_percent"`
	OperationalTaxAccountCode    int `json:"operational_tax_account_code"`
	EndingAccountCode            int `json:"ending_account_code"`
	OpeningAccountCode           int `json:"opening_account_code"`
}
