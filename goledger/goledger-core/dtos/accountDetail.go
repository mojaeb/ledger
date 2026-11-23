package dtos

import (
	"goledger/goledger-core/models"
)

type AccountOverviewDTO struct {
	Account          *models.Account      `json:"account"`
	ExtraAccount     *models.ExtraAccount `json:"extra_account"`
	TransactionCount int64                `json:"transaction_count"`
	Turnover         Turnover             `json:"turnover"`
}

type Turnover struct {
	TotalDebit  float64 `json:"total_debit"`
	TotalCredit float64 `json:"total_credit"`
	Balance     float64 `json:"balance"`
}
