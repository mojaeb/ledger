package dtos

import (
	"goledger/goledger-core/models"
)

type TrialBalanceDTO struct {
	Id        uint            `json:"Id"`
	Code      string          `json:"code"`
	Name      string          `json:"name"`
	SumDebit  float64         `json:"sum_debit"`
	SumCredit float64         `json:"sum_credit"`
	Balance   float64         `json:"balance"`
	Account   *models.Account `json:"account"`
}
