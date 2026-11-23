package models

import (
	"github.com/jinzhu/gorm"
	"github.com/pkg/errors"
	"gopkg.in/asaskevich/govalidator.v4"
	"time"
)

type Journal struct {
	Model
	Seq        int        `json:"seq,omitempty" gorm:"default:1;index"`
	Status     string     `json:"status,omitempty" gorm:"type:VARCHAR(100)" gorm:"not null"valid:"required"`
	Approved   bool       `json:"approved" gorm:"default:true"`
	Datetime   *time.Time `json:"datetime,omitempty" gorm:"index"`
	Memo       string     `json:"memo,omitempty"`
	Voided     bool       `json:"voided" gorm:"default:false"`
	VoidReason string     `json:"void_reason,omitempty" gorm:"type:VARCHAR(255)"`
	Type       int        `json:"type,omitempty"`
	//relations
	Transactions      []*Transaction `json:"transactions,omitempty"gorm:"foreignkey:JournalID"`
	BookID            uint64         `json:"book_id,omitempty"gorm:"not null;index"valid:"required"`
	OriginalJournal   *Journal       `json:"original_journal,omitempty" gorm:"foreignkey:OriginalJournalID"`
	OriginalJournalID uint64         `json:"original_journal_id,omitempty"`
	History           []History      `json:"history,omitempty" gorm:"foreignkey:JournalID"`
	RefId             uint64         `json:"ref_id,omitempty" gorm:"index"`
	IsAutomatic       bool           `json:"is_automatic" gorm:"default:false"`
}

func (j *Journal) BeforeCreate(db *gorm.DB) error {
	///j.Datetime = j.Datetime.UTC()

	validate, err := govalidator.ValidateStruct(j)
	if err != nil && validate == false {
		db.AddError(errors.New(err.Error()))
	}

	return nil
}
