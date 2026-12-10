package services

import (
	"github.com/pkg/errors"
	"goledger/commons"
	"goledger/goledger-core/database"
	"goledger/goledger-core/dtos"
	"goledger/goledger-core/models"
	"goledger/goledger-core/schemaHelper"
	"goledger/helpers"
	"goledger/utils"
	"gorm.io/gorm"
)

type SettingService struct {
	DB *gorm.DB
}

func NewSettingService(db *gorm.DB) *SettingService {
	if db == nil {
		dbTmp, err := database.GetConnection()
		if err != nil {
			utils.Log("error", err.Error())
		} else {
			db = dbTmp
		}

	}
	//.Session(&gorm.Session{})
	return &SettingService{DB: db}
}

// This function reads the Setting model from the input and stores it in the database.
func (settingService *SettingService) Create(setting models.Setting) (*models.Setting, error) {
	settingsTbl := utils.GetTableSchema(setting.TenantId, tables.Settings)
	db := settingService.DB
	var count int64 = 0
	db.Table(settingsTbl).Count(&count)

	if count > 0 {
		return nil, errors.New("The tenant ID is duplicated.")
	}
	q := db.Table(settingsTbl).Save(&setting)
	// check query error .
	if q.Error != nil {
		utils.Log("error", q.Error.Error())
		return nil, q.Error
	}
	return &setting, nil
}

// This function finds Setting by given id and returns funded Setting
func (settingService *SettingService) FindById(id uint, tenantId int) *models.Setting {
	settingsTbl := utils.GetTableSchema(int64(tenantId), tables.Settings)
	db := settingService.DB
	setting := models.Setting{}
	db.Table(settingsTbl).Where("id=?", id).Find(&setting)
	return &setting
}

/**
* remove Setting from database by given Setting id .
* If the Setting is deleted, code 1 will be returned. Otherwise, code 0 will be returned .
 */
func (settingService *SettingService) DeleteById(id uint, tenantId int) int {
	db := settingService.DB
	settingsTbl := utils.GetTableSchema(int64(tenantId), tables.Settings)
	query := db.Table(settingsTbl).Where("id=?", id).Delete(models.Setting{})
	return int(query.RowsAffected)
}

// This function returns array of Settings
func (settingService *SettingService) FindAll(tenantId int, page uint, perPage uint, orderBy *commons.Ordering, filters *[]commons.Filtering) commons.ResultSet {
	//var Settings []models.Setting
	//db := settingService.DB

	params := &helpers.FindAllParams{
		TenantId: tenantId,
		Model:    &models.Setting{},
		Db:       settingService.DB,
		Schema:   utils.GetSchemaPrefix(int64(tenantId)),
		Page:     page,
		PerPage:  perPage,
		OrderBy:  orderBy,
		Filters:  filters,
	}
	resultSet := helpers.FindAllGeneric(params)
	return resultSet
}

// This function updates the given Setting
func (settingService *SettingService) Update(setting *models.Setting) int {
	db := settingService.DB
	settingsTbl := utils.GetTableSchema(int64(setting.TenantId), tables.Settings)
	query := db.Table(settingsTbl).Where("id=?", setting.ID).Select("*").Updates(&setting)
	return int(query.RowsAffected)
}

func (settingService *SettingService) UpdateBusinessProps(model *dtos.UpdateSetting) error {

	err := settingService.DB.
		Model(&models.Tenant{}).
		Where("tenant_id=?", model.TenantId).
		Update("name", model.BusinessTitle).Error
	if err != nil {
		utils.Log("error", err)
		return err
	}

	tx := schemaHelper.Start(settingService.DB, model.TenantId)

	err = tx.Model(&models.Setting{}).Where("id=?", model.Id).Select(
		"EconomicCode",
		"NationalID",
		"RegNumber",
		"Province",
		"City",
		"County",
		"Address",
		"PhoneNumber",
		"PostalCode",
		"BusinessCurrency",
	).Updates(models.Setting{
		EconomicCode:     model.EconomicCode,
		NationalID:       model.NationalID,
		RegNumber:        model.RegNumber,
		Province:         model.Province,
		City:             model.City,
		County:           model.County,
		Address:          model.Address,
		PhoneNumber:      model.PhoneNumber,
		BusinessCurrency: model.BusinessCurrency,
		PostalCode:       model.PostalCode}).Error
	if err != nil {
		schemaHelper.Rollback(tx)
		return err
	}
	schemaHelper.Commit(tx)

	return nil
}

func (settingService *SettingService) UpdateAccountSetting(model *dtos.AccountCodesSettingDto) error {
	tx := schemaHelper.Start(settingService.DB, model.TenantId)

	accounts := map[string]interface{}{
		"receivable_account_code":         model.ReceivableAccountCode,
		"payable_account_code":            model.PayableAccountCode,
		"tax_account_code":                model.TaxAccountCode,
		"people_account_code":             model.PeopleAccountCode,
		"cash_account_code":               model.CashAccountCode,
		"bank_account_code":               model.BankAccountCode,
		"receivable_docs_account_code":    model.ReceivableDocsAccountCode,
		"payable_docs_account_code":       model.PayableDocsAccountCode,
		"passing_docs_account_code":       model.PassingDocsAccountCode,
		"return_cheque_account_code":      model.ReturnChequeAccountCode,
		"earning_summary_account_code":    model.EarningSummaryAccountCode,
		"retained_earning_account_code":   model.RetainedEarningAccountCode,
		"default_operational_tax_percent": model.DefaultOperationalTaxPercent,
		"operational_tax_account_code":    model.OperationalTaxAccountCode,
		"ending_account_code":             model.EndingAccountCode,
		"opening_account_code":            model.OpeningAccountCode,
	}
	if model.ShippingAccountCode != nil {
		accounts["shipping_account_code"] = *model.ShippingAccountCode
	}
	err := tx.Model(&models.Setting{}).Where("id = ?", model.Id).Updates(accounts).Error

	if err != nil {
		utils.Log("error", err.Error())
		schemaHelper.Rollback(tx)
		return err
	}
	schemaHelper.Commit(tx)
	return nil
}

func (settingService *SettingService) FindByTenantId(tenantId uint) (*models.Setting, error) {
	var settings []models.Setting
	tx := schemaHelper.Start(settingService.DB, int64(tenantId))

	if err := tx.Model(&models.Setting{}).Find(&settings).Error; err != nil {
		schemaHelper.Rollback(tx)
		return nil, err
	}

	schemaHelper.Commit(tx)

	if settings != nil && len(settings) > 0 {
		return &settings[0], nil
	}

	return nil, nil
}

func (settingService *SettingService) FindBusinessByTenantId(tenantId uint) (*dtos.UpdateSetting, error) {
	var settings []models.Setting
	var businessTitle string
	model := &dtos.UpdateSetting{}
	err := settingService.DB.Model(&models.Tenant{}).
		Where("tenant_id=?", tenantId).Pluck("Name", &businessTitle).Error
	if err != nil {
		utils.Log("error", err)
		return nil, err
	}

	model.TenantId = int64(tenantId)
	model.BusinessTitle = businessTitle

	tx := schemaHelper.Start(settingService.DB, int64(tenantId))

	if err := tx.Model(&models.Setting{}).Find(&settings).Error; err != nil {
		schemaHelper.Rollback(tx)
		return nil, err
	}

	schemaHelper.Commit(tx)

	if settings != nil && len(settings) > 0 {
		model.Id = settings[0].ID
		model.Address = settings[0].Address
		model.City = settings[0].City
		model.County = settings[0].County
		model.EconomicCode = settings[0].EconomicCode
		model.NationalID = settings[0].NationalID
		model.PhoneNumber = settings[0].PhoneNumber
		model.PostalCode = settings[0].PostalCode
		model.Province = settings[0].Province
		model.RegNumber = settings[0].RegNumber
		model.BusinessCurrency = settings[0].BusinessCurrency
		return model, nil
	}

	return nil, nil
}

func (settingService *SettingService) FindBusinessAccountsByTenantId(tenantId uint) (*dtos.AccountSettingsDto, error) {
	var settings []models.Setting
	model := &dtos.AccountSettingsDto{}
	model.TenantId = int64(tenantId)
	tx := schemaHelper.Start(settingService.DB, int64(tenantId))

	if err := tx.Model(&models.Setting{}).Find(&settings).Error; err != nil {
		schemaHelper.Rollback(tx)
		return nil, err
	}

	schemaHelper.Commit(tx)

	if settings != nil && len(settings) > 0 {
		model.Id = settings[0].ID
		//model.OperationalTaxAccountCode = settings[0].OperationalTaxAccountCode
		//model.OpeningAccountCode = settings[0].OpeningAccountCode
		//model.EndingAccountCode = settings[0].EndingAccountCode
		//model.RetainedEarningAccountCode = settings[0].RetainedEarningAccountCode
		//model.EarningSummaryAccountCode = settings[0].EarningSummaryAccountCode
		//model.TaxAccountCode = settings[0].TaxAccountCode
		//model.PassingDocsAccountCode = settings[0].PassingDocsAccountCode
		//model.PayableDocsAccountCode = settings[0].PayableDocsAccountCode
		//model.ReceivableDocsAccountCode = settings[0].ReceivableDocsAccountCode
		//model.ReceivableAccountCode = settings[0].ReceivableAccountCode
		//model.PayableAccountCode = settings[0].PayableAccountCode
		//model.BankAccountCode = settings[0].BankAccountCode
		//model.CashAccountCode = settings[0].CashAccountCode
		return model, nil
	}

	return nil, nil
}
