package services

import (
	"errors"
	"fmt"
	"github.com/lib/pq"
	"goledger/commons"
	"goledger/goledger-core/database"
	"goledger/goledger-core/error_messages"
	"goledger/goledger-core/models"
	"goledger/goledger-core/schemaHelper"
	"goledger/helpers"
	"goledger/utils"
	"gorm.io/gorm"
	"time"
)

type ProductCategoryService struct {
	DB *gorm.DB
}

type CloneProductCategoryRequest struct {
	DestinationParentID uint64 `json:"destination_parent_id"`
	Name                string `json:"name,omitempty"`
}

type CloneProductCategoryResult struct {
	RootCategoryID uint64 `json:"root_category_id"`
	Categories     int    `json:"categories_created"`
	Products       int    `json:"products_created"`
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

// CloneStructure duplicates a category subtree and its products without on-hand inventory or prices.
func (s *ProductCategoryService) CloneStructure(categoryID uint64, tenantID int64, request CloneProductCategoryRequest) (*CloneProductCategoryResult, error) {
	tx := schemaHelper.Start(s.DB, tenantID)
	var sourceCategories []models.ProductCategory
	rootPath := pq.Int64Array{int64(categoryID)}
	if err := tx.Where("id = ? OR ? <@ ancestors", categoryID, rootPath).Order("id ASC").Find(&sourceCategories).Error; err != nil {
		schemaHelper.Rollback(tx)
		return nil, err
	}
	if len(sourceCategories) == 0 {
		schemaHelper.Rollback(tx)
		return nil, errors.New(error_messages.ProductCategoryNotfound)
	}
	sourceByID := make(map[uint64]models.ProductCategory, len(sourceCategories))
	for _, category := range sourceCategories {
		sourceByID[category.ID] = category
	}
	if _, inSubtree := sourceByID[request.DestinationParentID]; request.DestinationParentID != 0 && inSubtree {
		schemaHelper.Rollback(tx)
		return nil, errors.New("destination parent cannot be inside the copied category tree")
	}
	var destinationParent models.ProductCategory
	if request.DestinationParentID > 0 {
		if err := tx.First(&destinationParent, request.DestinationParentID).Error; err != nil {
			schemaHelper.Rollback(tx)
			return nil, errors.New(error_messages.ParentNotFound)
		}
	}
	cloneIDs := make(map[uint64]uint64, len(sourceCategories))
	clonedCategories := make(map[uint64]models.ProductCategory, len(sourceCategories))
	createdCategories := 0
	for len(cloneIDs) < len(sourceCategories) {
		progress := false
		for _, source := range sourceCategories {
			if _, done := cloneIDs[source.ID]; done {
				continue
			}
			newParentID := source.ParentId
			var newParent models.ProductCategory
			if source.ID == categoryID {
				newParentID = request.DestinationParentID
				newParent = destinationParent
			} else {
				var mapped bool
				newParentID, mapped = cloneIDs[source.ParentId]
				if !mapped {
					continue
				}
				newParent = clonedCategories[source.ParentId]
			}
			name := source.Name
			if source.ID == categoryID {
				name = request.Name
				if name == "" {
					name = source.Name + " (کپی)"
				}
			}
			clone := models.ProductCategory{
				Name: name, Description: source.Description, ParentId: newParentID,
				IsRoot: newParentID == 0, HasChildren: source.HasChildren,
			}
			if newParentID > 0 {
				clone.Ancestors = append(pq.Int64Array{}, newParent.Ancestors...)
				clone.Ancestors = append(clone.Ancestors, int64(newParent.ID))
			}
			if err := tx.Omit("Parent", "Children", "Products").Create(&clone).Error; err != nil {
				schemaHelper.Rollback(tx)
				return nil, err
			}
			cloneIDs[source.ID] = clone.ID
			clonedCategories[source.ID] = clone
			createdCategories++
			if newParentID > 0 {
				if err := tx.Model(&models.ProductCategory{}).Where("id = ?", newParentID).Update("has_children", true).Error; err != nil {
					schemaHelper.Rollback(tx)
					return nil, err
				}
			}
			progress = true
		}
		if !progress {
			schemaHelper.Rollback(tx)
			return nil, errors.New("category tree contains an invalid parent relationship")
		}
	}
	var products []models.Product
	if err := tx.Preload("Taxes").Where("category_id IN ?", categoryIDs(sourceCategories)).Find(&products).Error; err != nil {
		schemaHelper.Rollback(tx)
		return nil, err
	}
	productService := NewProductService(tx)
	for _, source := range products {
		copyProduct := models.Product{
			Title: source.Title, Description: source.Description,
			Code:       fmt.Sprintf("COPY-%d-%d", source.ID, time.Now().UnixNano()),
			CategoryId: cloneIDs[source.CategoryId], IsService: source.IsService,
			UnitId: source.UnitId, BigUnitId: source.BigUnitId, UnitRatio: source.UnitRatio,
			Availability: source.Availability, MinimumInventory: source.MinimumInventory,
			Brand: source.Brand, Adult: source.Adult, Condition: source.Condition,
			EnergyEfficiencyClass: source.EnergyEfficiencyClass, AgeGroup: source.AgeGroup,
			Color: source.Color, Gender: source.Gender, Material: source.Material,
			Size: source.Size, SizeType: source.SizeType, SizeSystem: source.SizeSystem,
			Taxes: source.Taxes,
		}
		if err := productService.createProductInTx(&copyProduct, tenantID, tx); err != nil {
			schemaHelper.Rollback(tx)
			return nil, err
		}
	}
	schemaHelper.Commit(tx)
	return &CloneProductCategoryResult{
		RootCategoryID: cloneIDs[categoryID], Categories: createdCategories, Products: len(products),
	}, nil
}

func categoryIDs(categories []models.ProductCategory) []uint64 {
	ids := make([]uint64, 0, len(categories))
	for _, category := range categories {
		ids = append(ids, category.ID)
	}
	return ids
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
