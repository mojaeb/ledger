package models

import (
	"github.com/jinzhu/gorm"
	"gopkg.in/asaskevich/govalidator.v4"
)

type AccountGroup struct {
	Model
	Type      string           `json:"type,omitempty"gorm:"type:VARCHAR(100)"valid:"required"`
	Nature    string           `json:"nature,omitempty"gorm:"type:VARCHAR(100)"`
	Code      int              `json:"code,omitempty" gorm:"not null;index;unique" valid:"required"`
	Name      string           `json:"name,omitempty" gorm:"type:VARCHAR(55)" valid:"required"valid:"required,length(1|30)"`
	GroupType AccountGroupType `json:"group_type"`
	//Modified  time.Time `json:"modified"gorm:"default:CURRENT_TIMESTAMP"`
	//Timestamp time.Time `json:"timestamp"gorm:"default:CURRENT_TIMESTAMP"`
}

func (a *AccountGroup) BeforeSave(db *gorm.DB) error {
	validate, err := govalidator.ValidateStruct(a)
	if err != nil && validate == false {
		db.AddError(err)
	}
	return nil
}

type AccountGroupType int

const (
	AccountGroupTypeBalance     AccountGroupType = 1 // ترازنامه ای
	AccountGroupTypeCostBenefit AccountGroupType = 2 // سود و زیانی
	AccountGroupTypeControl     AccountGroupType = 3 // کنترلی
	AccountGroupTypeNone        AccountGroupType = 4 // هیچکدام
)
