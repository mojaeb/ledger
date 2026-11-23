package enums

type templateKeyEffectType struct {
	DEBIT  string
	CREDIT string
}

func TemplateKeyEffectTypes() *templateKeyEffectType {
	return &templateKeyEffectType{
		"debit", "credit",
	}
}
