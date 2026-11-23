package enums

type extraAccountType struct {
	Person  string
	Expense string
	Bank    string
	Salary  string
	Bill    string
	Other   string
}

func ExtraAccountTypes() *extraAccountType {
	return &extraAccountType{
		"person",
		"expense",
		"bank",
		"salary",
		"bill",
		"other",
	}
}
