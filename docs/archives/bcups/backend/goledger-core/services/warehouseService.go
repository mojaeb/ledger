package services

import (
	"errors"
	"goledger/commons"
	"goledger/goledger-core/database"
	"goledger/goledger-core/error_messages"
	"goledger/goledger-core/models"
	"goledger/goledger-core/schemaHelper"
	"goledger/helpers"
	"goledger/utils"
	"gorm.io/gorm"
)

type WarehouseService struct {
	DB *gorm.DB
}

func NewWarehouseService(db *gorm.DB) *WarehouseService {
	if db == nil {
		dbTmp, err := database.GetConnection()
		if err != nil {
			utils.Log("error", err.Error())
		} else {
			db = dbTmp

		}
	}
	return &WarehouseService{DB: db}
}

// save given product into database .
func (s *WarehouseService) Create(warehouse *models.Warehouse, tenantId int64) (*models.Warehouse, error) {
	err := warehouse.Validate()
	if err != nil {
		utils.Log("error", err.Error())
		return nil, err
	}
	tx := schemaHelper.Start(s.DB, tenantId)
	err = tx.Model(&models.Warehouse{}).Create(&warehouse).Error
	// check response .
	if err != nil {
		utils.Log("error", err.Error())
		schemaHelper.Rollback(tx)
		return nil, err
	}
	schemaHelper.Commit(tx)
	return warehouse, err
}

// This function finds Transactions by given id and returns funded Transaction
func (s *WarehouseService) FindById(id uint, tenantId int) (*models.Warehouse, error) {
	tx := schemaHelper.Start(s.DB, int64(tenantId))
	warehouse := models.Warehouse{}
	err := tx.Where("id=?", id).Find(&warehouse).Error
	if err != nil {
		utils.Log("error", err.Error())
		schemaHelper.Rollback(tx)
		return nil, err
	}
	schemaHelper.Commit(tx)
	return &warehouse, nil
}

// remove Transaction from database by given Transaction id
func (s *WarehouseService) DeleteById(id uint, tenantId int) error {
	tx := schemaHelper.Start(s.DB, int64(tenantId))

	var count int64
	err := tx.Model(models.InventorySheet{}).Where("warehouse_id= ?", id).Count(&count).Error
	if err != nil {
		utils.Log("error", err.Error())
		schemaHelper.Rollback(tx)
		return err
	}

	if count > 0 {
		err = errors.New(error_messages.WarehouseHasSheetDeleteNotAllowed)
		utils.Log("error", err.Error())
		schemaHelper.Rollback(tx)
		return err
	}

	err = tx.Where("id=?", id).Delete(models.Warehouse{}).Error
	if err != nil {
		utils.Log("error", err.Error())
		schemaHelper.Rollback(tx)
		return err
	}
	schemaHelper.Commit(tx)
	return nil
}

// This function returns array of Transactions
func (s *WarehouseService) FindAll(tenantId int, page uint, perPage uint, orderBy *commons.Ordering, filters *[]commons.Filtering) commons.ResultSet {
	params := &helpers.FindAllParams{
		Db:       s.DB,
		TenantId: tenantId,
		Model:    models.Warehouse{},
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
func (s *WarehouseService) Update(model *models.Warehouse, tenantId int64) (*models.Warehouse, error) {
	err := model.Validate()
	if err != nil {
		utils.Log("error", err.Error())
		return nil, err
	}
	tx := schemaHelper.Start(s.DB, tenantId)
	var warehouse models.Warehouse
	err = tx.Model(&models.Warehouse{}).Where("id=?", model.ID).Find(&warehouse).Error
	if err != nil {
		utils.Log("error", err.Error())
		schemaHelper.Rollback(tx)
		return nil, err
	}
	err = tx.Model(&models.Warehouse{}).Where("id= ?", warehouse.ID).Select("*").Updates(&model).Error
	if err != nil {
		utils.Log("error", err.Error())
		schemaHelper.Rollback(tx)
		return nil, err
	}
	schemaHelper.Commit(tx)
	return &warehouse, nil
}
