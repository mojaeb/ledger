package models

import (
	"errors"
	"github.com/lib/pq"
	"goledger/goledger-core/error_messages"
	"strings"
	"time"
)

type Product struct {
	Model
	Title                 string                 `json:"title" gorm:"type:varchar(255)"`
	Description           string                 `json:"description"`
	Code                  string                 `json:"code" gorm:"type:varchar(255);uniqueIndex"`
	ExternalCode          string                 `json:"external_code" gorm:"type:varchar(255)"`
	Barcodes              *pq.StringArray        `json:"barcodes,omitempty" gorm:"type:text[]"`
	CategoryId            uint64                 `json:"category_id"`
	Category              *ProductCategory       `json:"category,omitempty" gorm:"foreignKey:CategoryId"`
	IsService             bool                   `json:"is_service"`
	ThumbnailId           uint64                 `json:"thumbnail_id"`
	Thumbnail             *ProductImage          `json:"thumbnail,omitempty" gorm:"foreignKey:ThumbnailId"`
	Gallery               []*ProductImage        `json:"gallery,omitempty" gorm:"foreignKey:ProductId"`
	Taxes                 []*Tax                 `json:"taxes,omitempty" gorm:"many2many:product_taxes;"`
	UnitId                uint64                 `json:"unit_id"`
	Unit                  *ProductUnit           `json:"unit" gorm:"foreignKey:UnitId"`
	BigUnitId             uint64                 `json:"big_unit_id,omitempty"`
	BigUnit               *ProductUnit           `json:"big_unit,omitempty" gorm:"foreignKey:BigUnitId"`
	UnitPrice             float64                `json:"unit_price"`
	BigUnitPrice          float64                `json:"big_unit_price,omitempty"`
	UnitRatio             float64                `json:"unit_ratio,omitempty"`
	Availability          ProductAvailability    `json:"availability" gorm:"default:1"`
	AvailabilityDate      *time.Time             `json:"availability_date,omitempty"`
	ExpirationDate        *time.Time             `json:"expiration_date,omitempty"`
	LoyaltyPoints         int                    `json:"loyalty_points,omitempty"`
	Brand                 string                 `json:"brand,omitempty" gorm:"type:varchar(255)"`
	GTIN                  string                 `json:"gtin,omitempty" gorm:"type:varchar(50)"`
	MPN                   string                 `json:"mpn,omitempty" gorm:"type:varchar(100)"`
	SaleUnitPrice         float64                `json:"sale_unit_price,omitempty"`
	SaleBigUnitPrice      float64                `json:"sale_big_unit_price,omitempty"`
	Prices                []ProductPrice         `json:"prices,omitempty" gorm:"foreignKey:ProductID"`
	SaleEffectiveDate     *time.Time             `json:"sale_effective_date,omitempty"`
	Adult                 bool                   `json:"adult,omitempty" gorm:"default:false"`
	Condition             *ProductCondition      `json:"condition,omitempty" gorm:"default:new;type:varchar(10)"`
	EnergyEfficiencyClass *EnergyEfficiencyClass `json:"energy_efficiency_class,omitempty" gorm:"type:varchar(10)"`
	AgeGroup              *ProductAgeGroup       `json:"age_group,omitempty" gorm:"type:varchar(10)"`
	Color                 string                 `json:"color,omitempty" gorm:"type:varchar(100)"`
	Gender                *ProductGender         `json:"gender,omitempty" gorm:"type:varchar(10)"`
	Material              string                 `json:"material,omitempty" gorm:"type:varchar(100)"`
	Size                  string                 `json:"size,omitempty" gorm:"type:varchar(100)"`
	SizeType              *ProductSizeType       `json:"size_type,omitempty" gorm:"type:varchar(20)"`
	SizeSystem            *ProductSizeSystem     `json:"size_system,omitempty" gorm:"type:varchar(5)"`
	ItemGroupId           string                 `json:"item_group_id,omitempty" gorm:"type:varchar(5)"`
	Inventory             float64                `json:"inventory"`
	MinimumInventory      float64                `json:"minimum_inventory"`
	CostMeanAmount        float64                `json:"cost_mean_amount"`
	CostLifoAmount        float64                `json:"cost_lifo_amount"`
	ExtraAccount          *ExtraAccount          `json:"extra_account" gorm:"foreignKey:ExtraAccountID"`
	ExtraAccountID        uint64                 `json:"extra_account_id" gorm:"index"`
	LastCostCalculation   *time.Time             `json:"last_cost_calculation,omitempty"`
}

type ProductAvailability int

const (
	ProductInStock    ProductAvailability = 1
	ProductOutOfStock ProductAvailability = 2
	ProductPreOrder   ProductAvailability = 3
)

type ProductAgeGroup string

const (
	ProductAgeNewborn ProductAgeGroup = "newborn" // up to 3 months old
	ProductAgeInfant  ProductAgeGroup = "infant"  // 3-12 months old
	ProductAgeToddler ProductAgeGroup = "toddler" // 1-5 years old
	ProductAgeKids    ProductAgeGroup = "kids"    // 5-13 years old
	ProductAgeAdult   ProductAgeGroup = "adult"   // adults

)

type ProductCondition string

const (
	ProductConditionNew  ProductCondition = "new"
	ProductConditionUsed ProductCondition = "used"
)

type EnergyEfficiencyClass string

const (
	ProductEnergyEfficiencyATriplePlus EnergyEfficiencyClass = "A+++"
	ProductEnergyEfficiencyADoublePlus EnergyEfficiencyClass = "A++"
	ProductEnergyEfficiencyAPlus       EnergyEfficiencyClass = "A+"
	ProductEnergyEfficiencyA           EnergyEfficiencyClass = "A"
	ProductEnergyEfficiencyB           EnergyEfficiencyClass = "B"
	ProductEnergyEfficiencyC           EnergyEfficiencyClass = "C"
	ProductEnergyEfficiencyD           EnergyEfficiencyClass = "D"
	ProductEnergyEfficiencyE           EnergyEfficiencyClass = "E"
	ProductEnergyEfficiencyF           EnergyEfficiencyClass = "F"
	ProductEnergyEfficiencyG           EnergyEfficiencyClass = "G"
)

type ProductGender string

const (
	ProductGenderMale    ProductGender = "male"
	ProductGenderFemale  ProductGender = "female"
	ProductGendgerUniSex ProductGender = "unisex"
)

type ProductSizeType string

const (
	ProductSizeTypeRegular   ProductSizeType = "regular"
	ProductSizeTypePetite    ProductSizeType = "petite"
	ProductSizeTypeOversize  ProductSizeType = "oversize"
	ProductSizeTypeMaternity ProductSizeType = "maternity"
)

type ProductSizeSystem string

const (
	ProductSizeSystemIR  ProductSizeSystem = "IR"
	ProductSizeSystemUS  ProductSizeSystem = "US"
	ProductSizeSystemAU  ProductSizeSystem = "AU"
	ProductSizeSystemBR  ProductSizeSystem = "BR"
	ProductSizeSystemCN  ProductSizeSystem = "CN"
	ProductSizeSystemDE  ProductSizeSystem = "DE"
	ProductSizeSystemEU  ProductSizeSystem = "EU"
	ProductSizeSystemFR  ProductSizeSystem = "FR"
	ProductSizeSystemJP  ProductSizeSystem = "JP"
	ProductSizeSystemMEX ProductSizeSystem = "MEX"
	ProductSizeSystemUK  ProductSizeSystem = "UK"
)

func (product *Product) Validate() error {

	if product == nil {
		return errors.New(error_messages.ProductIsEmpty)
	}

	if strings.Trim(product.Title, " ") == "" {
		return errors.New(error_messages.ProductNameIsEmpty)
	}

	if product.UnitId <= 0 {
		return errors.New(error_messages.ProductUnitIsEmpty)
	}

	if product.UnitId == product.BigUnitId {
		return errors.New(error_messages.ProductSameUnitsNotAllowed)
	}
	/*	if strings.Trim(product.Code, " ") == "" {
		return errors.New(error_messages.ProductCodeIsEmpty)
	}*/

	return nil
}
