package models

import (
	"goledger/goledger-core/commons"
	"time"
)

type Payment struct {
	Model
	PersonId           uint64         `gorm:"index" json:"person_id,omitempty"`
	Person             *ExtraAccount  `json:"person,omitempty" gorm:"foreignKey:PersonId"`
	PersonExternalCode string         `json:"person_external_code,omitempty"`
	PersonExternalName string         `json:"person_external_name,omitempty"`
	PersonExternalMeta *commons.JSONB `json:"person_external_meta,omitempty" gorm:"type:jsonb"`
	DateTime           *time.Time     `gorm:"index" json:"date_time,omitempty"`
	Amount             float64        `json:"amount,omitempty"`
	Description        string         `json:"description,omitempty"`
	JournalId          uint64         `json:"journal_id,omitempty"`
	Journal            *Journal       `json:"journal,omitempty" gorm:"foreignKey:JournalId"`
	Lines              []*PaymentLine `json:"lines,omitempty" gorm:"foreignKey:PaymentId"`
	RefNumber          int64          `json:"ref_number,omitempty"`
	Meta               *commons.JSONB `json:"meta,omitempty" gorm:"type:jsonb"`
	BookID             uint64         `json:"book_id,omitempty" gorm:"not null;index" valid:"required"`
	PaymentType        PaymentType    `json:"payment_type,omitempty" gorm:"type:integer"`
	InvoiceId          uint64         `json:"invoice_id"`
}

type PaymentLine struct {
	Model
	DateTime       *time.Time      `gorm:"index" json:"date_time,omitempty"`
	ExtraAccountId uint64          `gorm:"index" json:"extra_account_id,omitempty"`
	ExtraAccount   *ExtraAccount   `json:"extra_account,omitempty" gorm:"foreignKey:ExtraAccountId"`
	ExternalCode   string          `json:"external_code,omitempty"`
	ExternalName   string          `json:"external_name,omitempty"`
	ExternalMeta   *commons.JSONB  `json:"external_meta,omitempty" gorm:"type:jsonb"`
	Wage           float64         `json:"wage,omitempty"`
	RefMemo        string          `json:"ref_memo,omitempty" gorm:"type:varchar(255)"`
	BankName       string          `json:"bank_name,omitempty" gorm:"type:varchar(255)"`
	BankBranch     string          `json:"bank_branch,omitempty" gorm:"type:varchar(255)"`
	ChequeNumber   string          `json:"cheque_number,omitempty" gorm:"type:varchar(255)"`
	ChequeDueDate  *time.Time      `json:"cheque_due_date,omitempty"`
	ChequeId       uint64          `gorm:"index" json:"cheque_id,omitempty"`
	Cheque         *Cheque         `json:"cheque,omitempty" gorm:"foreignKey:ChequeId"`
	Description    string          `json:"description,omitempty"`
	LineType       PaymentLineType `json:"line_type,omitempty"`
	Amount         float64         `json:"amount,omitempty"`
	PaymentId      uint64          `gorm:"index" json:"payment_id,omitempty"`
	Payment        *Payment        `json:"payment,omitempty" gorm:"foreignKey:PaymentId"`
	Meta           *commons.JSONB  `json:"meta,omitempty" gorm:"type:jsonb"`
	BookID         uint64          `json:"book_id,omitempty" gorm:"not null;index" valid:"required"`
	RefNumber      uint64          `json:"ref_number,omitempty"`
	PayTo          string          `json:"pay_to,omitempty" gorm:"type:varchar(255)"`
}
