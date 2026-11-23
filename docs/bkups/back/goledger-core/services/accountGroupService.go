package services

import (
	"errors"
	"fmt"
	"goledger/commons"
	"goledger/config"
	"goledger/goledger-core/database"
	"goledger/goledger-core/models"
	"goledger/goledger-core/schemaHelper"
	"goledger/helpers"
	"goledger/utils"
	"gorm.io/gorm"
)

type AccountGroupService struct {
	DB *gorm.DB
}

func NewAccountGroupService(db *gorm.DB) *AccountGroupService {
	if db == nil {
		dbTmp, err := database.GetConnection()
		if err != nil {
			utils.Log("error", err.Error())
		} else {
			db = dbTmp
		}
	}
	return &AccountGroupService{DB: db}
}

// This function reads the AccountGroup model from the input and stores it in the database.
func (a *AccountGroupService) Create(accountGroup models.AccountGroup, tenantId int64) (*models.AccountGroup, error) {

	db := schemaHelper.Start(a.DB, tenantId)
	if utils.CountDigits(accountGroup.Code) != config.AccountGroupCodeLength {
		return nil, errors.New(fmt.Sprintf("account's code length is not equal to {%d} .", config.AccountGroupCodeLength))
	}

	err := db.Model(&models.AccountGroup{}).Save(&accountGroup).Error
	// return 0 if query execution has a error
	if err != nil {
		schemaHelper.Rollback(db)
		utils.Log("error", err)
		return nil, err
	}
	schemaHelper.Commit(db)
	return &accountGroup, nil
}

// This function finds AccountGroup by given id and returns funded AccountGroup
func (a *AccountGroupService) FindById(id uint, tenantId int) *models.AccountGroup {
	db := a.DB
	table := utils.GetTableSchema(int64(tenantId), tables.AccountGroups)
	accountGroup := models.AccountGroup{}
	db.Table(table).Where("id=?", id).Find(&accountGroup)
	return &accountGroup
}

func (a *AccountGroupService) FindByCode(code int64, tenantId int64) *models.AccountGroup {
	db := a.DB
	table := utils.GetTableSchema(tenantId, tables.AccountGroups)
	accountGroup := models.AccountGroup{}
	db.Table(table).Where("code=?", code).Find(&accountGroup)
	return &accountGroup
}

/**
remove AccountGroup from database by given AccountGroup id
If the AccountGroup is deleted, code 1 will be returned. Otherwise, code 0 will be returned
*/
func (a *AccountGroupService) DeleteById(id uint, tenantId int) int {
	db := a.DB
	table := utils.GetTableSchema(int64(tenantId), tables.AccountGroups)
	return int(db.Table(table).Where("id=?", id).Delete(models.AccountGroup{}).RowsAffected)
}

//This function returns array of AccountGroups
func (a *AccountGroupService) FindAll(tenantId int, page uint, perPage uint, orderBy *commons.Ordering, filters *[]commons.Filtering) commons.ResultSet {
	schema := utils.GetSchemaPrefix(int64(tenantId))
	params := &helpers.FindAllParams{
		Db:       a.DB,
		Model:    models.AccountGroup{},
		Schema:   schema,
		OrderBy:  orderBy,
		Filters:  filters,
		Page:     page,
		PerPage:  perPage,
		TenantId: tenantId,
	}
	resultSet := helpers.FindAllGeneric(params)
	return resultSet
}

// This function updates the given AccountGroup
func (a *AccountGroupService) Update(accountGroup *models.AccountGroup, tenantId int64) (*models.AccountGroup, error) {
	db := a.DB
	table := utils.GetTableSchema(tenantId, tables.AccountGroups)

	if utils.CountDigits(accountGroup.Code) != config.AccountGroupCodeLength {
		return nil, errors.New(fmt.Sprintf("account's code length is not equal to {%d} .", config.AccountGroupCodeLength))
	}

	query := db.Table(table).Where("id=?", accountGroup.ID).Model(&models.AccountGroup{}).Select("*").Updates(&accountGroup)

	if query.Error != nil {
		utils.Log("error", query.Error)
		return nil, query.Error
	}

	return accountGroup, nil
}

func (a *AccountGroupService) AccountsCount(groupId int, tenantId int) int {
	var count int64
	table := utils.GetTableSchema(int64(tenantId), tables.AccountGroups)
	a.DB.Table(table).Where("group_id=?", groupId).Count(&count)
	return int(count)
}
