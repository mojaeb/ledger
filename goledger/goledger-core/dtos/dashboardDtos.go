package dtos

type IncomeExpenseDTO struct {
	AccountName string  `json:"account_name"`
	AccountCode int     `json:"account_code"`
	Balance     float64 `json:"balance"`
}
