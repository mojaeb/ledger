package enums

type accountNature struct {
	DEBIT  string
	CREDIT string
	BOTH   string
}

func AccountNatures() *accountNature {
	return &accountNature{
		"debit",
		"credit",
		"both",
	}
}
