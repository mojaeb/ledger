package dtos

import "time"

type ProductCardexReportInputDto struct {
	FromDate         *time.Time `json:"from_date"`
	ToDate           *time.Time `json:"to_date"`
	PersonId         uint64     `json:"person_id"`
	ProductId        uint64     `json:"product_id"`
	BookId           uint64     `json:"book_id"`
	Description      string     `json:"description"`
	WarehouseId      uint64     `json:"warehouse_id"`
	TenantId         int64      `json:"tenant_id"`
	IgnorePagination bool       `json:"has_paginate"`
	Page             uint       `json:"page"`
	PerPage          uint       `json:"per_page"`
}

type ProductCardexOutputLineDto struct {
	ProductId      uint64     `json:"product_id"`
	ProductCode    string     `json:"product_code"`
	ProductTitle   string     `json:"product_title"`
	DateTime       *time.Time `json:"date_time"`
	SheetId        uint64     `json:"sheet_id"`
	InvoiceId      uint64     `json:"invoice_id"`
	SheetName      string     `json:"sheet_name"`
	SheetEffect    int        `json:"sheet_effect"`
	Quantity       float64    `json:"quantity"`
	UnitName       string     `json:"unit_name"`
	Amount         float64    `json:"amount"`
	CostAmountUnit float64    `json:"cost_amount_unit"`
	CostAmount     float64    `json:"cost_amount"`
	WarehouseName  string     `json:"warehouse_name"`
	Description    string     `json:"description"`
	CostCalculated bool       `json:"cost_calculated"`
}

type ProductCardexTotalDto struct {
	SumIn     float64 `json:"sum_in"`
	SumOut    float64 `json:"sum_out"`
	AmountIn  float64 `json:"amount_in"`
	AmountOut float64 `json:"amount_out"`
}

type ProductCardexOutputDto struct {
	Records []ProductCardexOutputLineDto `json:"records"`
	Total   ProductCardexTotalDto        `json:"total"`
}
