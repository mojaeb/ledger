package services

import (
	"goledger/commons"
	"goledger/goledger-core/database"
	"goledger/goledger-core/models"
	"goledger/helpers"
	"goledger/utils"
	"gorm.io/gorm"
)

type HistoryService struct {
	DB *gorm.DB
}

func NewHistoryService(db *gorm.DB) *HistoryService {
	if db == nil {
		dbTmp, err := database.GetConnection()
		if err != nil {
			utils.Log("error", err.Error())
		} else {
			db = dbTmp
		}

	}
	return &HistoryService{DB: db}
}

// store History in database
func (historyService *HistoryService) Create(history models.History) int {
	db := historyService.DB
	// check if query has error .
	query := db.Save(&history)
	if query.Error != nil {
		utils.Log("error", query.Error.Error())
		return 0
	}

	return int(history.ID)
}

// This function finds history by given id and returns funded History
func (historyService *HistoryService) FindByIdAndTenantId(id uint, tenantId int) *models.History {
	db := historyService.DB
	History := models.History{}
	db.Where("id=? AND tenant_id=?", id, tenantId).Find(&History)
	return &History
}

/**
* remove History from database by given History id
* If the History is deleted, code 1 will be returned. Otherwise, code 0 will be returned
 */
func (historyService *HistoryService) DeleteByIdAndTenantId(id uint, tenantId int) int {
	db := historyService.DB
	return int(db.Where("id=? AND tenant_id=?", id, tenantId).Delete(models.History{}).RowsAffected)
}

// find and paginate all histories by given tenant id and filters .
func (historyService *HistoryService) FindAll(tenantId int, page uint, perPage uint, orderBy *commons.Ordering, filters *[]commons.Filtering) commons.ResultSet {

	params := &helpers.FindAllParams{
		TenantId: tenantId,
		Model:    &models.History{},
		Db:       historyService.DB,
		Page:     page,
		PerPage:  perPage,
		OrderBy:  orderBy,
		Filters:  filters,
		PreLoads: &[]string{"Member", "Journal"},
	}
	resultSet := helpers.FindAllGeneric(params)
	return resultSet
}

// update the given History model .
func (historyService *HistoryService) Update(history *models.History) int {
	db := historyService.DB
	query := db.Where("id=? AND tenant_id=?", history.ID, history.TenantId).Model(&models.History{}).Select("*").Updates(&history)
	return int(query.RowsAffected)
}
