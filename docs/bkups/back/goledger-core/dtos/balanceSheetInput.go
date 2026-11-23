package dtos

import "time"

type BalanceSheetInput struct {
	TenantId int
	BookId   int
	FromDate time.Time
	ToDate   time.Time
}
