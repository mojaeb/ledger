package dtos

import "time"
import "goledger/goledger-core/models"

type BalanceSheetDTO struct {
	Assets              []*BalanceSheet `json:"assets"`
	Liabilities         []*BalanceSheet `json:"liabilities"`
	StockHolderEquities []*BalanceSheet `json:"stock_holder_equities"`

	TotalAssets              float64 `json:"total_assets"`
	TotalLiabilities         float64 `json:"total_liabilities"`
	TotalStockHolderEquities float64 `json:"total_stock_holder_equities"`

	Datetime time.Time      `json:"datetime"`
	Tenant   *models.Tenant `json:"-"`
}

type BalanceSheet struct {
	AccountName string  `json:"account_name"`
	AccountCode string  `json:"account_code"`
	GroupName   string  `json:"group_name"`
	GroupId     uint    `json:"group_id"`
	Balance     float64 `json:"balance"`
}
