package models

import (
	"goledger/goledger-core/commons"
	"time"
)

type Setting struct {
	Model
	ReceivableAccountCode        int            `json:"receivable_account_code" gorm:"index"`
	PayableAccountCode           int            `json:"payable_account_code" gorm:"index"`
	TaxAccountCode               int            `json:"tax_account_code" gorm:"index"`
	PeopleAccountCode            int            `json:"people_account_code" gorm:"index"`
	CashAccountCode              int            `json:"cash_account_code" gorm:"index"`
	BankAccountCode              int            `json:"bank_account_code" gorm:"index"`
	ReceivableDocsAccountCode    int            `json:"receivable_docs_account_code" gorm:"index"`
	PayableDocsAccountCode       int            `json:"payable_docs_account_code" gorm:"index"`
	PassingDocsAccountCode       int            `json:"passing_docs_account_code" gorm:"index"`
	ReturnChequeAccountCode      int            `json:"return_cheque_account_code"`
	BusinessCurrency             string         `json:"business_currency" gorm:"type:varchar(255)"`
	DateFormat                   string         `json:"date_format" gorm:"type:varchar(255)"`
	LogoUrl                      string         `json:"logo_url"`
	MaxDecimalNumberToShow       int            `json:"max_decimal_number_to_show"`
	ExtraData                    *commons.JSONB `json:"extra_data" swaggertype:"object" gorm:"type:jsonb"`
	ExpireDate                   *time.Time     `json:"expire_date"`
	PlanName                     string         `json:"plan_name"`
	PlanId                       uint64         `json:"plan_id"`
	MaxJournalLimit              int            `json:"max_journal_limit"`
	EarningSummaryAccountCode    int            `json:"earning_summary_account_code"`
	RetainedEarningAccountCode   int            `json:"retained_earning_account_code"`
	DefaultOperationalTaxPercent int            `json:"default_operational_tax_percent"`
	OperationalTaxAccountCode    int            `json:"operational_tax_account_code"`
	EndingAccountCode            int            `json:"ending_account_code"`
	OpeningAccountCode           int            `json:"opening_account_code"`
	InventoryAccountcode         int            `json:"inventory_account_code"`
	EconomicCode                 string         `json:"economic_code" gorm:"type:varchar(100)"`
	NationalID                   string         `json:"national_id" gorm:"type:varchar(20)"`
	CompanyName                  string         `json:"company_name" gorm:"type:varchar(255)"`
	RegNumber                    string         `json:"reg_number" gorm:"type:varchar(100)"`
	Province                     string         `json:"province" gorm:"type:varchar(100)"`
	City                         string         `json:"city" gorm:"type:varchar(100)"`
	County                       string         `json:"county" gorm:"type:varchar(100)"`
	Address                      string         `json:"address"`
	PhoneNumber                  string         `json:"phone_number" gorm:"type:varchar(20)"`
	PostalCode                   string         `json:"postal_code" gorm:"type:varchar(20)"`
}
