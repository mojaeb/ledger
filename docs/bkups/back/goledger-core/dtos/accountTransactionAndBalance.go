package dtos

import (
	"github.com/jinzhu/gorm/dialects/postgres"
	"time"
)

type AccountTransactionAndBalance struct {
	// transaction properties
	Debit     float64        `json:"debit"`
	Credit    float64        `json:"credit"`
	Memo      string         `json:"memo"`
	Meta      postgres.Jsonb `json:"meta"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
}

type AccountCurrentTransactionAndBalance struct {
	SumDebit  float64 `json:"sum_debit"`
	SumCredit float64 `json:"sum_credit"`
	Balance   float64 `json:"balance"`
}
