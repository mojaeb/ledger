package models

type PaymentLineType int

const (
	LineTypeCash   PaymentLineType = 1
	LineTypeCheque PaymentLineType = 2
	LineTypeBank   PaymentLineType = 3
	LineTypeSalary PaymentLineType = 4
)
