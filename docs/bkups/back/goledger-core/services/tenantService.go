package services

import (
	"errors"
	"fmt"
	"goledger/commons"
	"goledger/goledger-api/globals"
	"goledger/goledger-core/database"
	"goledger/goledger-core/dtos"
	"goledger/goledger-core/error_messages"
	"goledger/goledger-core/models"
	"goledger/goledger-core/schemaHelper"
	"goledger/helpers"
	"goledger/queries"
	"goledger/utils"
	"gorm.io/gorm"
	"strings"
)

type TenantService struct {
	DB *gorm.DB
}

func NewTenantService(db *gorm.DB) *TenantService {
	if db == nil {
		dbTmp, err := database.GetConnection()
		if err != nil {
			utils.Log("error", err.Error())
		} else {
			db = dbTmp
		}
	}

	return &TenantService{DB: db}
}

func (t *TenantService) Create(tenant models.Tenant, isDefault bool) (*models.Tenant, error) {

	session := t.DB
	seederService := NewSeederService(session)
	var tenantsCount int64 = 0
	session.Model(&models.Tenant{}).Where("tenant_id=?", tenant.TenantId).Count(&tenantsCount)

	if tenantsCount > 0 {
		return nil, errors.New(fmt.Sprintf("%s|%d", error_messages.TenantIdDuplicatedError, tenant.TenantId))
	}

	q := session.Model(&models.Tenant{}).Save(&tenant)
	if q.Error != nil {
		utils.Log("error", q.Error)
		//session.Rollback()
		return nil, q.Error
	}
	createSchemaQuery := session.Exec(fmt.Sprintf(queries.CreateSchemaQuery, utils.GetSchema(tenant.TenantId)))
	if createSchemaQuery.Error != nil {
		//	session.Rollback()
		return nil, createSchemaQuery.Error
	}

	if tenant.Policies != nil && len(tenant.Policies) > 0 {
		for _, policy := range tenant.Policies {
			seederService.enforcer.AddPolicy(policy.Subject, policy.Domain, policy.Object, policy.Action)
		}
		//seederService.enforcer.SavePolicy()
		seederService.enforcer.InvalidateCache()
	}
	//	_ = seederService.enforcer.LoadPolicy()
	err := InitMigrations(tenant, session)
	if err != nil {
		if err != nil {
			utils.Log("error", err)
			return nil, err
		}
	}

	seederService.TenantId = tenant.TenantId
	if isDefault {
		err, _ := seederService.SeedFromJsonFiles(nil)
		if err != nil {
			utils.Log("error", err)

			return nil, err
		}
	} else {
		err, _ := seederService.SeedFromJsonFiles(&tenant)
		if err != nil {
			utils.Log("error", err)
			return nil, err
		}
	}

	return &tenant, nil
}

func (t *TenantService) FindById(id uint) *models.Tenant {
	tenant := models.Tenant{}
	db := t.DB
	db.Table(tables.Tenants).Where("tenant_id=?", id).Find(&tenant)

	settings := models.Setting{}

	if tenant.TenantId != 0 {
		db.Table(utils.GetTableSchema(tenant.TenantId, tables.Settings)).First(&settings)
		if settings.ID != 0 {
			tenant.Setting = &settings
		}
	}
	return &tenant
}

func (t *TenantService) FindByTenantId(id uint64) *models.Tenant {
	tenant := models.Tenant{}
	q := t.DB
	err := q.Model(&models.Tenant{}).Where("tenant_id=?", id).Find(&tenant).Error
	if err != nil {
		utils.Log("error", err.Error())
		return nil
	}

	return &tenant
}

func (t *TenantService) DeleteById(id uint) (int, error) {
	query := t.DB.Where("id=?", id).Delete(&models.Tenant{})
	if query.Error != nil {
		utils.Log("error", query.Error)
		return 0, query.Error
	}
	return int(query.RowsAffected), nil
}

func (t *TenantService) Update(tenant models.Tenant) (*models.Tenant, error) {
	query := t.DB.Where("id=?", tenant.ID).Model(&models.Tenant{}).Select("*").Updates(&tenant)
	if query.Error != nil {
		utils.Log("error", query.Error)
		return nil, query.Error
	}
	return &tenant, nil
}

func (t *TenantService) GetAuthenticatedUserTenants(username string) []*models.Tenant {
	//	var tenants []models.Tenant
	db := t.DB
	memberService := NewMemberService(db)
	member := memberService.FindWithUsername(strings.TrimSpace(username))
	//if member.ID == 0 {
	//	error := db.Model(&models.Tenant{}).
	//		Joins("join tenant_members t on t.member_id=? AND t.tenant_id=tenants.id", member.ID).
	//		Find(&tenants).Error
	//	if error != nil {
	//		utils.Log("error", error.Error())
	//	}
	//}
	return member.Tenants
}

func (t *TenantService) FindAll(page uint, perPage uint, orderBy *commons.Ordering, filters *[]commons.Filtering) commons.ResultSet {

	params := &helpers.FindAllParams{
		TenantId: 0,
		Model:    &models.Tenant{},
		Db:       t.DB,
		Page:     page,
		PerPage:  perPage,
		OrderBy:  orderBy,
		Filters:  filters,
	}
	resultSet := helpers.FindAllGeneric(params)
	return resultSet
}

func (t *TenantService) GetTenantByIdWithMembers(id uint) (*models.Tenant, error) {
	db := t.DB
	//tenant := models.Tenant{}
	//var members []*models.Member
	//db.Model(&models.Member{}).Joins("LEFT JOIN tenant_members tm on tm.tenant_id=", id).Scan(&members)
	//
	//db.First(&tenant, "id=?", id)
	//
	//tenant.Members = members

	var tenant models.Tenant
	err := db.Model(&models.Tenant{}).Preload("Members").Find(&tenant, id).Error
	if err != nil {
		utils.Log("error", err.Error())
		return nil, err
	}
	return &tenant, nil
}

func (t *TenantService) AddMember(id uint, members dtos.MemberDtoList) error {

	enforcer := globals.CasbinEnforcer
	tenant := t.FindById(id)
	if tenant == nil || tenant.ID == 0 {
		err := errors.New(error_messages.TenantNotfound)
		utils.Log("error", err.Error())
		return err
	}
	tx := t.DB.Begin()
	for _, x := range members {

		var member models.Member
		err := tx.Model(&models.Member{}).Where("username=?", x.Username).Find(&member).Error
		if err != nil {
			tx.Rollback()
			utils.Log("error", err.Error())
			return err
		}

		if member.ID == 0 {
			member.Username = x.Username
			member.Role = x.Role
			member.DisplayName = x.Username

			err := tx.Model(&models.Member{}).Create(&member).Error
			if err != nil {
				tx.Rollback()
				utils.Log("error", err.Error())
				return err
			}
		}

		tnMember := models.TenantMember{
			TenantId: tenant.ID,
			MemberId: member.ID,
			Role:     x.Role,
		}
		err = tx.Model(&models.TenantMember{}).Create(&tnMember).Error
		//err = tx.Model(tenant).Association("Members").Append(&members[i])
		if err != nil {
			tx.Rollback()
			utils.Log("error", err.Error())
			return err
		}

		_, err = enforcer.AddRoleForUserInDomain(member.Username, tnMember.Role, fmt.Sprintf("%d", tenant.TenantId))
		if err != nil {
			tx.Rollback()
			utils.Log("error", err.Error())
			return err
		}

		//enforcer.SavePolicy()
		enforcer.InvalidateCache()
		//_ = enforcer.LoadPolicy()
	}
	tx.Commit()
	return nil
}

func (t *TenantService) RemoveMember(id uint, members dtos.MemberDtoList) error {
	db := t.DB
	memberService := NewMemberService(db)
	enforcer := globals.CasbinEnforcer
	tenant := t.FindById(id)
	if tenant == nil || tenant.ID == 0 {
		err := errors.New(error_messages.TenantNotfound)
		utils.Log("error", err.Error())
		return err
	}
	for _, x := range members {

		member := memberService.FindByUsername(x.Username)
		if member != nil {
			err := db.Model(&tenant).Association("Members").Delete(member)
			if err != nil {
				utils.Log("error", err.Error())
				return err
			}

			_, err = enforcer.DeleteRolesForUserInDomain(member.Username, fmt.Sprintf("%d", tenant.TenantId))
			if err != nil {

				utils.Log("error", err.Error())
				return err
			}
			//enforcer.SavePolicy()
			enforcer.InvalidateCache()
			//	_ = enforcer.LoadPolicy()
		}
	}
	return nil
}

func (t *TenantService) GetSettings(tenantId int) *models.Setting {
	setting := models.Setting{}
	t.DB.First(&setting, "tenant_id=?", tenantId)
	return &setting
}

func (t *TenantService) SetHash(tenant *models.Tenant) (*models.Tenant, error) {
	//tenant.Hash = utils.ComputeMD5(tenant.ID, tenant.Name, tenant.CreatedAt.String())
	return t.Update(*tenant)
}

func (t *TenantService) FindByHash(hash string) *models.Tenant {
	tenant := models.Tenant{}
	hash = strings.TrimSpace(hash)
	err := t.DB.Model(&models.Tenant{}).Where("hash=?", hash).Find(&tenant).Error
	if err != nil {
		utils.Log("error", err.Error())
		return nil
	}
	return &tenant
}

func (t *TenantService) RenewPlan(model *dtos.RenewTenantPlanDto) error {
	tenant := t.FindByTenantId(model.TenantId)
	if tenant == nil {
		err := errors.New(error_messages.TenantNotfound)
		utils.Log("error", err.Error())
		return err
	}

	tx := schemaHelper.Start(t.DB, tenant.TenantId)
	//	now := time.Now()
	//	model.ExpireDate = &now
	err := tx.Model(&models.Setting{}).Where("id > 0").Updates(map[string]interface{}{
		"ExpireDate":      model.ExpireDate,
		"PlanName":        model.PlanName,
		"PlanId":          model.PlanId,
		"MaxJournalLimit": model.MaxJournalLimit,
	}).Error
	if err != nil {
		schemaHelper.Rollback(tx)
		utils.Log("error", err.Error())
		return err
	}
	schemaHelper.Commit(tx)
	return nil
}
