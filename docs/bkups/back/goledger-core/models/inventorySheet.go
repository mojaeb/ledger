package models

import (
	"errors"
	commons2 "goledger/goledger-core/commons"
	"goledger/goledger-core/error_messages"
	"gorm.io/gorm"
	"time"
)

type InventorySheet struct {
	Model
	Records         []*InventoryRecord  `json:"records" gorm:"foreignKey:InventorySheetId"`
	Warehouse       *Warehouse          `json:"warehouse" gorm:"foreignKey:WarehouseId"`
	WarehouseId     uint64              `json:"warehouse_id"`
	Person          *ExtraAccount       `json:"person" gorm:"foreignKey:PersonId"`
	PersonId        uint64              `json:"person_id"`
	DateTime        *time.Time          `json:"date_time"`
	Description     string              `json:"description"`
	JournalId       uint64              `json:"journal_id"`
	Journal         *Journal            `json:"journal" gorm:"foreignKey:JournalId"`
	InventoryEffect InventoryEffect     `json:"inventory_effect"`
	SheetType       *InventorySheetType `json:"sheet_type" gorm:"foreignKey:SheetTypeId"`
	SheetTypeId     uint64              `json:"sheet_type_id"`
	InvoiceId       uint64              `json:"invoice_id"`
	RefMemo         string              `json:"ref_memo" gorm:"type:varchar(255)"`
	IsAutomatic     bool                `json:"is_automatic"`
	BookId          uint64              `json:"book_id"`
	CostAmount      float64             `json:"cost_amount"`
}

type InventoryRecord struct {
	Model
	Description        string          `json:"description"`
	DateTime           *time.Time      `json:"date_time"`
	InventorySheetId   uint64          `json:"inventory_sheet_id"`
	InventorySheet     *InventorySheet `json:"inventory_sheet" gorm:"foreignKey:InventorySheetId"`
	Warehouse          *Warehouse      `json:"warehouse" gorm:"foreignKey:WarehouseId"`
	WarehouseId        uint64          `json:"warehouse_id"`
	Product            *Product        `json:"product" gorm:"foreignKey:ProductId"`
	ProductId          uint64          `json:"product_id"`
	InventoryEffect    InventoryEffect `json:"inventory_effect"`
	Quantity           float64         `json:"quantity"`
	QuantityBigUnit    float64         `json:"quantity_big_unit"`
	QuantityUnit       float64         `json:"quantity_unit"`
	Unit               *ProductUnit    `json:"unit" gorm:"foreignKey:UnitId"`
	UnitId             uint64          `json:"unit_id"`
	BigUnit            *ProductUnit    `json:"big_unit" gorm:"foreignKey:BigUnitId"`
	BigUnitId          uint64          `json:"big_unit_id"`
	UnitRatio          float64         `json:"unit_ratio"`
	BookId             uint64          `json:"book_id"`
	Amount             float64         `json:"amount"`
	Inventory          float64         `json:"inventory"`
	InventoryWarehouse float64         `json:"inventory_warehouse"`
	Meta               *commons2.JSONB `json:"meta" gorm:"type:jsonb"`
	CostAmount         float64         `json:"cost_amount"`
	CostUnitAmount     float64         `json:"cost_unit_amount"`
	UnitAmount         float64         `json:"unit_amount"`
	CostCalculated     bool            `json:"cost_calculated" gorm:"defaultValue:false"`
}

func (r *InventoryRecord) FetchProductAndQuantity(sheetType *InventorySheetType, db *gorm.DB, resetInventory bool) error {
	var product Product
	err := db.Model(&Product{}).Preload("ExtraAccount").Where("id = ? and is_service <> true", r.ProductId).Find(&product).Error
	if err != nil {
		return err
	}

	if product.ID == 0 {
		err = errors.New(error_messages.ProductNotfound)
		return err
	}
	r.Product = &product

	r.Quantity = 0

	if r.QuantityUnit < 0 {
		r.QuantityUnit = 0
	}

	if r.QuantityBigUnit < 0 {
		r.QuantityBigUnit = 0
	}

	if r.UnitId <= 0 {
		r.UnitId = product.UnitId
	}

	if r.BigUnitId <= 0 {
		r.BigUnitId = product.BigUnitId
	}

	if r.UnitRatio <= 0 {
		r.UnitRatio = product.UnitRatio
	}

	r.Quantity = (r.QuantityBigUnit * r.UnitRatio) + r.QuantityUnit
	if resetInventory {
		r.Inventory = r.Quantity * float64(r.InventoryEffect)

	} else {
		r.Inventory = product.Inventory + (r.Quantity * float64(r.InventoryEffect))
	}

	//switch sheetType.PriceCalculationType {
	//case InventoryPriceCalculationWeightedMean:
	//	r.CostUnitAmount = roundAmount(((r.UnitAmount * r.Quantity) + (product.CostMeanAmount * product.Inventory)) / (r.Quantity + product.Inventory))
	//	r.CostAmount = r.CostUnitAmount * r.Quantity
	//	if r.Amount == 0 {
	//		r.Amount = r.CostAmount
	//	}
	//
	//	break
	//case InventoryPriceCalculationLifo:
	//	r.CostUnitAmount = product.CostLifoAmount
	//	r.CostAmount = product.CostLifoAmount * r.Quantity
	//	if r.Amount == 0 {
	//		r.Amount = r.CostAmount
	//	}
	//	break
	//default:
	//
	//	break
	//}

	return nil
}

type InventorySheetType struct {
	Model
	Title                string                        `json:"title" gorm:"type:varchar(255)"`
	Effect               InventoryEffect               `json:"effect"`
	IsDefault            bool                          `json:"is_default"`
	DebitAccountCode     uint64                        `json:"debit_account_code"`
	CreditAccountCode    uint64                        `json:"credit_account_code"`
	InsertJournal        bool                          `json:"insert_journal"`
	PriceCalculationType InventoryPriceCalculationType `json:"price_calculation_type"`
	Category             InventorySheetTypeCategory    `json:"category" gorm:"default:general"`
}

type InventoryEffect int

const (
	InventoryEffectIncrease InventoryEffect = 1
	InventoryEffectDecrease InventoryEffect = -1
)

type InventoryPriceCalculationType int

const (
	InventoryPriceCalculationWeightedMean InventoryPriceCalculationType = 0
	InventoryPriceCalculationLifo         InventoryPriceCalculationType = 1
	InventoryPriceCalculationFifo         InventoryPriceCalculationType = 2
)

type InventorySheetTypeCategory string

const (
	InventorySheetTypeGeneral InventorySheetTypeCategory = "general"
	InventorySheetTypeOpening InventorySheetTypeCategory = "opening"
)
