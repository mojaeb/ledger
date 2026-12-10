package models

import (
	"encoding/json"
	"errors"
	"goledger/goledger-core/commons"
	"goledger/goledger-core/error_messages"
	"math"
	"strings"

	//	"goledger/utils"
	"gorm.io/gorm"
	"time"
)

type Invoice struct {
	Model
	DateTime             *time.Time      `json:"date_time"`
	Serial               uint64          `json:"serial"`
	Person               *ExtraAccount   `json:"person" gorm:"foreignKey:PersonId"`
	PersonId             uint64          `json:"person_id"`
	PersonExternalCode   string          `json:"person_external_code,omitempty"`
	PersonExternalName   string          `json:"person_external_name,omitempty"`
	PersonExternalMeta   *commons.JSONB  `json:"person_external_meta,omitempty" gorm:"type:jsonb"`
	Lines                []*InvoiceLine  `json:"lines" gorm:"foreignKey:InvoiceId"`
	InvoiceType          InvoiceType     `json:"invoice_type"`
	Journal              *Journal        `json:"journal" gorm:"foreignKey:JournalId"`
	JournalId            uint64          `json:"journal_id"`
	InventorySheetId     uint64          `json:"inventory_sheet_id"`
	InventorySheet       *InventorySheet `json:"inventory_sheet" gorm:"foreignKey:InventorySheetId"`
	PaymentId            uint64          `json:"payment_id"`
	Payment              *Payment        `json:"payment" gorm:"foreignKey:PaymentId"`
	TaxAmount            float64         `json:"tax_amount"`
	DiscountAmount       float64         `json:"discount_amount"`
	Amount               float64         `json:"amount"`
	BeforeDiscountAmount float64         `json:"before_discount_amount"`
	AfterDiscountAmount  float64         `json:"after_discount_amount"`
	Description          string          `json:"description"`
	WarehouseId          uint64          `json:"warehouse_id"`
	Warehouse            *Warehouse      `json:"warehouse" gorm:"foreignKey:WarehouseId"`
	RoundAmount          float64         `json:"round_amount"`
	RefNumber            string          `json:"ref_number"`
	VisitorId            uint64          `json:"visitor_id"`
	Visitor              *ExtraAccount   `json:"visitor,omitempty" gorm:"foreignKey:VisitorId"`
	CommissionPercent    *float64        `json:"commission_percent,omitempty"`
	CommissionAmount     float64         `json:"commission_amount"`
	BookId               uint64          `json:"book_id"`
	Book                 *Book           `json:"book" gorm:"foreignKey:BookId"`
	ContactName          string          `json:"contact_name,omitempty"`
	ContactPhone         string          `json:"contact_phone,omitempty"`
	Meta                 *commons.JSONB  `json:"meta,omitempty" gorm:"type:jsonb"`
	VoidInvoiceId        uint64          `json:"void_invoice_id,omitempty"`
	VoidInvoice          *Invoice        `json:"void_invoice,omitempty" gorm:"foreignKey:VoidInvoiceId"`
	TotalServiceAmount   float64         `json:"total_service_amount"`
	TotalGoodsAmount     float64         `json:"total_goods_amount"`
	IsAutomatic          bool            `json:"is_automatic"`
	PayedAmount          float64         `json:"payed_amount"`
	IsCleared            bool            `json:"is_cleared"`
	// phase 2
	PriceLevelId     uint64  `json:"price_level_id,omitempty" gorm:"index"`
	ShippingAmount   float64 `json:"shipping_amount"`
	ExtraCostAmount  float64 `json:"extra_cost_amount"`
	CounterpartyName string  `json:"counterparty_name,omitempty"`
	// DueDate is when the unsettled amount is due (used by reminders)
	DueDate *time.Time `json:"due_date,omitempty" gorm:"index"`
	// Version is the optimistic-lock counter: every update must send the version it read.
	Version          int     `json:"version" gorm:"default:1"`
	SourceProformaID *uint64 `json:"source_proforma_id,omitempty" gorm:"index"`
}

func (invoice *Invoice) BeforeCreate(db *gorm.DB) error {
	var max uint64

	err := db.Raw("select COALESCE(max(serial),0) from invoices where invoice_type=? and book_id=?", invoice.InvoiceType, invoice.BookId).Scan(&max).Error
	if err != nil {
		return err
	}

	//err = invoice.CalculateAmounts(db)
	//if err != nil {
	//	//		utils.Log("error", err.Error())
	//	return err
	//}
	invoice.Serial = max + 1

	return nil
}

func (invoice *Invoice) BeforeSave(db *gorm.DB) error {
	if invoice.Amount == invoice.PayedAmount {
		invoice.IsCleared = true
	} else {
		invoice.IsCleared = false
	}
	return nil
}

//func (invoice *Invoice) BeforeUpdate(db *gorm.DB) error {
//
//	err := calculateAmounts(invoice, db)
//	if err != nil {
//		//	utils.Log("error", err.Error())
//		return err
//	}
//
//	return nil
//}

type InvoiceLine struct {
	Model
	InvoiceId                   uint64           `json:"invoice_id"`
	Invoice                     *Invoice         `json:"invoice" gorm:"foreignKey:InvoiceId"`
	ProductId                   uint64           `json:"product_id"`
	Product                     *Product         `json:"product" gorm:"foreignKey:ProductId"`
	ProductExternalCode         string           `json:"product_external_code,omitempty"`
	ProductExternalTitle        string           `json:"product_external_title,omitempty"`
	ProductExternalIgnoreTax    bool             `json:"product_external_ignore_tax,omitempty"`
	ProductExternalIsService    bool             `json:"product_external_is_service,omitempty"`
	ProductExternalUnitTitle    string           `json:"product_external_unit_title,omitempty"`
	ProductExternalBigUnitTitle string           `json:"product_external_big_unit_title,omitempty"`
	Description                 string           `json:"description"`
	TaxAmount                   float64          `json:"tax_amount" `
	DiscountAmount              float64          `json:"discount_amount" `
	UnitPrice                   float64          `json:"unit_price" `
	BigUnitPrice                float64          `json:"big_unit_price"`
	UnitId                      uint64           `json:"unit_id"`
	Unit                        *ProductUnit     `json:"unit" gorm:"foreignKey:UnitId"`
	BigUnitId                   uint64           `json:"big_unit_id,omitempty"`
	BigUnit                     *ProductUnit     `json:"big_unit,omitempty" gorm:"foreignKey:BigUnitId"`
	UnitRatio                   float64          `json:"unit_ratio" gorm:"default:0"`
	Quantity                    float64          `json:"quantity"`
	QuantityUnit                float64          `json:"quantity_unit"`
	QuantityBigUnit             float64          `json:"quantity_big_unit"`
	AmountNet                   float64          `json:"amount_net"`
	Amount                      float64          `json:"amount"`
	BeforeDiscountAmount        float64          `json:"before_discount_amount"`
	AfterDiscountAmount         float64          `json:"after_discount_amount"`
	Meta                        *commons.JSONB   `json:"meta,omitempty" gorm:"type:jsonb"`
	PartyId                     uint64           `json:"party_id,omitempty"`
	Party                       *InventoryRecord `json:"party,omitempty" gorm:"foreignKey:PartyId"`
	BookId                      uint64           `json:"book_id"`
	Book                        *Book            `json:"book" gorm:"foreignKey:BookId"`
	CostPrice                   float64          `json:"cost_price"`
	Inventory                   float64          `json:"inventory"`
	// LandedCostShare is this line's share of the purchase invoice extra costs (freight, customs, ...)
	LandedCostShare float64 `json:"landed_cost_share"`
}

type InvoiceType int

const (
	InvoiceTypeSale           InvoiceType = 1
	InvoiceTypePerSale        InvoiceType = 2
	InvoiceTypeReturnSale     InvoiceType = 3
	InvoiceTypePurchase       InvoiceType = 4
	InvoiceTypeReturnPurchase InvoiceType = 5
)

func (invoice *Invoice) CalculateAmounts(db *gorm.DB) ([]uint64, error) {
	return invoice.CalculateAmountsWithRounding(db, DecimalRoundNone)
}

func (invoice *Invoice) CalculateAmountsWithRounding(db *gorm.DB, mode DecimalRoundType) ([]uint64, error) {
	var ids []uint64
	invoice.TaxAmount = 0
	invoice.DiscountAmount = 0
	invoice.Amount = 0
	invoice.RoundAmount = 0
	invoice.TotalServiceAmount = 0
	invoice.TotalGoodsAmount = 0
	invoice.AfterDiscountAmount = 0
	invoice.BeforeDiscountAmount = 0
	invoice.PayedAmount = 0
	for _, line := range invoice.Lines {
		err := line.CalculateInvoiceLineWithRounding(db, mode)
		if err != nil {
			return ids, err
		}
		invoice.TaxAmount += line.TaxAmount
		invoice.DiscountAmount += line.DiscountAmount
		invoice.Amount += line.Amount
		invoice.BeforeDiscountAmount += line.BeforeDiscountAmount
		invoice.AfterDiscountAmount += line.AfterDiscountAmount
		if line.Product.IsService == true {
			invoice.TotalServiceAmount += line.AmountNet
		} else {
			invoice.TotalGoodsAmount += line.AmountNet
		}

		line.BookId = invoice.BookId
		line.InvoiceId = invoice.ID
		ids = append(ids, line.ProductId)
	}

	return ids, nil
}

func (line *InvoiceLine) CalculateInvoiceLine(db *gorm.DB) error {
	return line.CalculateInvoiceLineWithRounding(db, DecimalRoundNone)
}

func (line *InvoiceLine) CalculateInvoiceLineWithRounding(db *gorm.DB, mode DecimalRoundType) error {
	roundAmount := math.Round
	if mode == DecimalRoundTruncate {
		roundAmount = math.Trunc
	}
	if line.DiscountAmount <= 0 {
		line.DiscountAmount = 0.00
	}
	var product Product

	err := db.Model(&Product{}).Preload("Taxes").Preload("ExtraAccount").Find(&product, line.ProductId).Error
	if err != nil {
		return err
	}
	if product.ID == 0 {

		if line.UnitId <= 0 {
			var unit ProductUnit
			line.ProductExternalUnitTitle = strings.Trim(line.ProductExternalUnitTitle, " ")
			if line.ProductExternalUnitTitle != "" {
				err = db.Model(&ProductUnit{}).First(&unit, "name=?", line.ProductExternalUnitTitle).Error
				if err != nil {
					return err
				}
				if unit.ID <= 0 {
					unitModel := &ProductUnit{Name: line.ProductExternalUnitTitle}
					err = db.Model(&ProductUnit{}).Create(unitModel).Error
					if err != nil {
						return err
					}
					unit = *unitModel
				}
			} else {
				err = db.Model(&ProductUnit{}).First(&unit, "is_default=true").Error
				if err != nil {
					return err
				}
			}

			if unit.ID <= 0 {
				return errors.New(error_messages.ProductUnitIsEmpty)
			} else {
				line.UnitId = unit.ID
			}
		}

		if line.BigUnitId <= 0 {
			var bigUnit ProductUnit
			line.ProductExternalBigUnitTitle = strings.Trim(line.ProductExternalBigUnitTitle, " ")
			if line.ProductExternalBigUnitTitle != "" {
				err = db.Model(&ProductUnit{}).First(&bigUnit, "name=?", line.ProductExternalBigUnitTitle).Error
				if err != nil {
					return err
				}
				if bigUnit.ID <= 0 {
					bigUnitModel := &ProductUnit{Name: line.ProductExternalBigUnitTitle}
					err = db.Model(&ProductUnit{}).Create(bigUnitModel).Error
					if err != nil {
						return err
					}
					bigUnit = *bigUnitModel
				}
			}

			if bigUnit.ID > 0 {
				line.BigUnitId = bigUnit.ID
			}

		}

		line.ProductExternalCode = strings.Trim(line.ProductExternalCode, " ")
		line.ProductExternalTitle = strings.Trim(line.ProductExternalTitle, " ")
		if line.ProductExternalCode != "" && line.ProductExternalTitle != "" {

			savedProduct, err := createProductByExternalCode(
				line.ProductExternalCode,
				line.ProductExternalTitle,
				line.ProductExternalIsService,
				line.UnitId,
				line.ProductExternalIgnoreTax,
				line.Meta,
				db)

			if err != nil {
				return err
			} else if savedProduct == nil {
				return errors.New(error_messages.ProductNotfound)
			} else {
				product = *savedProduct
				line.Meta = &commons.JSONB{"taxes": product.Taxes}
			}

		} else {
			return errors.New(error_messages.ProductNotfound)
		}
	}
	line.TaxAmount = 0

	if line.UnitRatio <= 0 {
		line.UnitRatio = product.UnitRatio
	}

	if line.UnitPrice <= 0 {
		if line.BigUnitPrice > 0 && line.UnitRatio > 0 {
			line.UnitPrice = roundAmount(line.BigUnitPrice / line.UnitRatio)
		}
		//}else {
		//line.UnitPrice = product.UnitPrice
		//}
	}

	if line.UnitId <= 0 {

		line.UnitId = product.UnitId

	}

	if line.BigUnitPrice <= 0 {

		line.BigUnitPrice = line.UnitPrice * line.QuantityUnit

	}

	if line.BigUnitId <= 0 {
		line.BigUnitId = product.BigUnitId
	}

	line.Quantity = line.QuantityUnit + (line.QuantityBigUnit * line.UnitRatio)
	if line.Quantity <= 0 {
		err = errors.New(error_messages.InvoiceLineZeroQuantity)
		return err
	}

	line.AmountNet = roundAmount((line.UnitPrice * line.QuantityUnit) + (line.BigUnitPrice * line.QuantityBigUnit))
	if line.AmountNet <= 0 {
		err = errors.New(error_messages.InvoiceLineZeroNetAmount)
		return err
	}
	line.BeforeDiscountAmount = line.AmountNet
	line.DiscountAmount = roundAmount(line.DiscountAmount)
	line.AfterDiscountAmount = line.BeforeDiscountAmount - line.DiscountAmount

	line.TaxAmount = 0
	if line.Meta != nil {
		taxes, err := castTaxes(*line.Meta)
		if err != nil {
			return err
		}
		if taxes != nil && len(taxes) > 0 {
			for _, tax := range taxes {
				line.TaxAmount += roundAmount((line.AmountNet - line.DiscountAmount) * float64(tax.Percent) / 100.00)
			}

		} else {
			line.TaxAmount = 0
		}
	} else {
		line.TaxAmount = 0
	}

	line.Amount = line.AfterDiscountAmount + line.TaxAmount

	line.Product = &product

	return nil
}

func castTaxes(meta commons.JSONB) ([]Tax, error) {
	var taxes []Tax
	taxesMeta, ok := meta["taxes"]
	if ok == true && taxesMeta != nil {
		// convert map to json
		jsonString, err := json.Marshal(taxesMeta)
		if err != nil {
			return nil, err
		}

		// convert json to struct
		err = json.Unmarshal(jsonString, &taxes)
		if err != nil {
			return nil, err
		}
		return taxes, nil
	}
	return nil, nil
}

func createProductByExternalCode(externalCode string, title string, isService bool, unitId uint64, ignoreTax bool, meta *commons.JSONB, tx *gorm.DB) (*Product, error) {

	var product Product
	exists := false
	err := tx.Model(&Product{}).Where("code =?", externalCode).Preload("Taxes").Scan(&product).Error
	if err != nil {
		return nil, err
	}

	if product.ID <= 0 {

		//TODO: SET NEXT CODE
		product = Product{
			Title:        title,
			IsService:    isService,
			Availability: ProductInStock,
			Code:         externalCode, //TODO: change to generated internal code
			UnitId:       unitId,
			ExternalCode: externalCode,
		}
		err = tx.Model(&Product{}).Create(&product).Error
		if err != nil {

			return nil, err
		}

	} else {
		exists = true
	}

	if ignoreTax != true {
		var taxes []*Tax
		if meta != nil {
			metaTaxes, err := castTaxes(*meta)
			if err != nil {
				return nil, err
			}
			if metaTaxes != nil && len(metaTaxes) > 0 {
				for _, tax := range metaTaxes {
					count := int64(0)
					err = tx.Model(&Tax{}).Where("name = ? and percent = ?", tax.Name, tax.Percent).Count(&count).Error
					if err != nil {
						return nil, err
					}

					if count <= 0 {
						err = tx.Model(&Tax{}).Create(&Tax{Name: tax.Name, Percent: tax.Percent, Description: tax.Description}).Error
						if err != nil {
							return nil, err
						}
					}
					taxes = append(taxes, &tax)
				}
			}
		} else if exists == false {
			var defaultTaxes []Tax

			err = tx.Model(&Tax{}).Where("is_default = true").Scan(&defaultTaxes).Error
			if err != nil {
				return nil, err
			}
			if defaultTaxes != nil {

				for _, tax := range defaultTaxes {
					taxes = append(taxes, &tax)
				}

			}
		}

		product.Taxes = nil
		if taxes != nil && len(taxes) > 0 {
			err = tx.Model(&product).Association("Taxes").Append(taxes)
			if err != nil {
				return nil, err
			}
		}
		product.Taxes = taxes
	}
	return &product, err
}
