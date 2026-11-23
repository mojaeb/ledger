package models

type CurrencyType struct {
	Symbol        string `json:"symbol,omitempty" gorm:"type:varchar(10)"`
	Name          string `json:"name,omitempty" gorm:"type:varchar(255)"`
	SymbolNative  string `json:"symbol_native,omitempty" gorm:"type:varchar(10)"`
	DecimalDigits int    `json:"decimal_digits,omitempty"`
	Rounding      int    `json:"rounding,omitempty"`
	Code          string `json:"code,omitempty" gorm:"type:varchar(10)"`
	NamePlural    string `json:"name_plural,omitempty" gorm:"type:varchar(255)"`
}

type CurrencyTypes struct {
	Currencies map[string]CurrencyType `json:"currencies"`
}
