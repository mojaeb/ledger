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

type ProductUnitService struct {
	DB *gorm.DB
}

func NewProductUnitService(db *gorm.DB) *ProductUnitService {
	if db == nil {
		dbTmp, err := database.GetConnection()
		if err != nil {
			utils.Log("error", err.Error())
		} else {
			db = dbTmp

		}
	}
	return &ProductUnitService{DB: db}
}

// save given product into database .
func (s *ProductUnitService) Create(product *models.ProductUnit, tenantId int64) (*models.ProductUnit, error) {
	err := product.Validate()
	if err != nil {
		utils.Log("error", err.Error())
		return nil, err
	}
	tx := schemaHelper.Start(s.DB, tenantId)
	err = tx.Model(&models.ProductUnit{}).Create(&product).Error
	// check response .
	if err != nil {
		utils.Log("error", err.Error())
		schemaHelper.Rollback(tx)
		return nil, err
	}
	schemaHelper.Commit(tx)
	return product, err
}

// This function finds Transactions by given id and returns funded Transaction
func (s *ProductUnitService) FindById(id uint, tenantId int) (*models.ProductUnit, error) {
	tx := schemaHelper.Start(s.DB, int64(tenantId))

	unit := models.ProductUnit{}
	err := tx.Where("id=?", id).Find(&unit).Error
	if err != nil {
		utils.Log("error", err.Error())
		schemaHelper.Rollback(tx)
		return nil, err
	}
	schemaHelper.Commit(tx)
	return &unit, nil
}

// remove Transaction from database by given Transaction id
func (s *ProductUnitService) DeleteById(id uint, tenantId int) error {
	tx := schemaHelper.Start(s.DB, int64(tenantId))

	var count int64
	err := tx.Model(models.Product{}).
		Where("unit_id =? or big_unit_id= ?", id, id).
		Count(&count).Error
	if err != nil {
		utils.Log("error", err.Error())
		schemaHelper.Rollback(tx)
		return err
	}

	if count > 0 {
		err = errors.New(error_messages.ProductUnitInUseDeleteNotAllowed)
		utils.Log("error", err.Error())
		schemaHelper.Rollback(tx)
		return err
	}
	err = tx.Where("id=?", id).Delete(models.ProductUnit{}).Error
	if err != nil {
		utils.Log("error", err.Error())
		schemaHelper.Rollback(tx)
		return err
	}
	schemaHelper.Commit(tx)
	return nil
}

// This function returns array of Transactions
func (s *ProductUnitService) FindAll(tenantId int, page uint, perPage uint, orderBy *commons.Ordering, filters *[]commons.Filtering) commons.ResultSet {
	params := &helpers.FindAllParams{
		Db:       s.DB,
		TenantId: tenantId,
		Model:    models.ProductUnit{},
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
func (s *ProductUnitService) Update(model *models.ProductUnit, tenantId int64) (*models.ProductUnit, error) {
	err := model.Validate()
	if err != nil {
		utils.Log("error", err.Error())
		return nil, err
	}
	tx := schemaHelper.Start(s.DB, tenantId)
	var unit models.ProductUnit
	err = tx.Model(&models.ProductUnit{}).Where("id=?", model.ID).Find(&unit).Error
	if err != nil {
		utils.Log("error", err.Error())
		schemaHelper.Rollback(tx)
		return nil, err
	}
	err = tx.Model(&unit).Select("*").Updates(&model).Error
	if err != nil {
		utils.Log("error", err.Error())
		schemaHelper.Rollback(tx)
		return nil, err
	}
	schemaHelper.Commit(tx)
	return model, nil
}

func (s *ProductUnitService) FindByTitleOrCreate(title string, tenantId int64) (*models.ProductUnit, error) {

	tx := schemaHelper.Start(s.DB, tenantId)
	productUnit := models.ProductUnit{}
	query := tx.Model(&models.ProductUnit{}).Where("name=?", title).Find(&productUnit)

	if query.Error != nil {
		utils.Log("error", query.Error)
		schemaHelper.Rollback(tx)
		return nil, query.Error
	}

	if productUnit.ID > 0 {

		return &productUnit, nil
	} else {
		newProductUnit := models.ProductUnit{
			Name:        title,
			Description: "created by external code",
			IsDefault:   false,
		}

		query := tx.Model(&models.ProductUnit{}).Create(&newProductUnit)

		if query.Error != nil {
			utils.Log("error", query.Error)
			schemaHelper.Rollback(tx)
			return nil, query.Error
		}

		schemaHelper.Commit(tx)

		return &newProductUnit, nil
	}
}
