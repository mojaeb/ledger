package models

import "time"

// Warehouse transfer statuses
const (
	TransferStatusSent     = "sent"
	TransferStatusReceived = "received"
)

// WarehouseTransfer moves goods between two warehouses: an issue sheet leaves the source when it is
// created (goods are "in transit") and a receipt sheet enters the destination when it is received.
// It has no journal: the inventory value does not change, only its location.
type WarehouseTransfer struct {
	Model
	FromWarehouseId uint64                   `json:"from_warehouse_id" gorm:"not null;index"`
	ToWarehouseId   uint64                   `json:"to_warehouse_id" gorm:"not null;index"`
	Status          string                   `json:"status" gorm:"type:varchar(20);default:sent;index"`
	SheetOutId      uint64                   `json:"sheet_out_id"`
	SheetInId       uint64                   `json:"sheet_in_id"`
	DateTime        *time.Time               `json:"date_time"`
	ReceivedAt      *time.Time               `json:"received_at,omitempty"`
	Description     string                   `json:"description"`
	Lines           []*WarehouseTransferLine `json:"lines" gorm:"foreignKey:TransferId"`
	BookId          uint64                   `json:"book_id" gorm:"index"`
	Version         int                      `json:"version" gorm:"default:1"`
}

// WarehouseTransferLine quantity is always in the product's base unit.
type WarehouseTransferLine struct {
	Model
	TransferId uint64  `json:"transfer_id" gorm:"index"`
	ProductId  uint64  `json:"product_id"`
	UnitId     uint64  `json:"unit_id"`
	Quantity   float64 `json:"quantity"`
}

// Consignment directions and statuses
const (
	ConsignmentIn  = "in"  // امانت‌گرفته: goods of someone else kept by us
	ConsignmentOut = "out" // امانت‌داده: our goods kept by someone else

	ConsignmentOpen              = "open"
	ConsignmentPartiallyReturned = "partially_returned"
	ConsignmentReturned          = "returned"
)

// Consignment tracks goods that are not owned by the holder. It is outside the main accounts.
type Consignment struct {
	Model
	Direction   string             `json:"direction" gorm:"type:varchar(10);not null;index"`
	PersonId    uint64             `json:"person_id" gorm:"not null;index"`
	WarehouseId uint64             `json:"warehouse_id"`
	Status      string             `json:"status" gorm:"type:varchar(30);default:open;index"`
	DateTime    *time.Time         `json:"date_time"`
	Description string             `json:"description"`
	Lines       []*ConsignmentLine `json:"lines" gorm:"foreignKey:ConsignmentId"`
	BookId      uint64             `json:"book_id" gorm:"index"`
	Version     int                `json:"version" gorm:"default:1"`
}

type ConsignmentLine struct {
	Model
	ConsignmentId    uint64  `json:"consignment_id" gorm:"index"`
	ProductId        uint64  `json:"product_id"`
	UnitId           uint64  `json:"unit_id"`
	Quantity         float64 `json:"quantity"`
	ReturnedQuantity float64 `json:"returned_quantity"`
}

// Stock take statuses
const (
	StockTakeDraft     = "draft"
	StockTakeFinalized = "finalized"
)

// StockTake is a physical count of one warehouse. Finalizing it books the differences.
type StockTake struct {
	Model
	WarehouseId     uint64           `json:"warehouse_id" gorm:"not null;index"`
	Status          string           `json:"status" gorm:"type:varchar(20);default:draft;index"`
	DateTime        *time.Time       `json:"date_time"`
	Description     string           `json:"description"`
	SurplusSheetId  uint64           `json:"surplus_sheet_id"`
	ShortageSheetId uint64           `json:"shortage_sheet_id"`
	Lines           []*StockTakeLine `json:"lines" gorm:"foreignKey:StockTakeId"`
	BookId          uint64           `json:"book_id" gorm:"index"`
	Version         int              `json:"version" gorm:"default:1"`
}

type StockTakeLine struct {
	Model
	StockTakeId uint64  `json:"stock_take_id" gorm:"index"`
	ProductId   uint64  `json:"product_id"`
	SystemQty   float64 `json:"system_qty"` // filled when the take is finalized
	CountedQty  float64 `json:"counted_qty"`
	Diff        float64 `json:"diff"` // counted - system
}

// BarcodeTemplate is a label layout (millimetres) for printing product barcodes.
type BarcodeTemplate struct {
	Model
	Name      string  `json:"name" gorm:"type:varchar(100);not null"`
	WidthMm   float64 `json:"width_mm"`
	HeightMm  float64 `json:"height_mm"`
	Fields    string  `json:"fields" gorm:"type:text"` // JSON layout of name/price/barcode/code on the label
	IsDefault bool    `json:"is_default" gorm:"default:false"`
}
