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

type TaxService struct {
	DB *gorm.DB
}

func NewTaxService(db *gorm.DB) *TaxService {
	if db == nil {
		dbTmp, err := database.GetConnection()
		if err != nil {
			utils.Log("error", err.Error())
		} else {
			db = dbTmp

		}
	}
	return &TaxService{DB: db}
}

// save given product into database .
func (s *TaxService) Create(tax *models.Tax, tenantId int64) (*models.Tax, error) {

	tx := schemaHelper.Start(s.DB, tenantId)
	err := tx.Model(&models.Tax{}).Create(&tax).Error
	// check response .
	if err != nil {
		utils.Log("error", err.Error())
		schemaHelper.Rollback(tx)
		return nil, err
	}
	schemaHelper.Commit(tx)
	return tax, err
}

// This function finds Transactions by given id and returns funded Transaction
func (s *TaxService) FindById(id uint, tenantId int) (*models.Tax, error) {
	tx := schemaHelper.Start(s.DB, int64(tenantId))
	tax := models.Tax{}
	err := tx.Where("id=?", id).Find(&tax).Error
	if err != nil {
		utils.Log("error", err.Error())
		schemaHelper.Rollback(tx)
		return nil, err
	}
	schemaHelper.Commit(tx)
	return &tax, nil
}

// remove Transaction from database by given Transaction id
func (s *TaxService) DeleteById(id uint, tenantId int) error {
	tx := schemaHelper.Start(s.DB, int64(tenantId))

	var count int64
	err := tx.Table("product_taxes").
		Where("tax_id = ?", id).
		Count(&count).Error
	if err != nil {
		utils.Log("error", err.Error())
		schemaHelper.Rollback(tx)
		return err
	}

	if count > 0 {
		err = errors.New(error_messages.TaxInUseDeleteNotAllowed)
		utils.Log("error", err.Error())
		schemaHelper.Rollback(tx)
		return err
	}

	err = tx.Where("id=?", id).Delete(models.Tax{}).Error
	if err != nil {
		utils.Log("error", err.Error())
		schemaHelper.Rollback(tx)
		return err
	}
	schemaHelper.Commit(tx)
	return nil
}

// This function returns array of Transactions
func (s *TaxService) FindAll(tenantId int, page uint, perPage uint, orderBy *commons.Ordering, filters *[]commons.Filtering) commons.ResultSet {
	params := &helpers.FindAllParams{
		Db:       s.DB,
		TenantId: tenantId,
		Model:    models.Tax{},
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
func (s *TaxService) Update(model *models.Tax, tenantId int64) (*models.Tax, error) {
	tx := schemaHelper.Start(s.DB, tenantId)
	var tax models.Tax
	err := tx.Model(&models.Tax{}).Where("id=?", model.ID).Find(&tax).Error
	if err != nil {
		utils.Log("error", err.Error())
		schemaHelper.Rollback(tx)
		return nil, err
	}
	err = tx.Model(&tax).Select("*").Updates(&model).Error
	if err != nil {
		utils.Log("error", err.Error())
		schemaHelper.Rollback(tx)
		return nil, err
	}
	schemaHelper.Commit(tx)
	return &tax, nil
}
