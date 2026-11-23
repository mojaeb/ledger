package dtos

import (
	"goledger/goledger-core/models"
	"time"
)

type InvoiceLedgerInputDto struct {
	FromDate         *time.Time `json:"from_date"`
	ToDate           *time.Time `json:"to_date"`
	PersonId         uint64     `json:"person_id"`
	ProductId        uint64     `json:"product_id"`
	InvoiceType      uint64     `json:"invoice_type"`
	BookId           uint64     `json:"book_id"`
	Description      string     `json:"description"`
	WarehouseId      uint64     `json:"warehouse_id"`
	TenantId         int64      `json:"tenant_id"`
	IgnorePagination bool       `json:"has_paginate"`
	Page             uint       `json:"page"`
	PerPage          uint       `json:"per_page"`

	ProductName   string `json:"product_name"`
	PersonName    string `json:"person_name"`
	WarehouseName string `json:"warehouse_name"`
}

type InvoiceLedgerOutputLineDto struct {
	ProductId       uint64             `json:"product_id"`
	ProductName     string             `json:"product_name"`
	PersonCode      uint64             `json:"person_code"`
	PersonName      string             `json:"person_name"`
	WarehouseId     uint64             `json:"warehouse_id"`
	WarehouseName   string             `json:"warehouse_name"`
	UnitId          uint64             `json:"unit_id"`
	UnitName        string             `json:"unit_name"`
	UnitPrice       float64            `json:"unit_price"`
	UnitQuantity    float64            `json:"unit_quantity"`
	BigUnitId       uint64             `json:"big_unit_id"`
	BigUnitName     string             `json:"big_unit_name"`
	BigUnitPrice    float64            `json:"big_unit_price"`
	BigUnitQuantity float64            `json:"big_unit_quantity"`
	UnitRatio       float64            `json:"unit_ratio"`
	Quantity        float64            `json:"quantity"`
	AmountBefore    float64            `json:"amount_before"`
	Amount          float64            `json:"amount"`
	AmountAfter     float64            `json:"amount_after"`
	AmountTax       float64            `json:"amount_tax"`
	AmountDiscount  float64            `json:"amount_discount"`
	InvoiceId       uint64             `json:"invoice_id"`
	InvoiceType     models.InvoiceType `json:"invoice_type"`
	Description     string             `json:"description"`
	Datetime        *time.Time         `json:"datetime"`
	RefNumber       string             `json:"ref_number"`
	ContactName     string             `json:"contact_name"`
	ContactPhone    string             `json:"contact_phone"`
	PayedAmount     float64            `json:"payed_amount"`
	IsCleared       bool               `json:"is_cleared"`
	JournalId       uint64             `json:"journal_id"`
}

type InvoiceLedgerOutputDto []*InvoiceLedgerOutputLineDto
