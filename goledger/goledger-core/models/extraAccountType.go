package models

type ExtraAccountType struct {
	Model
	Key            string           `json:"key,omitempty" gorm:"type:varchar(100)"`
	Name           string           `json:"name,omitempty" gorm:"not null;type:varchar(100)"`
	ExtraAccounts  []ExtraAccount   `json:"extra_accounts,omitempty" gorm:"foreignKey:ExtraAccountTypeId"`
	Code           int              `json:"code,omitempty" gorm:"index;unique"`
	Accounts       []*Account       `gorm:"many2many:extra_account_types_accounts" json:"accounts,omitempty"`
	CanModify      bool             `json:"can_modify" sql:"-"`
	MetaProperties []MetaProperties `json:"meta_properties,omitempty" gorm:"ForeignKey:ExtraAccountTypeId"`
	Relations      []int            `json:"relations" gorm:"-"`
}

func (a *ExtraAccountType) Valid() bool {
	return a.Name != ""
}
