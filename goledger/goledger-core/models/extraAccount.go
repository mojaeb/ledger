package models

import (
	"errors"
	"fmt"
	"github.com/jinzhu/gorm"
	"goledger/goledger-core/commons"
	"goledger/goledger-core/error_messages"
	"gopkg.in/asaskevich/govalidator.v4"
	"time"
)

type ExtraAccount struct {
	Model
	//Key       string    `json:"key" database:"VARCHAR(255)"`
	Name         string         `json:"name,omitempty" gorm:"not null;type:VARCHAR(155)" valid:"required"`
	Code         int            `json:"code,omitempty" gorm:"not null;" valid:"required"`
	ExternalCode string         `gorm:"type:VARCHAR(255)" json:"external_code,omitempty"`
	Status       string         `json:"status,omitempty" database:"VARCHAR(155)" valid:"required"`
	Timestamp    time.Time      `json:"timestamp,omitempty" gorm:"default:CURRENT_TIMESTAMP"`
	Meta         *commons.JSONB `json:"meta,omitempty" swaggertype:"object" gorm:"type:jsonb;"`
	Modified     time.Time      `json:"modified,omitempty" gorm:"default:CURRENT_TIMESTAMP"`
	//Accounts           []*Account        `gorm:"many2many:extra_account_accounts;association_jointable_foreignkey:account_id" json:"accounts"`
	ExtraAccountTypeId      uint64            `json:"extra_account_type_id,omitempty" valid:"required" gorm:"not null,required;"`
	ExtraAccountType        *ExtraAccountType `json:"extra_account_type,omitempty" gorm:"foreignKey:id"`
	PersonGroupID           *uint64           `json:"person_group_id,omitempty" gorm:"index"`
	CreditLimit             float64           `json:"credit_limit,omitempty"`
	CreditMode              string            `json:"credit_mode,omitempty" gorm:"type:varchar(10);default:warn"`
	IsBlacklisted           bool              `json:"is_blacklisted" gorm:"default:false"`
	DefaultSalePriceLevelID *uint64           `json:"default_sale_price_level_id,omitempty" gorm:"index"`
	DefaultBuyPriceLevelID  *uint64           `json:"default_buy_price_level_id,omitempty" gorm:"index"`
	CommissionPercent       float64           `json:"commission_percent,omitempty"`
	BirthDate               *time.Time        `json:"birth_date,omitempty"`
	Relations               []int             `json:"relations,omitempty" gorm:"-"`
}

func (a *ExtraAccount) BeforeCreate(db *gorm.DB) error {
	a.Timestamp = a.Timestamp.UTC()
	validate, err := govalidator.ValidateStruct(a)
	if err != nil && validate == false {
		fmt.Println(err.Error())
		db.AddError(err)
	}

	count := int64(0)
	db.Model(&ExtraAccount{}).Where("code= ? and deleted_at is null", a.Code).Count(&count)
	if count > 0 {
		return errors.New(error_messages.ExtraAccountCodeAlreadyExists)
	}
	return nil
}
