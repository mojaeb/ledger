package models

import "time"

// Fixed asset statuses
const (
	AssetActive            = "active"
	AssetFullyDepreciated  = "fully_depreciated"
	AssetDisposed          = "disposed"
)

// AssetGroup holds the accounts shared by its assets.
type AssetGroup struct {
	Model
	Name                       string `json:"name" gorm:"type:varchar(150);not null"`
	AssetAccountCode           uint64 `json:"asset_account_code"`
	AccumulatedAccountCode     uint64 `json:"accumulated_account_code"`
	DepreciationExpenseAccount uint64 `json:"depreciation_expense_account_code"`
	MaintenanceExpenseAccount  uint64 `json:"maintenance_expense_account_code"`
	DefaultMethod              string `json:"default_method" gorm:"type:varchar(20)"`
	DefaultLifeMonths          int    `json:"default_life_months"`
	BookId                     uint64 `json:"book_id" gorm:"index"`
}

// AssetDepreciationRate is an editable table of legal/company depreciation rates (the tax rates change over
// time, so no values are shipped; the table is filled by the accountant).
type AssetDepreciationRate struct {
	Model
	Title       string  `json:"title" gorm:"type:varchar(200);not null"`
	Method      string  `json:"method" gorm:"type:varchar(20)"`
	LifeMonths  int     `json:"life_months"`
	RatePercent float64 `json:"rate_percent"`
	Note        string  `json:"note"`
}

// FixedAsset is a depreciable asset. Cost, salvage value, life and method never change after the first
// depreciation (a capital repair is the only way to raise the cost, through AssetMaintenance).
type FixedAsset struct {
	Model
	Code                   string     `json:"code" gorm:"type:varchar(50);not null;uniqueIndex:ux_asset_code"`
	Name                   string     `json:"name" gorm:"type:varchar(200);not null"`
	GroupId                uint64     `json:"group_id" gorm:"not null;index"`
	Group                  *AssetGroup `json:"group,omitempty" gorm:"foreignKey:GroupId"`
	PurchaseDate           *time.Time `json:"purchase_date"` // depreciation starts here
	Cost                   float64    `json:"cost"`
	Salvage                float64    `json:"salvage"`
	LifeMonths             int        `json:"life_months"`
	Method                 string     `json:"method" gorm:"type:varchar(20)"`
	RatePercent            float64    `json:"rate_percent"` // declining method; 0 = double the straight-line rate
	TotalUnits             float64    `json:"total_units"`  // units method
	Location               string     `json:"location"`
	InvoiceId              uint64     `json:"invoice_id,omitempty" gorm:"index"` // the purchase invoice
	Status                 string     `json:"status" gorm:"type:varchar(20);default:active;index"`
	AccumulatedDepreciation float64   `json:"accumulated_depreciation"`
	PeriodsDone            int        `json:"periods_done"`
	BookId                 uint64     `json:"book_id" gorm:"index;uniqueIndex:ux_asset_code"`
	Version                int        `json:"version" gorm:"default:1"`
}

// AssetDepreciation is the depreciation of one asset in one period; an asset has at most one per period.
type AssetDepreciation struct {
	Model
	AssetId   uint64     `json:"asset_id" gorm:"not null;uniqueIndex:ux_asset_period"`
	Period    string     `json:"period" gorm:"type:varchar(7);not null;uniqueIndex:ux_asset_period"` // "1405-09"
	PeriodEnd *time.Time `json:"period_end" gorm:"index"`
	Amount    float64    `json:"amount"`
	UnitsUsed float64    `json:"units_used"`
	JournalId uint64     `json:"journal_id"`
	BookId    uint64     `json:"book_id" gorm:"index"`
}

// AssetMaintenance is a repair: capital ones raise the asset cost, the others are expenses.
type AssetMaintenance struct {
	Model
	AssetId     uint64     `json:"asset_id" gorm:"not null;index"`
	Date        *time.Time `json:"date"`
	Cost        float64    `json:"cost"`
	IsCapital   bool       `json:"is_capital"`
	Description string     `json:"description"`
	JournalId   uint64     `json:"journal_id"`
	BookId      uint64     `json:"book_id" gorm:"index"`
}

// AssetDisposal records the sale or scrapping of an asset.
type AssetDisposal struct {
	Model
	AssetId               uint64     `json:"asset_id" gorm:"not null;uniqueIndex"`
	Date                  *time.Time `json:"date"`
	Type                  string     `json:"type" gorm:"type:varchar(10)"` // sale | scrap
	Proceeds              float64    `json:"proceeds"`
	AccumulatedAtDisposal float64    `json:"accumulated_at_disposal"`
	BookValueAtDisposal   float64    `json:"book_value_at_disposal"`
	GainLoss              float64    `json:"gain_loss"`
	JournalId             uint64     `json:"journal_id"`
	BookId                uint64     `json:"book_id" gorm:"index"`
}
