package services

import (
	"errors"
	"github.com/lib/pq"
	"goledger/commons"
	"goledger/goledger-core/database"
	"goledger/goledger-core/error_messages"
	"goledger/goledger-core/models"
	"goledger/goledger-core/schemaHelper"
	"goledger/helpers"
	"goledger/utils"
	"gorm.io/gorm"
)

type ProductCategoryService struct {
	DB *gorm.DB
}

func NewProductCategoryService(db *gorm.DB) *ProductCategoryService {
	if db == nil {
		dbTmp, err := database.GetConnection()
		if err != nil {
			utils.Log("error", err.Error())
		} else {
			db = dbTmp

		}
	}
	return &ProductCategoryService{DB: db}
}

// save given product into database .
func (s *ProductCategoryService) Create(category *models.ProductCategory, tenantId int64) (*models.ProductCategory, error) {

	err := category.Validate()
	if err != nil {
		utils.Log("error", err.Error())
		return nil, err
	}

	tx := schemaHelper.Start(s.DB, tenantId)
	category.HasChildren = false
	category.IsRoot = true
	if category.ParentId > 0 {
		var parentId uint64 = category.ParentId
		parent, err := s.FindById(uint(parentId), int(tenantId))
		if err != nil {
			schemaHelper.Rollback(tx)
			utils.Log("error", err.Error())
			return nil, err
		}
		if parent != nil && parent.ID > 0 {
			err := tx.Model(&parent).Select("HasChildren").Updates(&models.ProductCategory{HasChildren: true}).Error
			if err != nil {
				schemaHelper.Rollback(tx)
				utils.Log("error", err.Error())
				return nil, err
			}
			category.HasChildren = false
			category.IsRoot = false

			ancestors := make([]int64, 0)
			if parent.Ancestors != nil {
				for i := 0; i < len(parent.Ancestors); i++ {
					ancestors = append(ancestors, parent.Ancestors[i])
				}
				ancestors = append(ancestors, int64(parent.ID))
				category.Ancestors = ancestors
			} else {
				ancestors = append(ancestors, int64(parent.ID))
				category.Ancestors = ancestors
			}
		} else {
			err = errors.New(error_messages.ParentNotFound)
			schemaHelper.Rollback(tx)
			utils.Log("error", err.Error())
			return nil, err
		}
	}

	err = tx.Model(&models.ProductCategory{}).Create(&category).Error
	// check response .
	if err != nil {
		utils.Log("error", err.Error())
		schemaHelper.Rollback(tx)
		return nil, err
	}
	schemaHelper.Commit(tx)
	return category, err
}

// This function finds Transactions by given id and returns funded Transaction
func (s *ProductCategoryService) FindById(id uint, tenantId int) (*models.ProductCategory, error) {
	tx := schemaHelper.Start(s.DB, int64(tenantId))
	category := models.ProductCategory{}
	err := tx.Where("id=?", id).Preload("Parent").Preload("Children").Find(&category).Error
	if err != nil {
		utils.Log("error", err.Error())
		schemaHelper.Rollback(tx)
		return nil, err
	}
	schemaHelper.Commit(tx)
	return &category, nil
}

// remove Transaction from database by given Transaction id
func (s *ProductCategoryService) DeleteById(id uint, tenantId int) error {
	tx := schemaHelper.Start(s.DB, int64(tenantId))
	//err := tx.Where("id=?", id).Delete(models.ProductCategory{}).Error
	//if err != nil {
	//	utils.Log("error", err.Error())
	//	schemaHelper.Rollback(tx)
	//	return err
	//}

	ancestors := &pq.Int64Array{int64(id)}

	var count int64
	err := tx.Model(models.Product{}).
		Joins("left join product_categories c on c.id= products.category_id ").
		Where("c.id=? or ? <@ c.ancestors ", id, ancestors).Count(&count).Error
	if err != nil {
		utils.Log("error", err.Error())
		schemaHelper.Rollback(tx)
		return err
	}

	if count > 0 {
		err = errors.New(error_messages.CategoryInUsedDeleteNotAllowed)
		utils.Log("error", err.Error())
		schemaHelper.Rollback(tx)
		return err
	}
	err = tx.Where("id=? or ? <@ ancestors ", id, ancestors).Delete(models.ProductCategory{}).Error
	if err != nil {
		utils.Log("error", err.Error())
		schemaHelper.Rollback(tx)
		return err
	}
	schemaHelper.Commit(tx)
	return nil
}

// This function returns array of Transactions
func (s *ProductCategoryService) FindAll(tenantId int, page uint, perPage uint, orderBy *commons.Ordering, filters *[]commons.Filtering) commons.ResultSet {
	params := &helpers.FindAllParams{
		Db:       s.DB,
		TenantId: tenantId,
		Model:    models.ProductCategory{},
		OrderBy:  orderBy,
		Filters:  filters,
		Page:     page,
		PerPage:  perPage,
		PreLoads: &[]string{"Parent"},
	}
	resultSet := helpers.FindAllGeneric(params)
	return resultSet
}

// update the given Transaction
func (s *ProductCategoryService) Update(model *models.ProductCategory, tenantId int64) (*models.ProductCategory, error) {

	err := model.Validate()
	if err != nil {
		utils.Log("error", err.Error())
		return nil, err
	}

	tx := schemaHelper.Start(s.DB, tenantId)
	var category models.ProductCategory
	err = tx.Model(&models.ProductCategory{}).Where("id=?", model.ID).Find(&category).Error
	if err != nil {
		utils.Log("error", err.Error())
		schemaHelper.Rollback(tx)
		return nil, err
	}
	if category.ID == 0 {
		err = errors.New(error_messages.ProductCategoryNotfound)
		utils.Log("error", err.Error())
		schemaHelper.Rollback(tx)
		return nil, err
	}

	if model.ParentId > 0 {
		var parentId uint64 = model.ParentId
		parent, err := s.FindById(uint(parentId), int(tenantId))
		if err != nil {
			schemaHelper.Rollback(tx)
			utils.Log("error", err.Error())
			return nil, err
		}
		if parent != nil && parent.ID > 0 {
			err := tx.Model(&parent).Select("HasChildren").Updates(&models.ProductCategory{HasChildren: true}).Error
			if err != nil {
				schemaHelper.Rollback(tx)
				utils.Log("error", err.Error())
				return nil, err
			}

			model.IsRoot = false
			ancestors := make([]int64, 0)
			if parent.Ancestors != nil {
				for i := 0; i < len(parent.Ancestors); i++ {
					ancestors = append(ancestors, parent.Ancestors[i])
				}
				ancestors = append(ancestors, int64(parent.ID))
				model.Ancestors = ancestors
			} else {
				ancestors = append(ancestors, int64(parent.ID))
				model.Ancestors = ancestors
			}
		} else {
			err = errors.New(error_messages.ParentNotFound)
			schemaHelper.Rollback(tx)
			utils.Log("error", err.Error())
			return nil, err
		}
	} else {
		model.IsRoot = true
		model.Ancestors = nil
	}

	if model.ParentId != category.ParentId {
		model.HasChildren = false
	} else if category.HasChildren == true {
		model.HasChildren = true
	}

	err = tx.Model(&category).Select("*").Updates(&model).Error
	if err != nil {
		utils.Log("error", err.Error())
		schemaHelper.Rollback(tx)
		return nil, err
	}
	schemaHelper.Commit(tx)
	return &category, nil
}
