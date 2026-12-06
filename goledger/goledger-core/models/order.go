package models

import "time"

// Order types
const (
	OrderTypeSale     = "sale"
	OrderTypePurchase = "purchase"
)

// Order statuses
const (
	OrderStatusNew                = "new"
	OrderStatusInProgress         = "in_progress"
	OrderStatusPartiallyDelivered = "partially_delivered"
	OrderStatusCompleted          = "completed"
	OrderStatusCanceled           = "canceled"
)

// Order is a customer order (sale) or a purchase order. Orders never create accounting journals;
// only the invoices they are converted into do.
type Order struct {
	Model
	Type         string        `json:"type" gorm:"type:varchar(20);not null;index"`
	Serial       uint64        `json:"serial"`
	Status       string        `json:"status" gorm:"type:varchar(30);not null;default:new;index"`
	DateTime     *time.Time    `json:"date_time"`
	DueDate      *time.Time    `json:"due_date,omitempty"`
	Person       *ExtraAccount `json:"person,omitempty" gorm:"foreignKey:PersonId"`
	PersonId     uint64        `json:"person_id" gorm:"index"`
	Warehouse    *Warehouse    `json:"warehouse,omitempty" gorm:"foreignKey:WarehouseId"`
	WarehouseId  uint64        `json:"warehouse_id"`
	PriceLevelId uint64        `json:"price_level_id,omitempty"`
	VisitorId    uint64        `json:"visitor_id,omitempty"`
	RefNumber    string        `json:"ref_number"`
	Description  string        `json:"description"`
	Amount       float64       `json:"amount"`
	Lines        []*OrderLine  `json:"lines" gorm:"foreignKey:OrderId"`
	Book         *Book         `json:"book,omitempty" gorm:"foreignKey:BookId"`
	BookId       uint64        `json:"book_id" gorm:"index"`
	// Version is the optimistic-lock counter.
	Version int `json:"version" gorm:"default:1"`
}

// OrderLine keeps the ordered and the already converted (invoiced) quantity so a
// partial conversion preserves the remaining quantity.
type OrderLine struct {
	Model
	OrderId           uint64   `json:"order_id" gorm:"index"`
	Product           *Product `json:"product,omitempty" gorm:"foreignKey:ProductId"`
	ProductId         uint64   `json:"product_id"`
	UnitId            uint64   `json:"unit_id"`
	Description       string   `json:"description"`
	Quantity          float64  `json:"quantity"`
	ConvertedQuantity float64  `json:"converted_quantity"`
	UnitPrice         float64  `json:"unit_price"`
	DiscountAmount    float64  `json:"discount_amount"`
	Amount            float64  `json:"amount"`
	BookId            uint64   `json:"book_id" gorm:"index"`
}

// OrderInvoice links an order to every invoice created from it (one order may produce several).
type OrderInvoice struct {
	Model
	OrderId   uint64 `json:"order_id" gorm:"index;uniqueIndex:ux_order_invoice"`
	InvoiceId uint64 `json:"invoice_id" gorm:"index;uniqueIndex:ux_order_invoice"`
	// Quantities is a JSON array (one number per order line, in line order) with the quantity this
	// invoice consumed, so the conversion can be undone exactly.
	Quantities string `json:"quantities" gorm:"type:text"`
}

// PrintTemplate is a tenant-defined layout used to print documents (invoice, receipt, ...).
type PrintTemplate struct {
	Model
	DocType   string `json:"doc_type" gorm:"type:varchar(50);not null;index"`
	Name      string `json:"name" gorm:"type:varchar(100);not null"`
	Paper     string `json:"paper" gorm:"type:varchar(20);not null;default:A4"` // A4 | A5 | thermal
	Content   string `json:"content" gorm:"type:text"`                          // HTML body with {{placeholders}}
	Footer    string `json:"footer,omitempty" gorm:"type:text"`
	IsDefault bool   `json:"is_default" gorm:"default:false"`
}
