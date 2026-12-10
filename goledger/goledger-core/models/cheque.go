package models

import (
	"time"
)

type Cheque struct {
	Model
	ChequeNumber              string          `json:"cheque_number,omitempty" gorm:"type:varchar(255)"`
	ChequeDueDate             *time.Time      `json:"cheque_due_date,omitempty"`
	PersonId                  uint64          `json:"person_id,omitempty"`
	Person                    ExtraAccount    `json:"person,omitempty" gorm:"foreignKey:PersonId"`
	ChequeType                ChequeType      `json:"cheque_type,omitempty"`
	ChequeStatus              ChequeStatus    `json:"cheque_status,omitempty"`
	Amount                    float64         `json:"amount,omitempty"`
	BankName                  string          `json:"bank_name,omitempty" gorm:"type:varchar(255)"`
	BranchName                string          `json:"branch_name,omitempty" gorm:"type:varchar(255)"`
	History                   []ChequeHistory `json:"history,omitempty" gorm:"foreignKey:ChequeId"`
	BookId                    uint64          `json:"book_id" gorm:"index"`
	ProcessingBankAccountCode uint64          `json:"processing_bank_account_code"`
	ChequeBookID              *uint64         `json:"cheque_book_id,omitempty" gorm:"index"`
	ChequeLeafID              *uint64         `json:"cheque_leaf_id,omitempty" gorm:"index"`
	// phase 3
	SayadId string `json:"sayad_id,omitempty" gorm:"type:varchar(16);index"`
	// IsTrust marks a cheque that is only kept (امانی): it has no accounting effect until it is converted.
	IsTrust            bool    `json:"is_trust" gorm:"default:false;index"`
	TrustOwnerPersonId *uint64 `json:"trust_owner_person_id,omitempty" gorm:"index"`
}

type ChequeType int

const (
	ReceivableCheque ChequeType = 1
	PayableCheque    ChequeType = 2
)

type ChequeStatus int

const (
	ChequeReceived         = 1
	ChequeTransferedToBank = 2
	ChequePassed           = 3
	ChequeGivenBack        = 4
	ChequeSpent            = 5
	ChequeReturned         = 6
)
