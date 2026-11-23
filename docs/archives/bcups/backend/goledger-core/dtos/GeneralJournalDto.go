package dtos

import (
	"github.com/jinzhu/gorm/dialects/postgres"
	"goledger/goledger-core/models"
	"time"
)

type GeneralJournalDto struct {
	Rows    []GeneralJournalRecordDTO `json:"rows"`
	Before  GeneralJournalTotal       `json:"before"`
	Total   GeneralJournalTotal       `json:"total"`
	Account *models.Account           `json:"account"`
}

type GeneralJournalRecordDTO struct {
	TransactionDate    time.Time      `json:"transaction_date"`
	JournalId          uint           `json:"journal_id"`
	AccountName        string         `json:"account_name"`
	AccountCode        string         `json:"account_code"`
	GeneralAccountName string         `json:"general_account_name"`
	GeneralAccountCode string         `json:"general_account_code"`
	ExtraAccountName   string         `json:"extra_account_name"`
	ExtraAccountCode   string         `json:"extra_account_code"`
	AccountId          uint64         `json:"account_id"`
	GeneralAccountId   uint64         `json:"general_account_id"`
	ExtraAccountId     uint64         `json:"extra_account_id"`
	Description        string         `json:"description"`
	Debit              float64        `json:"debit"`
	Credit             float64        `json:"credit"`
	Reminder           float64        `json:"reminder"`
	Meta               postgres.Jsonb `json:"meta,omitempty"`
}

type GeneralJournalTotal struct {
	Debit    float64 `json:"debit"`
	Credit   float64 `json:"credit"`
	Reminder float64 `json:"reminder"`
}
