package enums

type accountType struct {
	Asset     string
	Liability string
	Income    string
	Expense   string
	Equity    string
	Other     string
	OpenClose string
}

func AccountTypes() *accountType {
	return &accountType{
		"Asset",
		"Liability",
		"Income",
		"Expense",
		"Equity",
		"Other",
		"OpenClose",
	}
}
