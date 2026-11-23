package models

type PaymentType int

const (
	RECEIVE    PaymentType = 1
	PAY        PaymentType = 2
	NO_PAYMENT PaymentType = 0
)
