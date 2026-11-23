package models

import (
	"github.com/jinzhu/gorm"
	"gopkg.in/asaskevich/govalidator.v4"
	"time"
)

type Template struct {
	Model
	Name     string              `json:"name" gorm:"type:varchar(255);not null;unique" valid:"required"`
	Title    string              `json:"title" gorm:"type:varchar(255)"`
	Memo     string              `json:"memo" gorm:"type:varchar(255)"`
	Keys     []TemplateKey       `json:"keys" gorm:"foreignKey:TemplateID"`
	Params   []TemplateParameter `json:"params"`
	IsActive bool                `json:"is_active" gorm:"default:true"`
}

type TemplateKey struct {
	Model
	Template        *Template `json:"template" gorm:"foreignKey:TemplateID"`
	TemplateID      uint      `json:"template_id"`
	AmountKey       string    `json:"amount_key"`
	Account         *Account  `json:"account" gorm:"foreignKey:AccountID"`
	AccountID       uint64    `json:"account_id"`
	ExtraAccountKey string    `json:"extra_account_key" gorm:"type:varchar(255)"`
	Formula         string    `json:"formula" gorm:"type:varchar(255)"`
	Effect          string    `json:"effect" gorm:"type:varchar(255)"`
	MetaKey         string    `json:"meta_key" gorm:"type:varchar(255)"`
	AccountCode     int       `json:"account_code"`
}

type TemplateParameter struct {
	Model
	TemplateID uint   `json:"template_id"`
	Name       string `json:"name" gorm:"type:varchar(255)"`
	Value      string `json:"value"`
	Required   bool   `json:"required"`
}

type TemplateData struct {
	BookID       uint64              `json:"book_id"`
	TemplateName string              `json:"template_name" gorm:"type:varchar(255)"`
	Memo         string              `json:"memo"`
	TenantId     int                 `json:"tenant_id"`
	Datetime     time.Time           `json:"date_time"`
	Params       []TemplateParameter `json:"params"`
}

func (t *Template) BeforeSave(db *gorm.DB) error {
	validate, err := govalidator.ValidateStruct(t)
	if err != nil && validate == false {
		db.AddError(err)
	}
	return nil
}

func (td *TemplateData) BeforeCreate(db *gorm.DB) error {
	td.Datetime = td.Datetime.UTC()
	return nil
}
