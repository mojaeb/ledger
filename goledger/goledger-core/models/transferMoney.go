package models

import (
	"errors"
	"goledger/goledger-core/error_messages"
	"time"
)

type TransferMoney struct {
	Model
	Datetime                  *time.Time        `json:"datetime,omitempty"`
	Description               string            `json:"description,omitempty"`
	TypeSource                TransferMoneyType `json:"type_source,omitempty"`
	TypeDestination           TransferMoneyType `json:"type_destination,omitempty"`
	ExtraAccountSourceId      uint64            `json:"extra_account_source_id"`
	ExtraAccountSource        *ExtraAccount     `json:"extra_account_source,omitempty" gorm:"foreignKey:ExtraAccountSourceId"`
	ExtraAccountDestinationId uint64            `json:"extra_account_destination_id"`
	ExtraAccountDestination   *ExtraAccount     `json:"extra_account_destination,omitempty" gorm:"foreignKey:ExtraAccountDestinationId"`
	JournalId                 uint64            `json:"journal_id"`
	Journal                   *Journal          `json:"journal,omitempty" gorm:"foreignKey:JournalId"`
	BookId                    uint64            `json:"book_id,omitempty"`
	Book                      *Book             `json:"book,omitempty" gorm:"foreignKey:BookId"`
	Ref                       string            `json:"ref,omitempty"`
	Amount                    float64           `json:"amount,omitempty"`
}

func (t *TransferMoney) Validate() error {
	if t == nil {
		return errors.New(error_messages.TransferMoneyIsNull)
	}
	if t.Amount <= 0 {
		return errors.New(error_messages.TransferMoneyInValidAmount)
	}

	return nil
}

type TransferMoneyType int

const (
	TransferMoneyBank   TransferMoneyType = 1
	TransferMoneyCash   TransferMoneyType = 2
	TransferMoneySalary TransferMoneyType = 3
)
