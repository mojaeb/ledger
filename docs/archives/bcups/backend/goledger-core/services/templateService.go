package services

import (
	"fmt"
	"goledger/commons"
	"goledger/goledger-core/database"
	"goledger/goledger-core/models"
	"goledger/helpers"
	"goledger/utils"
	"gorm.io/gorm"
	"gorm.io/gorm/schema"
)

type TemplateService struct {
	DB *gorm.DB
}

func NewTemplateService(db *gorm.DB) *TemplateService {
	if db == nil {
		dbTmp, err := database.GetConnection()
		if err != nil {
			utils.Log("error", err.Error())
		} else {
			db = dbTmp
		}

	}
	return &TemplateService{DB: db}
}

// store Template in database
func (service *TemplateService) Create(template models.Template) (*models.Template, error) {
	db := service.DB
	db.NamingStrategy = &schema.NamingStrategy{TablePrefix: utils.GetSchemaPrefix(template.TenantId)}
	accountService := NewAccountService(service.DB)

	for x := range template.Keys {
		template.Keys[x].TenantId = template.TenantId
		if template.Keys[x].AccountCode != 0 {
			ac := accountService.FindByCode(template.Keys[x].AccountCode, uint64(template.TenantId))
			if ac != nil {
				template.Keys[x].AccountID = ac.ID
			}
		}
	}

	for x := range template.Params {
		template.Params[x].TenantId = template.TenantId
	}

	query := db.Save(&template)
	// check query has a error .
	if query.Error != nil {
		utils.Log("error", query.Error.Error())
		return nil, query.Error
	}

	return &template, nil
}

// This function finds TemplateDatas by given id and returns funded Template
func (service *TemplateService) FindById(id uint, tenantId int) *models.Template {
	db := service.DB
	templateKeysTbl := utils.GetTableSchema(int64(tenantId), tables.TemplateKeys)
	templateParamsTbl := utils.GetTableSchema(int64(tenantId), tables.TemplateParameters)
	templatesTbl := utils.GetTableSchema(int64(tenantId), tables.Templates)
	template := models.Template{}

	db.Table(templatesTbl).Where("id=?", id).Find(&template)

	var keys []models.TemplateKey
	var params []models.TemplateParameter

	db.Table(templateParamsTbl).Where(" template_id=?", template.ID).Find(&params)
	db.Table(templateKeysTbl).Where("template_id=?", template.ID).Find(&keys)

	template.Keys = keys
	template.Params = params

	return &template
}

// This function finds TemplateDatas by given name and returns funded Template
func (service *TemplateService) FindByName(name string, tenantId int) *models.Template {
	db := service.DB
	templatesTbl := utils.GetTableSchema(int64(tenantId), tables.Templates)
	template := models.Template{}
	accountService := NewAccountService(db)
	templateKeysTbl := utils.GetTableSchema(int64(tenantId), tables.TemplateKeys)
	templateParamsTbl := utils.GetTableSchema(int64(tenantId), tables.TemplateParameters)

	db.Table(templatesTbl).Where("name=?", name).Find(&template)

	var keys []models.TemplateKey
	var params []models.TemplateParameter

	db.Table(templateParamsTbl).Where(" template_id=?", template.ID).Find(&params)
	db.Table(templateKeysTbl).Where(" template_id=?", template.ID).Find(&keys)

	for x := range keys {
		if keys[x].AccountID != 0 {
			ac := accountService.FindById(keys[x].AccountID, tenantId)
			if ac != nil {
				keys[x].Account = ac
			}
		}
	}

	template.Keys = keys
	template.Params = params
	return &template
}

/**
* remove Template from database by given Template id
* If the Template is deleted, code 1 will be returned. Otherwise, code 0 will be returned
 */
func (service *TemplateService) DeleteById(id uint, tenantId int) int {
	tx := service.DB.Begin()
	templatesTbl := utils.GetTableSchema(int64(tenantId), tables.Templates)
	templateKesTbl := utils.GetTableSchema(int64(tenantId), tables.TemplateKeys)
	templateParamsTbl := utils.GetTableSchema(int64(tenantId), tables.TemplateParameters)
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			return
		}
	}()

	tmKeyRemove := tx.Table(templateKesTbl).Where("template_id =? ", id).Delete(&models.TemplateKey{})

	if tmKeyRemove.Error != nil {
		tx.Rollback()
		return 0
	}

	tmParamRemove := tx.Table(templateParamsTbl).Where("template_id =?", id).Delete(&models.TemplateParameter{})

	if tmParamRemove.Error != nil {
		tx.Rollback()
		return 0
	}

	rmQuery := tx.Table(templatesTbl).Where("id=? ", id).Delete(models.Template{}).Commit()

	return int(rmQuery.RowsAffected)
}

// This function returns array of TemplateDatas
func (service *TemplateService) FindAll(tenantId int, page uint, perPage uint, orderBy *commons.Ordering, filters *[]commons.Filtering) commons.ResultSet {

	params := &helpers.FindAllParams{
		TenantId: tenantId,
		Model:    &models.Template{},
		Schema:   utils.GetSchemaPrefix(int64(tenantId)),
		Db:       service.DB,
		Page:     page,
		PerPage:  perPage,
		OrderBy:  orderBy,
		Filters:  filters,
		PreLoads: &[]string{"Keys", "Params"},
	}
	resultSet := helpers.FindAllGeneric(params)
	return resultSet
}

// update the given Template model
func (service *TemplateService) Update(template *models.Template) (*models.Template, error) {
	db := service.DB

	fmt.Print(template.ID)
	templatesTbl := utils.GetTableSchema(template.TenantId, tables.Templates)
	templateKesTbl := utils.GetTableSchema(template.TenantId, tables.TemplateKeys)
	templateParamsTbl := utils.GetTableSchema(template.TenantId, tables.TemplateParameters)
	tx := db.Begin()

	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			return
		}
	}()

	tmKeyRemove := tx.Table(templateKesTbl).Where("template_id =?", template.ID).Delete(&models.TemplateKey{})

	if tmKeyRemove.Error != nil {
		tx.Rollback()
		return nil, tmKeyRemove.Error
	}

	tmParamRemove := tx.Table(templateParamsTbl).Where("template_id =?", template.ID).Delete(&models.TemplateParameter{})

	if tmParamRemove.Error != nil {
		tx.Rollback()
		return nil, tmParamRemove.Error
	}
	accountService := NewAccountService(db)

	for x := range template.Keys {
		template.Keys[x].TenantId = template.TenantId
		if template.Keys[x].AccountCode != 0 {
			ac := accountService.FindByCode(template.Keys[x].AccountCode, uint64(template.TenantId))
			if ac != nil {
				template.Keys[x].AccountID = ac.ID
			}

		}
		template.Keys[x].TemplateID = uint(template.ID)
		q := tx.Table(templateKesTbl).Save(&template.Keys[x])
		if q.Error != nil {
			tx.Rollback()
			return nil, q.Error
		}
	}

	for x := range template.Params {
		template.Params[x].TenantId = template.TenantId

		q := tx.Table(templateParamsTbl).Save(&template.Params[x])
		template.Params[x].TemplateID = uint(template.ID)
		if q.Error != nil {
			tx.Rollback()
			return nil, q.Error
		}

	}

	for x := range template.Params {
		template.Params[x].TenantId = template.TenantId
	}

	tempKeys := template.Keys
	tempParams := template.Params
	template.Keys = nil
	template.Params = nil

	query := tx.Table(templatesTbl).Where("id=?", template.ID).Select("*").Updates(&template)

	if query.Error != nil {
		tx.Rollback()
		return nil, query.Error
	}

	query = tx.Commit()

	template.Keys = tempKeys
	template.Params = tempParams
	return template, nil
}
