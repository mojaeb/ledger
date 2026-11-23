package dtos

type ProfitAndLossDTO struct {
	Incomes  []ProfitAndLossAccountDTO `json:"incomes"`
	Expenses []ProfitAndLossAccountDTO `json:"expenses"`

	IncomesTotal  float64 `json:"incomes_total"`
	ExpensesTotal float64 `json:"expenses_total"`

	TaxTotal        float64 `json:"tax_total"`
	ResultBeforeTax float64 `json:"result_before_tax"`
	ResultAfterTax  float64 `json:"result_after_tax"`
}

type ProfitAndLossAccountDTO struct {
	AccountName string  `json:"account_name"`
	Balance     float64 `json:"balance"`
}
