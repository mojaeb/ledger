package models

import (
	"time"
)

type ChequeHistory struct {
	Model
	ChequeId     uint64       `json:"cheque_id,omitempty"`
	Cheque       *Cheque      `json:"cheque,omitempty" gorm:"foreignKey:ChequeId"`
	ChequeStatus ChequeStatus `json:"cheque_status,omitempty"`
	Description  string       `json:"description,omitempty"`
	DateTime     *time.Time   `json:"date_time,omitempty"`
	JournalId    uint64       `json:"journal_id,omitempty"`
	Journal      *Journal     `json:"journal,omitempty" gorm:"foreignKey:JournalId"`
}
