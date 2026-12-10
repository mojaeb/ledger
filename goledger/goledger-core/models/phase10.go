package models

import "time"

// Production order modes and statuses
const (
	ProductionModeFixed    = "fixed"    // analysis by formula: the planned consumption is booked
	ProductionModeVariable = "variable" // analysis by real consumption: the actual quantities are booked

	ProductionDraft     = "draft"
	ProductionFinalized = "finalized"
	ProductionCanceled  = "canceled"
)

// ProductionFormulaGroup groups formulas (e.g. "furniture").
type ProductionFormulaGroup struct {
	Model
	Name   string `json:"name" gorm:"type:varchar(150);not null"`
	BookId uint64 `json:"book_id" gorm:"index"`
}

// ProductionFormula is a versioned recipe. Editing a formula never changes a saved row: it creates the next
// version (same RootId) and deactivates the previous one, so an order always keeps the version it was made with.
type ProductionFormula struct {
	Model
	GroupId      uint64                   `json:"group_id,omitempty" gorm:"index"`
	RootId       uint64                   `json:"root_id" gorm:"index"` // id of the first version
	Version      int                      `json:"version" gorm:"default:1"`
	IsActive     bool                     `json:"is_active" gorm:"default:true;index"`
	Name         string                   `json:"name" gorm:"type:varchar(150)"`
	ProductId    uint64                   `json:"product_id" gorm:"not null;index"`
	Product      *Product                 `json:"product,omitempty" gorm:"foreignKey:ProductId"`
	OutputQty    float64                  `json:"output_qty"`
	LaborCost    float64                  `json:"labor_cost"`
	OverheadCost float64                  `json:"overhead_cost"`
	Items        []*ProductionFormulaItem `json:"items" gorm:"foreignKey:FormulaId"`
	BookId       uint64                   `json:"book_id" gorm:"index"`
}

// ProductionFormulaItem quantities are per OutputQty of the formula.
type ProductionFormulaItem struct {
	Model
	FormulaId         uint64   `json:"formula_id" gorm:"index"`
	MaterialProductId uint64   `json:"material_product_id" gorm:"not null;index"`
	Material          *Product `json:"material,omitempty" gorm:"foreignKey:MaterialProductId"`
	Qty               float64  `json:"qty"`
	UnitId            uint64   `json:"unit_id"`
	AltGroup          string   `json:"alt_group,omitempty" gorm:"type:varchar(40)"`
	WastePercent      float64  `json:"waste_percent"`
	Priority          int      `json:"priority"`
}

// ProductionOrder produces Qty of a product with a formula version. It books three things when finalized:
// the materials leave the material warehouse (inventory sheet), labor and overhead are charged to work in
// process (journal), and the finished goods enter the product warehouse at their full cost (inventory sheet).
type ProductionOrder struct {
	Model
	FormulaId       uint64                 `json:"formula_id" gorm:"not null;index"`
	FormulaVersion  int                    `json:"formula_version"`
	ProductId       uint64                 `json:"product_id" gorm:"index"`
	Qty             float64                `json:"qty"`        // planned output
	ActualQty       float64                `json:"actual_qty"` // really produced (good units), set when finalized
	Mode            string                 `json:"mode" gorm:"type:varchar(10);default:fixed"`
	ExpandSemis     bool                   `json:"expand_semis"`
	Status          string                 `json:"status" gorm:"type:varchar(12);default:draft;index"`
	WarehouseOutId  uint64                 `json:"warehouse_out_id"`
	WarehouseInId   uint64                 `json:"warehouse_in_id"`
	DateTime        *time.Time             `json:"date_time"`
	Description     string                 `json:"description"`
	LaborCost       float64                `json:"labor_cost"`
	OverheadCost    float64                `json:"overhead_cost"`
	MaterialCost    float64                `json:"material_cost"`
	TotalCost       float64                `json:"total_cost"`
	UnitCost        float64                `json:"unit_cost"`
	ConsumeSheetId  uint64                 `json:"consume_sheet_id"`
	ReceiptSheetId  uint64                 `json:"receipt_sheet_id"`
	JournalId       uint64                 `json:"journal_id"` // labor and overhead journal
	Items           []*ProductionOrderItem `json:"items" gorm:"foreignKey:OrderId"`
	BookId          uint64                 `json:"book_id" gorm:"index"`
	Version         int                    `json:"version" gorm:"default:1"`
}

// ProductionOrderItem is one material: the planned quantity comes from the formula, the actual one from the
// finalization (equal to the planned one in fixed mode).
type ProductionOrderItem struct {
	Model
	OrderId           uint64  `json:"order_id" gorm:"index"`
	MaterialProductId uint64  `json:"material_product_id" gorm:"index"`
	PlannedQty        float64 `json:"planned_qty"`
	ActualQty         float64 `json:"actual_qty"`
	UnitCost          float64 `json:"unit_cost"` // mean cost when finalized
}
