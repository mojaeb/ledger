package services

import (
	"errors"
	"strings"

	"goledger/goledger-core/models"
	"goledger/goledger-core/schemaHelper"
	"gorm.io/gorm"
)

var ErrInvalidPriceLevel = errors.New("price level requires a name and at least one purpose")
var ErrInvalidProductPrice = errors.New("invalid product price or price range")
var ErrTooManyPriceLevels = errors.New("a maximum of ten sale or purchase price levels is supported")
var ErrInvoicePriceOutsideLevelRange = errors.New("invoice line price is outside the configured price-level range")

type PriceLevelService struct {
	DB *gorm.DB
}

func NewPriceLevelService(db *gorm.DB) *PriceLevelService {
	return &PriceLevelService{DB: db}
}

func (s *PriceLevelService) List(tenantID int64) ([]models.PriceLevel, error) {
	tx := schemaHelper.Start(s.DB, tenantID)
	var levels []models.PriceLevel
	err := tx.Order("id").Find(&levels).Error
	if err != nil {
		schemaHelper.Rollback(tx)
		return nil, err
	}
	schemaHelper.Commit(tx)
	return levels, nil
}

func (s *PriceLevelService) Save(tenantID int64, level *models.PriceLevel) error {
	if err := normalizePriceLevel(level); err != nil {
		return err
	}
	tx := schemaHelper.Start(s.DB, tenantID)
	for _, purpose := range []struct {
		enabled bool
		isSale  bool
	}{{level.IsSale, true}, {level.IsPurchase, false}} {
		if purpose.enabled {
			column := "is_purchase"
			if purpose.isSale {
				column = "is_sale"
			}
			var count int64
			if err := tx.Model(&models.PriceLevel{}).Where(column+" = ? AND id <> ?", true, level.ID).Count(&count).Error; err != nil {
				schemaHelper.Rollback(tx)
				return err
			}
			if count >= 10 {
				schemaHelper.Rollback(tx)
				return ErrTooManyPriceLevels
			}
		}
		isDefault := level.IsDefault || (purpose.isSale && level.IsDefaultSale) || (!purpose.isSale && level.IsDefaultPurchase)
		if purpose.enabled && isDefault {
			defaultColumn := "is_default_purchase"
			purposeColumn := "is_purchase"
			if purpose.isSale {
				defaultColumn = "is_default_sale"
				purposeColumn = "is_sale"
			}
			if err := tx.Model(&models.PriceLevel{}).Where("id <> ? AND "+purposeColumn+" = ?", level.ID, true).Update(defaultColumn, false).Error; err != nil {
				schemaHelper.Rollback(tx)
				return err
			}
		}
	}
	if err := tx.Save(level).Error; err != nil {
		schemaHelper.Rollback(tx)
		return err
	}
	schemaHelper.Commit(tx)
	return nil
}

func (s *PriceLevelService) Delete(tenantID int64, id uint64) error {
	tx := schemaHelper.Start(s.DB, tenantID)
	var assigned int64
	if err := tx.Model(&models.ProductPrice{}).Where("price_level_id = ?", id).Count(&assigned).Error; err != nil {
		schemaHelper.Rollback(tx)
		return err
	}
	if assigned > 0 {
		schemaHelper.Rollback(tx)
		return errors.New("price level is assigned to products")
	}
	var people int64
	if err := tx.Model(&models.ExtraAccount{}).Where("default_sale_price_level_id = ? OR default_buy_price_level_id = ?", id, id).Count(&people).Error; err != nil {
		schemaHelper.Rollback(tx)
		return err
	}
	if people > 0 {
		schemaHelper.Rollback(tx)
		return errors.New("price level is assigned to people")
	}
	if err := tx.Delete(&models.PriceLevel{}, id).Error; err != nil {
		schemaHelper.Rollback(tx)
		return err
	}
	schemaHelper.Commit(tx)
	return nil
}

func (s *PriceLevelService) SetProductPrices(tenantID int64, productID uint64, prices []models.ProductPrice) error {
	tx := schemaHelper.Start(s.DB, tenantID)
	var product models.Product
	if err := tx.First(&product, productID).Error; err != nil {
		schemaHelper.Rollback(tx)
		return err
	}
	if err := tx.Unscoped().Where("product_id = ?", productID).Delete(&models.ProductPrice{}).Error; err != nil {
		schemaHelper.Rollback(tx)
		return err
	}
	seenLevels := make(map[uint64]bool, len(prices))
	for i := range prices {
		price := &prices[i]
		if err := validateProductPrice(price, seenLevels); err != nil {
			schemaHelper.Rollback(tx)
			return err
		}
		seenLevels[price.PriceLevelID] = true
		var level models.PriceLevel
		if err := tx.First(&level, price.PriceLevelID).Error; err != nil {
			schemaHelper.Rollback(tx)
			return err
		}
		if !level.IsSale {
			schemaHelper.Rollback(tx)
			return ErrInvalidProductPrice
		}
		price.ProductID = productID
		price.ID = 0
		if err := tx.Create(price).Error; err != nil {
			schemaHelper.Rollback(tx)
			return err
		}
	}
	schemaHelper.Commit(tx)
	return nil
}

func (s *PriceLevelService) ProductPrices(tenantID int64, productID uint64) ([]models.ProductPrice, error) {
	tx := schemaHelper.Start(s.DB, tenantID)
	var prices []models.ProductPrice
	err := tx.Where("product_id = ?", productID).Order("price_level_id").Find(&prices).Error
	if err != nil {
		schemaHelper.Rollback(tx)
		return nil, err
	}
	schemaHelper.Commit(tx)
	return prices, nil
}

func validateInvoicePriceLevelRange(tx *gorm.DB, invoice *models.Invoice) error {
	if invoice == nil || invoice.PriceLevelId == 0 ||
		(invoice.InvoiceType != models.InvoiceTypeSale && invoice.InvoiceType != models.InvoiceTypePerSale) {
		return nil
	}
	var level models.PriceLevel
	if err := tx.Where("id = ? AND is_sale = ?", invoice.PriceLevelId, true).First(&level).Error; err != nil {
		return ErrInvalidPriceLevel
	}
	for _, line := range invoice.Lines {
		if line == nil || line.ProductId == 0 || line.Quantity <= 0 {
			continue
		}
		var price models.ProductPrice
		err := tx.Where("product_id = ? AND price_level_id = ?", line.ProductId, invoice.PriceLevelId).First(&price).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			continue
		}
		if err != nil {
			return err
		}
		effectiveUnitPrice := line.AfterDiscountAmount / line.Quantity
		if (price.MinPrice > 0 && effectiveUnitPrice < price.MinPrice) ||
			(price.MaxPrice > 0 && effectiveUnitPrice > price.MaxPrice) {
			return ErrInvoicePriceOutsideLevelRange
		}
	}
	return nil
}

// normalizePriceLevel trims the name, validates the purposes and resolves the default flags.
// A level that is marked as default without saying for which purpose becomes the default
// for every purpose it serves. A level can only be the default of a purpose it serves.
func normalizePriceLevel(level *models.PriceLevel) error {
	level.Name = strings.TrimSpace(level.Name)
	if level.Name == "" || (!level.IsSale && !level.IsPurchase) {
		return ErrInvalidPriceLevel
	}
	if level.IsDefault && !level.IsDefaultSale && !level.IsDefaultPurchase {
		level.IsDefaultSale = level.IsSale
		level.IsDefaultPurchase = level.IsPurchase
	}
	if (level.IsDefaultSale && !level.IsSale) || (level.IsDefaultPurchase && !level.IsPurchase) {
		return ErrInvalidPriceLevel
	}
	level.IsDefault = level.IsDefaultSale || level.IsDefaultPurchase
	return nil
}

// validateProductPrice checks one price row: a level is required and may appear only once per
// product, no amount may be negative, and when a maximum is given the minimum cannot exceed it.
func validateProductPrice(price *models.ProductPrice, seenLevels map[uint64]bool) error {
	if price.PriceLevelID == 0 || seenLevels[price.PriceLevelID] ||
		price.Price < 0 || price.BigUnitPrice < 0 || price.MinPrice < 0 || price.MaxPrice < 0 ||
		(price.MaxPrice > 0 && price.MinPrice > price.MaxPrice) {
		return ErrInvalidProductPrice
	}
	return nil
}
