package services

import (
	"goledger/commons"
	"goledger/goledger-core/models"
	"goledger/goledger-core/schemaHelper"
	"goledger/helpers"
	"goledger/utils"
	"gorm.io/gorm"
)

type InvoiceConfigService struct {
	DB *gorm.DB
}

func NewInvoiceConfigService(db *gorm.DB) *InvoiceConfigService {

	return &InvoiceConfigService{DB: db}
}

// save given product into database .
func (s *InvoiceConfigService) Create(config *models.InvoiceConfig, tenantId int64) (*models.InvoiceConfig, error) {

	tx := schemaHelper.Start(s.DB, tenantId)
	err := tx.Model(&models.InvoiceConfig{}).Create(&config).Error
	// check response .
	if err != nil {
		utils.Log("error", err.Error())
		schemaHelper.Rollback(tx)
		return nil, err
	}
	schemaHelper.Commit(tx)
	return config, err
}

// This function finds Transactions by given id and returns funded Transaction
func (s *InvoiceConfigService) FindById(id uint64, tenantId int) (*models.InvoiceConfig, error) {
	tx := schemaHelper.Start(s.DB, int64(tenantId))
	config := models.InvoiceConfig{}
	err := tx.Where("id=?", id).Preload("InventorySheetType").Find(&config).Error
	if err != nil {
		utils.Log("error", err.Error())
		schemaHelper.Rollback(tx)
		return nil, err
	}
	schemaHelper.Commit(tx)
	return &config, nil
}

func (s *InvoiceConfigService) FirstByInvoiceType(invoiceType models.InvoiceType, tenantId int) (*models.InvoiceConfig, error) {
	tx := schemaHelper.Start(s.DB, int64(tenantId))
	config := models.InvoiceConfig{}
	err := tx.Where("invoice_type=?", invoiceType).Preload("InventorySheetType").First(&config).Error
	if err != nil {
		utils.Log("error", err.Error())
		schemaHelper.Rollback(tx)
		return nil, err
	}
	schemaHelper.Commit(tx)
	return &config, nil
}

// remove Transaction from database by given Transaction id
func (s *InvoiceConfigService) DeleteById(id uint, tenantId int) error {
	tx := schemaHelper.Start(s.DB, int64(tenantId))
	err := tx.Where("id=?", id).Delete(models.InvoiceConfig{}).Error
	if err != nil {
		utils.Log("error", err.Error())
		schemaHelper.Rollback(tx)
		return err
	}
	schemaHelper.Commit(tx)
	return nil
}

// This function returns array of Transactions
func (s *InvoiceConfigService) FindAll(tenantId int, page uint, perPage uint, orderBy *commons.Ordering, filters *[]commons.Filtering) commons.ResultSet {
	params := &helpers.FindAllParams{
		Db:       s.DB,
		TenantId: tenantId,
		Model:    models.InvoiceConfig{},
		OrderBy:  orderBy,
		Filters:  filters,
		Page:     page,
		PerPage:  perPage,
		//	PreLoads: &[]string{"ProductCategory", "ProductImage"},
	}
	resultSet := helpers.FindAllGeneric(params)
	return resultSet
}

// update the given Transaction
func (s *InvoiceConfigService) Update(model *models.InvoiceConfig, tenantId int64) (*models.InvoiceConfig, error) {
	tx := schemaHelper.Start(s.DB, tenantId)
	var config models.InvoiceConfig
	err := tx.Model(&models.InvoiceConfig{}).Where("id=?", model.ID).Find(&config).Error
	if err != nil {
		utils.Log("error", err.Error())
		schemaHelper.Rollback(tx)
		return nil, err
	}
	err = tx.Model(&config).Select("*").Updates(&model).Error
	if err != nil {
		utils.Log("error", err.Error())
		schemaHelper.Rollback(tx)
		return nil, err
	}
	schemaHelper.Commit(tx)
	return &config, nil
}
