package models

type PersonRole struct {
	Model
	ExtraAccountID uint64 `json:"extra_account_id" gorm:"not null;uniqueIndex:ux_person_role"`
	Role           string `json:"role" gorm:"type:varchar(30);not null;uniqueIndex:ux_person_role"`
}

type PersonAddress struct {
	Model
	ExtraAccountID uint64 `json:"extra_account_id" gorm:"not null;index"`
	Kind           string `json:"kind,omitempty" gorm:"type:varchar(30)"`
	Title          string `json:"title,omitempty" gorm:"type:varchar(100)"`
	Province       string `json:"province,omitempty" gorm:"type:varchar(100)"`
	City           string `json:"city,omitempty" gorm:"type:varchar(100)"`
	County         string `json:"county,omitempty" gorm:"type:varchar(100)"`
	Address        string `json:"address" gorm:"type:text;not null"`
	PostalCode     string `json:"postal_code,omitempty" gorm:"type:varchar(20)"`
	PhoneNumber    string `json:"phone_number,omitempty" gorm:"type:varchar(30)"`
}

type PersonBankAccount struct {
	Model
	ExtraAccountID uint64 `json:"extra_account_id" gorm:"not null;index"`
	BankName       string `json:"bank_name,omitempty" gorm:"type:varchar(100)"`
	Branch         string `json:"branch,omitempty" gorm:"type:varchar(100)"`
	AccountType    string `json:"account_type,omitempty" gorm:"type:varchar(50)"`
	AccountNumber  string `json:"account_number,omitempty" gorm:"type:varchar(100)"`
	Sheba          string `json:"sheba,omitempty" gorm:"type:varchar(34)"`
	CardNumber     string `json:"card_number,omitempty" gorm:"type:varchar(30)"`
	PosTerminal    string `json:"pos_terminal,omitempty" gorm:"type:varchar(100)"`
}
