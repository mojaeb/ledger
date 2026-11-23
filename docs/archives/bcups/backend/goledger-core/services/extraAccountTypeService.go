package services

import (
	"errors"
	"fmt"
	"goledger/commons"
	"goledger/config"
	"goledger/goledger-core/database"
	"goledger/goledger-core/models"
	"goledger/goledger-core/schemaHelper"
	"goledger/utils"
	"gorm.io/gorm"
)

type ExtraAccountTypeService struct {
	DB *gorm.DB
}

func NewExtraAccountTypeService(db *gorm.DB) *ExtraAccountTypeService {
	if db == nil {
		dbTmp, err := database.GetConnection()
		if err != nil {
			utils.Log("error", err.Error())
		} else {
			db = dbTmp

		}
	}

	return &ExtraAccountTypeService{DB: db}
}

func (as *ExtraAccountTypeService) Create(accountType models.ExtraAccountType) (*models.ExtraAccountType, error) {

	extraAccountTypesTbl := utils.GetTableSchema(accountType.TenantId, tables.ExtraAccountTypes)

	if utils.CountDigits(accountType.Code) != config.ExtraAccountTypeCodeLength {
		return nil, errors.New(fmt.Sprintf("extra account type length is not equals to {%d}", config.ExtraAccountTypeCodeLength))
	}

	query := as.DB.Table(extraAccountTypesTbl).Save(&accountType)

	if query.Error != nil {
		utils.Log("error", query.Error.Error())
		return nil, query.Error
	}

	return &accountType, nil
}

func (as *ExtraAccountTypeService) Update(accountType models.ExtraAccountType) (*models.ExtraAccountType, error) {
	tx := schemaHelper.Start(as.DB, accountType.TenantId)
	query := tx.Model(&models.ExtraAccountType{}).Where("id=?", accountType.ID).Select("*").Updates(&accountType)

	if query.Error != nil {
		utils.Log("error", query.Error)
		schemaHelper.Rollback(tx)
		return nil, query.Error
	}

	schemaHelper.Commit(tx)

	return &accountType, nil
}

func (as *ExtraAccountTypeService) FindById(id uint, tenantId int) (*models.ExtraAccountType, error) {
	extraAccountType := models.ExtraAccountType{}
	//extraAccountTypesTbl := utils.GetTableSchema(int64(tenantId), tables.ExtraAccountTypes)
	//metasTbl := utils.GetTableSchema(int64(tenantId), tables.MetaProperties)

	tx := schemaHelper.Start(as.DB, int64(tenantId))
	tx = tx.Model(&models.ExtraAccountType{}).Where("id=?", id).Preload("MetaProperties").Find(&extraAccountType)
	if tx.Error != nil {
		utils.Log("error", tx.Error)
		schemaHelper.Rollback(tx)
		return nil, tx.Error
	}

	//var metas []models.MetaProperties
	//as.DB.Table(metasTbl).Where("extra_account_type_id=?", extraAccountType.ID).Find(&metas)
	//extraAccountType.MetaProperties = metas
	schemaHelper.Commit(tx)
	return &extraAccountType, nil
}

func (as *ExtraAccountTypeService) FindAll(tenantId int, page uint, perPage uint, orderBy *commons.Ordering, filters *[]commons.Filtering, accountId int) []models.ExtraAccountType {
	db := as.DB
	extraAccountTypesTbl := utils.GetTableSchema(int64(tenantId), tables.ExtraAccountTypes)
	extraAccountsTbl := utils.GetTableSchemaWithCotation(int64(tenantId), tables.ExtraAccounts)
	transactionsTbl := utils.GetTableSchemaWithCotation(int64(tenantId), tables.Transactions)
	extraAccountTypesRelationsTbl := utils.GetTableSchemaWithCotation(int64(tenantId), tables.ExtraAccountTypesAccountsRelations)
	accountsTbl := utils.GetTableSchemaWithCotation(int64(tenantId), tables.Accounts)
	metasTbl := utils.GetTableSchema(int64(tenantId), tables.MetaProperties)

	extraAccountTypes := make([]models.ExtraAccountType, 0)
	db.Table(extraAccountTypesTbl).Find(&extraAccountTypes)

	for x := range extraAccountTypes {
		extraAccountTypes[x].CanModify = true

		var relationCount int64 = 0
		if accountId != 0 {
			query := db.Table(transactionsTbl + " t").Select("default_account_id,extra_account_id")
			query = query.Joins("join " + extraAccountsTbl + " ex on t.extra_account_id = ex.id")
			query = query.Joins("join " + extraAccountTypesRelationsTbl + " ty on ex.extra_account_type_id = ty.extra_account_type_id and t.default_account_id=ty.account_id")
			query = query.Joins("join " + accountsTbl + " a on a.id=t.default_account_id")
			query = query.Where(" a.id=? and ty.extra_account_type_id in (?) ", accountId, extraAccountTypes[x].ID)
			query = query.Count(&relationCount)
			if relationCount > 0 {
				extraAccountTypes[x].CanModify = false
			}
		}

		var metas []models.MetaProperties
		as.DB.Table(metasTbl).Where(" extra_account_type_id=?", extraAccountTypes[x].ID).Find(&metas)
		extraAccountTypes[x].MetaProperties = metas
	}

	return extraAccountTypes
}

func (as *ExtraAccountTypeService) Delete(id int, tenantId uint) int {
	extraAccountTypesTbl := utils.GetTableSchema(int64(tenantId), tables.ExtraAccountTypes)
	return int(as.DB.Table(extraAccountTypesTbl).Where("id=?", id).Delete(models.ExtraAccountType{}).RowsAffected)
}

func (as *ExtraAccountTypeService) AddAccount(accountId uint, tenantId int, accountIds []int64) error {
	db := as.DB
	extraAccountType, err := as.FindById(accountId, tenantId)
	if err != nil {
		return err
	}
	accountService := NewAccountService(db)

	for x := range accountIds {
		account := accountService.FindById(uint64(accountIds[x]), tenantId)
		if account.ID != 0 {
			err := db.Model(&extraAccountType).Association("Accounts").Append(account).Error
			if err != nil {
				utils.Log("error", err)
				return errors.New(err())
			}
		}

	}

	return nil
}

func (as *ExtraAccountTypeService) RemoveAccount(accountId uint, tenantId int, accountIds []int64) error {
	db := as.DB
	extraAccountType, err := as.FindById(accountId, tenantId)
	if err != nil {
		utils.Log("error", err.Error())
		return err
	}
	accountService := NewAccountService(db)

	for x := range accountIds {
		account := accountService.FindById(uint64(accountIds[x]), tenantId)
		q := db.Model(&extraAccountType).Association("Accounts").Delete(account).Error
		if q != nil {
			utils.Log("error", q)
			return errors.New(q())
		}
	}

	return nil
}

func (as *ExtraAccountTypeService) UpdateAccount(accountId uint, tenantId int, accountIds []int64) error {
	db := as.DB
	extraAccountType, err := as.FindById(accountId, tenantId)
	if err != nil {
		utils.Log("error", err.Error())
		return err
	}
	accountService := NewAccountService(db)
	accounts := make([]models.Account, 0)
	for x := range accountIds {
		account := accountService.FindById(uint64(accountIds[x]), tenantId)
		if account.ID != 0 {
			accounts = append(accounts, *account)
		}
	}
	q := db.Model(&extraAccountType).Association("Accounts").Replace(accounts)
	if q != nil && q.Error != nil {
		utils.Log("error", q.Error)
		return errors.New(q.Error())
	}
	return nil
}

func (as *ExtraAccountTypeService) GetAccounts(id int, tenantId int, page uint, perPage uint, orderBy *commons.Ordering, filters *[]commons.Filtering) []models.Account {

	var result []models.Account

	db := as.DB
	extraAccountType, _ := as.FindById(uint(id), tenantId)

	accountsTbl := utils.GetTableSchemaWithCotation(int64(tenantId), tables.Accounts)
	extraAccountTypesRelationsTbl := utils.GetTableSchemaWithCotation(int64(tenantId), tables.ExtraAccountTypesAccountsRelations)

	query := db.Table(accountsTbl+" accounts").
		Joins("join "+extraAccountTypesRelationsTbl+" exa on accounts.id = exa.account_id AND exa.extra_account_type_id=?", extraAccountType.ID)

	query = query.Scan(&result)
	return result
}

func (as *ExtraAccountTypeService) GetExtraAccounts(id int, tenantId int, page uint, perPage uint, orderBy *commons.Ordering, filters *[]commons.Filtering) []models.ExtraAccount {

	var result []models.ExtraAccount

	as.DB.Table(utils.GetTableSchema(int64(tenantId), tables.ExtraAccounts)).Where("extra_account_type_id=?", id).Find(&result)

	return result
}

func (as *ExtraAccountTypeService) ExtraAccountsCount(id uint, tenantId int) int64 {
	var count int64 = 0
	extraAccountTypesTbl := utils.GetTableSchema(int64(tenantId), tables.ExtraAccountTypes)
	as.DB.Table(extraAccountTypesTbl).Where("extra_account_type_id =?", id).Count(&count)
	return count
}

func (as *ExtraAccountTypeService) FindByCode(code int, tenantId uint64) *models.ExtraAccountType {

	//extraAccountTypesTbl := utils.GetTableSchema(int64(tenantId), tables.ExtraAccountTypes)
	extraAccountType := models.ExtraAccountType{}
	as.DB.Model(&models.ExtraAccountType{}).Where("code=?", code).Find(&extraAccountType)
	return &extraAccountType
}

func (as *ExtraAccountTypeService) FindByKey(key string, tenantId uint64) *models.ExtraAccountType {
	//db := as.DB
	//extraAccountTypesTbl := utils.GetTableSchema(int64(tenantId), tables.ExtraAccountTypes)
	//extraAccountType := models.ExtraAccountType{}
	//db.Table(extraAccountTypesTbl).Where("key=?", key).Preload("MetaProperties").Find(&extraAccountType)
	//return &extraAccountType

	tx := schemaHelper.Start(as.DB, int64(tenantId))
	extraAccountType := models.ExtraAccountType{}

	if query := tx.Model(&models.ExtraAccountType{}).Where("key=?", key).Scan(&extraAccountType); query.Error != nil {

		schemaHelper.Rollback(tx)
		return nil
	}
	metas := make([]models.MetaProperties, 0)
	tx.Model(&models.MetaProperties{}).Where("extra_account_type_id=?", extraAccountType.ID).Scan(&metas)
	extraAccountType.MetaProperties = metas
	schemaHelper.Rollback(tx)
	return &extraAccountType
}
