package dtos

import "time"

type ReportFilter struct {
	FromDate           *string    `json:"from_date"`
	ToDate             *string    `json:"to_date"`
	Id                 string     `json:"id"`
	Description        string     `json:"description"`
	Amount             float64    `json:"amount"`
	PersonName         string     `json:"person_name"`
	WarehouseName      string     `json:"warehouse_name"`
	Datetime           *time.Time `json:"datetime"`
	JournalId          *uint64
	ExtraAccountSource string `json:"extra_account_source"`
	ProductName        string `json:"product_name"`
	ExtraAccountDest   string `json:"extra_account_dest"`
}
