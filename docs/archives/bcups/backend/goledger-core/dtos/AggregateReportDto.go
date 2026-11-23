package dtos

import "time"

type AggregateReportLineDto struct {
	ProductId     uint64  `json:"product_id"`
	ProductCode   uint64  `json:"product_code"`
	UnitName      string  `json:"unit_name"`
	ProductTitle  string  `json:"product_title"`
	WarehouseName string  `json:"warehouse_name"`
	SumIn         float64 `json:"sum_in"`
	SumOut        float64 `json:"sum_out"`
	AmountIn      float64 `json:"amount_in"`
	AmountOut     float64 `json:"amount_out"`
}

type AggregateReportDto []AggregateReportLineDto

type AggregateReportInputDto struct {
	TenantId    int64      `json:"tenant_id"`
	Page        uint       `json:"page"`
	PerPage     uint       `json:"per_page"`
	FromDate    *time.Time `json:"from_date"`
	ToDate      *time.Time `json:"to_date"`
	BookId      int64      `json:"book_id"`
	ProductId   uint64     `json:"product_id"`
	WarehouseId uint64     `json:"warehouse_id"`
}
