package dtos

import "time"

type IncomeReportInput struct {
	BookId   int       `json:"book_id"`
	TenantId int       `json:"tenant_id"`
	FromDate time.Time `json:"from_date"`
	ToDate   time.Time `json:"to_date"`
}
