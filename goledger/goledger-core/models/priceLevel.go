package models

type PriceLevel struct {
	Model
	Name              string `json:"name" gorm:"type:varchar(100);not null"`
	IsSale            bool   `json:"is_sale" gorm:"default:false"`
	IsPurchase        bool   `json:"is_purchase" gorm:"default:false"`
	IsDefault         bool   `json:"is_default" gorm:"default:false"`
	IsDefaultSale     bool   `json:"is_default_sale" gorm:"default:false"`
	IsDefaultPurchase bool   `json:"is_default_purchase" gorm:"default:false"`
	Rounding          int    `json:"rounding" gorm:"default:0"`
}

type ProductPrice struct {
	Model
	ProductID    uint64  `json:"product_id" gorm:"not null;uniqueIndex:ux_product_price_level"`
	PriceLevelID uint64  `json:"price_level_id" gorm:"not null;uniqueIndex:ux_product_price_level"`
	Price        float64 `json:"price" gorm:"not null"`
	BigUnitPrice float64 `json:"big_unit_price"`
	MinPrice     float64 `json:"min_price"`
	MaxPrice     float64 `json:"max_price"`
}
