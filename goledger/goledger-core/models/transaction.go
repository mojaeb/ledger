package models

import (
	"github.com/jinzhu/gorm"
	"goledger/goledger-core/commons"
	"time"
)

type Transaction struct {
	Model
	Credit     float64        `json:"credit,omitempty"`
	Debit      float64        `json:"debit,omitempty"`
	Meta       *commons.JSONB `json:"meta,omitempty" swaggertype:"object" gorm:"type:jsonb"`
	Datetime   *time.Time     `json:"datetime,omitempty" gorm:"index"`
	Memo       string         `json:"memo,omitempty"`
	Voided     bool           `json:"voided" gorm:"default:false"`
	VoidReason string         `json:"void_reason,omitempty"`
	Approved   bool           `json:"approved" gorm:"default:true"`
	// relations
	ExtraAccount      *ExtraAccount `json:"extra_account" gorm:"foreignKey:ExtraAccountID"`
	ExtraAccountID    uint64        `json:"extra_account_id" gorm:"index"`
	Book              *Book         `json:"book,omitempty" gorm:"foreignKey:BookID"`
	BookID            uint64        `json:"book_id" gorm:"index"`
	Journal           *Journal      `json:"journal,omitempty" gorm:"foreignKey:JournalID"`
	JournalID         uint64        `json:"journal_id" gorm:"index"`
	OriginalJournal   *Journal      `json:"original_journal,omitempty"`
	OriginalJournalID uint64        `json:"original_journal_id,omitempty"`
	GeneralAccount    *Account      `json:"general_account,omitempty" gorm:"foreignKey:GeneralAccountID"`
	GeneralAccountID  uint64        `json:"general_account_id" gorm:"index"`
	DefaultAccount    *Account      `json:"default_account,omitempty" gorm:"foreignKey:DefaultAccountID"`
	DefaultAccountID  uint64        `json:"default_account_id" gorm:"index"`
	TemplateId        uint64        `json:"template_id,omitempty" gorm:"default:0"`

	ExternalCode *ExternalCode `json:"external_code,omitempty" gorm:"-"`
}

type ExternalCode struct {
	Name string         `json:"name"`
	Code string         `json:"code"`
	Type int            `json:"type"`
	Meta *commons.JSONB `json:"meta,omitempty"`
}

func (t *Transaction) BeforeSave(db *gorm.DB) error {
	date := t.Datetime.UTC()
	t.Datetime = &date
	return nil
}
