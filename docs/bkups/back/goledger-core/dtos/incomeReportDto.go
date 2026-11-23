package dtos

import "time"

type InComeExpenseReportDTO struct {
	Incomes     []*IncomeExpenseDTO     `json:"incomes"`
	Expenses    []*IncomeExpenseDTO     `json:"expenses"`
	Receivables []*ReceivablePayableDTO `json:"receivables"`
	Payables    []*ReceivablePayableDTO `json:"payables"`
}

type ReceivablePayableDTO struct {
	From    *time.Time `json:"from"`
	To      *time.Time `json:"to"`
	Balance float64    `json:"balance"`
}
