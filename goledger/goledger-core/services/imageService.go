package services

import (
	"goledger/commons"
	"goledger/goledger-core/models"
	"goledger/goledger-core/schemaHelper"
	"goledger/helpers"
	"goledger/utils"
	"gorm.io/gorm"
)

type ImageService struct {
	DB *gorm.DB
}

func NewImageService(db *gorm.DB) *ImageService {

	return &ImageService{DB: db}
}

// save given product into database .
func (s *ImageService) Create(image *models.ProductImage, tenantId int64) (*models.ProductImage, error) {

	tx := schemaHelper.Start(s.DB, tenantId)
	err := tx.Model(&models.ProductImage{}).Create(&image).Error
	// check response .
	if err != nil {
		utils.Log("error", err.Error())
		schemaHelper.Rollback(tx)
		return nil, err
	}
	schemaHelper.Commit(tx)
	return image, err
}

// This function finds Transactions by given id and returns funded Transaction
func (s *ImageService) FindById(id uint, tenantId int) (*models.ProductImage, error) {
	tx := schemaHelper.Start(s.DB, int64(tenantId))
	unit := models.ProductImage{}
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
func (s *ImageService) DeleteById(id uint, tenantId int) error {
	tx := schemaHelper.Start(s.DB, int64(tenantId))
	err := tx.Where("id=?", id).Delete(models.ProductImage{}).Error
	if err != nil {
		utils.Log("error", err.Error())
		schemaHelper.Rollback(tx)
		return err
	}
	schemaHelper.Commit(tx)
	return nil
}

// This function returns array of Transactions
func (s *ImageService) FindAll(tenantId int, page uint, perPage uint, orderBy *commons.Ordering, filters *[]commons.Filtering) commons.ResultSet {
	params := &helpers.FindAllParams{
		Db:       s.DB,
		TenantId: tenantId,
		Model:    models.ProductImage{},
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
func (s *ImageService) Update(model *models.ProductImage, tenantId int64) (*models.ProductImage, error) {
	tx := schemaHelper.Start(s.DB, tenantId)
	var unit models.ProductImage
	err := tx.Model(&models.ProductImage{}).Where("id=?", model.ID).Find(&unit).Error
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
