package dtos

import (
	"goledger/goledger-core/models"
)

type JournalsListReportDTO struct {
	Journals     []models.Journal `json:"journals"`
	CompanyName  string           `json:"company_name"`
	LimitMessage string           `json:"limit_message"`
	FromDate     string           `json:"from_date"`
	ToDate       string           `json:"to_date"`
	FromCode     string           `json:"from_code"`
	ToCode       string           `json:"to_code"`
	AccountName  string           `json:"account_name"`
}
