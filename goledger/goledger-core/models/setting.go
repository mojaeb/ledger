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
	ShippingAccountCode          int            `json:"shipping_account_code"`
	BankAccountCode              int            `json:"bank_account_code" gorm:"index"`
	ReceivableDocsAccountCode    int            `json:"receivable_docs_account_code" gorm:"index"`
	PayableDocsAccountCode       int            `json:"payable_docs_account_code" gorm:"index"`
	PassingDocsAccountCode       int            `json:"passing_docs_account_code" gorm:"index"`
	ReturnChequeAccountCode      int            `json:"return_cheque_account_code"`
	BankFeeAccountCode           int            `json:"bank_fee_account_code"`
	InstallmentIncomeAccountCode  int `json:"installment_income_account_code"`
	InstallmentExpenseAccountCode int `json:"installment_expense_account_code"`
	ProductionConsumeSheetTypeId uint64 `json:"production_consume_sheet_type_id"`
	ProductionReceiptSheetTypeId uint64 `json:"production_receipt_sheet_type_id"`
	ProductionWipAccountCode int `json:"production_wip_account_code"`
	ProductionLaborAccountCode int `json:"production_labor_account_code"`
	ProductionOverheadAccountCode int `json:"production_overhead_account_code"`
	ProductionAllowNegativeStock bool `json:"production_allow_negative_stock"`
	AssetDisposalGainAccountCode int `json:"asset_disposal_gain_account_code"`
	AssetDisposalLossAccountCode int `json:"asset_disposal_loss_account_code"`
	PayrollExpenseAccountCode int `json:"payroll_expense_account_code"`
	PayrollPayableAccountCode int `json:"payroll_payable_account_code"`
	PayrollInsurancePayableAccountCode int `json:"payroll_insurance_payable_account_code"`
	PayrollTaxPayableAccountCode int `json:"payroll_tax_payable_account_code"`
	PayrollEmployerInsuranceAccountCode int `json:"payroll_employer_insurance_account_code"`
	PayrollOtherDeductionAccountCode int `json:"payroll_other_deduction_account_code"`
	TransferOutSheetTypeId uint64 `json:"transfer_out_sheet_type_id"`
	TransferInSheetTypeId uint64 `json:"transfer_in_sheet_type_id"`
	ExpenseGoodsSheetTypeId uint64 `json:"expense_goods_sheet_type_id"`
	StockTakeSurplusSheetTypeId uint64 `json:"stock_take_surplus_sheet_type_id"`
	StockTakeShortageSheetTypeId uint64 `json:"stock_take_shortage_sheet_type_id"`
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
