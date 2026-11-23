package controllers

import (
	"goledger/goledger-core/dtos"
	"goledger/goledger-core/models"
)

type (
	ExtraAccountType   = models.ExtraAccountType
	ExtraAccount       = models.ExtraAccount
	Account            = models.Account
	AccountGroup       = models.AccountGroup
	Book               = models.Book
	Journal            = models.Journal
	Template           = models.Template
	Member             = models.Member
	TrialBalanceDTO    = dtos.TrialBalanceDTO
	Setting            = models.Setting
	TrialBalance       = dtos.TrialBalanceReportDTO
	BalanceSheet       = dtos.BalanceSheetDTO
	GeneralJournalDto  = dtos.GeneralJournalDto
	ProfitAndLossDTO   = dtos.ProfitAndLossDTO
	AccountOverviewDTO = dtos.AccountOverviewDTO
	Map                struct {
		Result map[string]interface{} `json:"result"`
	}
)
