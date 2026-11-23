package enums

type paymentType struct {
	CASH   string
	CHEQUE string
	BANK   string
	IPG    string
	POS    string
	OTHER  string
}

func PaymentTypes() *paymentType {
	return &paymentType{
		"cash",
		"cheque",
		"bank",
		"ipg",
		"pos",
		"other",
	}
}
