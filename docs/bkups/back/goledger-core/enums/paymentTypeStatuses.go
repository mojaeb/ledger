package enums

type paymentTypeStatus struct {
	PAY     string
	RECEIVE string
}

func PaymentTypeStatuses() *paymentTypeStatus {
	return &paymentTypeStatus{
		"pay", "receive",
	}
}
