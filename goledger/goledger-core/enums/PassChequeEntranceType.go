package enums

type PassChequeEntrenceType struct {
	BANK   string
	CASH   string
	PERSON string
}

func PassChequeEntrenceTypes() *PassChequeEntrenceType {
	return &PassChequeEntrenceType{
		"bank",
		"cash",
		"person",
	}
}
