package models

import (
	"github.com/jinzhu/gorm"
	"github.com/lib/pq"
	"goledger/goledger-core/commons"
	"gopkg.in/asaskevich/govalidator.v4"
)

type Account struct {
	Model
	Key         string         `json:"key,omitempty" gorm:"type:VARCHAR(255)"`
	Name        string         `json:"name,omitempty" gorm:"not null;type:varchar(255)"`
	Code        int            `json:"code,omitempty" gorm:"uniqueIndex"`
	Status      string         `json:"status,omitempty" gorm:"type:varchar(100)"`
	Meta        *commons.JSONB `json:"meta,omitempty" swaggertype:"object"`
	HasChildren bool           `json:"has_children" gorm:"type:boolean;column:has_children"`
	Type        string         `json:"type,omitempty" gorm:"type:VARCHAR(55)"`
	Level       int            `json:"level,omitempty"`
	IsRoot      bool           `json:"is_root" gorm:"type:boolean;column:is_root"`
	Nature      string         `json:"nature,omitempty" gorm:"type:varchar(100)"`
	Description string         `json:"description,omitempty"`

	//relations
	Group   *AccountGroup `json:"group,omitempty" gorm:"foreignkey:GroupID"`
	GroupID uint          `json:"group_id,omitempty" gorm:"index"`
	//Journals []Journal     `json:"journals"`
	Parent   *Account `json:"parent"`
	ParentID uint64   `json:"parent_id" gorm:"index"`
	//Accounts []*Account `gorm:"many2many:account_children;association_jointable_foreignkey:parent_id"`
	Ancestors          pq.Int64Array       `json:"ancestors,omitempty" gorm:"type:integer[]" swaggertype:"array,integer"`
	IsDefault          bool                `json:"is_default" gorm:"default:false"`
	ExtraAccountsTypes []*ExtraAccountType `gorm:"many2many:extra_account_types_accounts;" json:"extra_accounts_types,omitempty"`
	Balance            float64             `json:"balance,omitempty"`
	//Timestamp   time.Time `json:"timestamp" gorm:"default:CURRENT_TIMESTAMP"`
	//Modified    time.Time `json:"modified" gorm:"default:CURRENT_TIMESTAMP"`
}

func (a *Account) BeforeSave(db *gorm.DB) error {
	validate, err := govalidator.ValidateStruct(a)
	if err != nil && validate == false {
		db.AddError(err)
	}

	return nil
}
