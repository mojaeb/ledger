package models

import (
	commons2 "goledger/goledger-core/commons"
)

type Member struct {
	Model
	ClientSetting *commons2.JSONB `json:"client_setting,omitempty" gorm:"type:jsonb"`
	Role          string          `json:"role,omitempty"`
	Username      string          `json:"username,omitempty" gorm:"uniqueIndex"`
	DisplayName   string          `json:"display_name,omitempty"`
	Password      string          `json:"password,omitempty" gorm:"-"`
	PasswordHash  string          `json:"-" gorm:"column:password_hash"`
	TenantIds     []uint64        `json:"tenant_ids,omitempty" gorm:"-"`
	Tenants       []*Tenant       `gorm:"many2many:tenant_members;" json:"tenants,omitempty"`
}

//func (m *Member) BeforeSave(db *gorm.DB) error {
//	validate, err := govalidator.ValidateStruct(m)
//	if err != nil && validate == false {
//		db.AddError(err)
//	}
//	return nil
//}
