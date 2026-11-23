package services

import (
	"errors"
	"goledger/commons"
	"goledger/goledger-core/error_messages"
	"goledger/goledger-core/models"
	"goledger/goledger-core/schemaHelper"
	"goledger/helpers"
	"goledger/utils"
	"gorm.io/gorm"
)

type InventorySheetTypeService struct {
	DB *gorm.DB
}

func NewInventorySheetTypeService(db *gorm.DB) *InventorySheetTypeService {

	return &InventorySheetTypeService{DB: db}
}

// save given product into database .
func (s *InventorySheetTypeService) Create(sheetType *models.InventorySheetType, tenantId int64, db *gorm.DB) (*models.InventorySheetType, error) {

	var tx *gorm.DB
	if db == nil {
		tx = schemaHelper.Start(s.DB, tenantId)
	} else {
		tx = db
	}
	sheetType.TenantId = tenantId
	err := tx.Model(&models.InventorySheetType{}).Create(&sheetType).Error
	// check response .
	if err != nil {
		utils.Log("error", err.Error())
		if db == nil {
			schemaHelper.Rollback(tx)
		}
		return nil, err
	}
	if db == nil {
		schemaHelper.Commit(tx)
	}

	return sheetType, err
}

// This function finds Transactions by given id and returns funded Transaction
func (s *InventorySheetTypeService) FindById(id uint, tenantId int) (*models.InventorySheetType, error) {
	tx := schemaHelper.Start(s.DB, int64(tenantId))
	sheetType := models.InventorySheetType{}
	err := tx.Model(&models.InventorySheetType{}).Where("id=?", id).Find(&sheetType).Error
	if err != nil {
		utils.Log("error", err.Error())
		schemaHelper.Rollback(tx)
		return nil, err
	}
	schemaHelper.Commit(tx)
	return &sheetType, nil
}

// remove Transaction from database by given Transaction id
func (s *InventorySheetTypeService) DeleteById(id uint64, tenantId int64, db *gorm.DB) error {

	var tx *gorm.DB
	if db == nil {
		tx = schemaHelper.Start(s.DB, tenantId)
	} else {
		tx = db
	}
	var sheetType models.InventorySheetType
	err := tx.Model(&models.InventorySheetType{}).Where("id=?", id).Find(&sheetType).Error
	if err != nil {
		utils.Log("error", err.Error())
		if db == nil {
			schemaHelper.Rollback(tx)
		}
		return err
	}
	if sheetType.ID <= 0 {
		err = errors.New(error_messages.InventorySheetTypeNotfound)
		utils.Log("error", err.Error())
		if db == nil {
			schemaHelper.Rollback(tx)
		}
		return err
	}

	if sheetType.IsDefault == true {
		err = errors.New(error_messages.AutomaticInventorySheetTypeDeleteNotAllowed)
		utils.Log("error", err.Error())
		schemaHelper.Rollback(tx)
		return err
	}

	var sheetCount int64
	err = tx.Model(&models.InventorySheet{}).Where("sheet_type_id=?", id).Count(&sheetCount).Error
	if err != nil {
		utils.Log("error", err.Error())
		if db == nil {
			schemaHelper.Rollback(tx)
		}
		return err
	}

	if sheetCount > 0 {
		err = errors.New(error_messages.AutomaticInventorySheetTypeDeleteNotAllowed)
		utils.Log("error", err.Error())
		if db == nil {
			schemaHelper.Rollback(tx)
		}
		return err
	}

	err = tx.Where("id=?", id).Delete(models.InventorySheetType{}).Error
	if err != nil {
		utils.Log("error", err.Error())
		if db == nil {
			schemaHelper.Rollback(tx)
		}
		return err
	}
	if db == nil {
		schemaHelper.Commit(tx)
	}

	return nil
}

// This function returns array of Transactions
func (s *InventorySheetTypeService) FindAll(tenantId int, page uint, perPage uint, orderBy *commons.Ordering, filters *[]commons.Filtering) commons.ResultSet {
	params := &helpers.FindAllParams{
		Db:       s.DB,
		TenantId: tenantId,
		Model:    models.InventorySheetType{},
		OrderBy:  orderBy,
		Filters:  filters,
		Page:     page,
		PerPage:  perPage,
		//PreLoads: &[]string{"Person", "Warehouse", "InventorySheetType"},
	}
	resultSet := helpers.FindAllGeneric(params)
	return resultSet
}

// update the given Transaction
func (s *InventorySheetTypeService) Update(model *models.InventorySheetType, tenantId int64, db *gorm.DB) (*models.InventorySheetType, error) {
	var tx *gorm.DB
	if db == nil {
		tx = schemaHelper.Start(s.DB, tenantId)
	} else {
		tx = db
	}
	model.TenantId = tenantId

	var sheet models.InventorySheetType
	err := tx.Model(&models.InventorySheetType{}).Where("id=?", model.ID).Find(&sheet).Error
	if err != nil {
		utils.Log("error", err.Error())
		if db == nil {
			schemaHelper.Rollback(tx)
		}
		return nil, err
	}

	if sheet.ID <= 0 {
		err = errors.New(error_messages.InventorySheetTypeNotfound)
		utils.Log("error", err.Error())
		if db == nil {
			schemaHelper.Rollback(tx)
		}
		return nil, err
	}

	err = tx.Model(&sheet).Select("Title", "Effect", "CreditAccountCode", "DebitAccountCode", "InsertJournal", "PriceCalculationType").Updates(models.InventorySheetType{
		Title:                model.Title,
		Effect:               model.Effect,
		CreditAccountCode:    model.CreditAccountCode,
		DebitAccountCode:     model.DebitAccountCode,
		InsertJournal:        model.InsertJournal,
		PriceCalculationType: model.PriceCalculationType,
	}).Error
	if err != nil {
		if db == nil {
			schemaHelper.Rollback(tx)
		}
		utils.Log("error", err)
		return nil, err
	}

	if db == nil {
		schemaHelper.Commit(tx)
	}

	return model, nil
}
