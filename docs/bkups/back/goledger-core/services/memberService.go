package services

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/casbin/casbin/v2"
	"goledger/commons"
	"goledger/goledger-api/globals"
	"goledger/goledger-core/error_messages"
	"goledger/goledger-core/models"
	"goledger/helpers"
	"goledger/utils"
	"gorm.io/gorm"
	"net/http"
	"strconv"
	"strings"
)

type MemberService struct {
	DB       *gorm.DB
	enforcer *casbin.CachedEnforcer
}

func NewMemberService(db *gorm.DB) *MemberService {

	return &MemberService{DB: db, enforcer: globals.CasbinEnforcer}
}

// This function reads the member from the input and stores it in the database.
func (memberService *MemberService) Create(model models.Member, tenantId uint64) (*models.Member, error) {

	tx := memberService.DB.Begin()

	enforcer := memberService.enforcer

	var tenant models.Tenant
	err := tx.Model(&models.Tenant{}).Where("tenant_id=?", tenantId).Find(&tenant).Error
	if err != nil {
		tx.Rollback()
		utils.Log("error", err.Error())
		return nil, err
	}

	if tenant.ID == 0 {
		err = errors.New(error_messages.TenantNotfound)
		tx.Rollback()
		utils.Log("error", err.Error())
		return nil, err
	}

	var member models.Member
	err = tx.Unscoped().Model(&models.Member{}).Where("username=?", model.Username).Find(&member).Error
	if err != nil {
		tx.Rollback()
		utils.Log("error", err.Error())
		return nil, err
	}

	if member.ID == 0 {
		member.Username = model.Username
		member.Role = model.Role
		member.DisplayName = model.DisplayName
		if strings.TrimSpace(model.Password) != "" {
			hash, hashErr := utils.HashPassword(model.Password)
			if hashErr != nil {
				tx.Rollback()
				utils.Log("error", hashErr.Error())
				return nil, hashErr
			}
			member.PasswordHash = hash
		}

		err := tx.Model(&models.Member{}).Create(&member).Error
		if err != nil {
			tx.Rollback()
			utils.Log("error", err.Error())
			return nil, err
		}
	} else if member.DeletedAt != nil {

		err = tx.Unscoped().Model(&models.Member{}).Where("id=?", member.ID).Select("DeletedAt").Update("DeletedAt", nil).Error
		if err != nil {
			tx.Rollback()
			utils.Log("error", err.Error())
			return nil, err
		}
	}

	tnMember := models.TenantMember{
		TenantId: tenant.ID,
		MemberId: member.ID,
		Role:     model.Role,
	}
	err = tx.Model(&models.TenantMember{}).Create(&tnMember).Error

	if err != nil {
		tx.Rollback()
		utils.Log("error", err.Error())
		return nil, err
	}

	go updateStore(tenantId, member.Username, "add")
	//if err != nil {
	//	tx.Rollback()
	//	utils.Log("error", err.Error())
	//	return nil, err
	//}

	_, err = enforcer.AddRoleForUserInDomain(member.Username, tnMember.Role, fmt.Sprintf("%d", tenant.TenantId))
	if err != nil {
		tx.Rollback()
		_ = updateStore(tenantId, member.Username, "remove")
		utils.Log("error", err.Error())
		return nil, err
	}

	enforcer.InvalidateCache()
	//_ = enforcer.LoadPolicy()
	tx.Commit()

	return &member, nil
}

func updateStore(tenantId uint64, username string, action string) error {
	storeUrl := utils.GetEnvProperty("STORE_URL", nil)
	storeUsername := utils.GetEnvProperty("ADMIN_USERNAME", nil)
	storePassword := utils.GetEnvProperty("ADMIN_PASSWORD", nil)
	url := fmt.Sprintf("%s/api/Businesses/Members", storeUrl)

	body := map[string]interface{}{
		"tenantId": tenantId,
		"username": username,
		"action":   action,
	}

	requestBody, err := json.Marshal(body)

	client := &http.Client{}
	req, err := http.NewRequest("POST", url, bytes.NewBuffer(requestBody))
	if err != nil {
		return err
	}
	req.SetBasicAuth(storeUsername, storePassword)
	req.Header.Add("Accept", "application/json")
	req.Header.Add("Content-Type", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	if resp.StatusCode != http.StatusOK {
		err = errors.New(resp.Status)
		return err
	}
	return nil
}

func (memberService *MemberService) FindByUsername(username string) *models.Member {
	db := memberService.DB
	member := models.Member{}

	db.Model(&models.Member{}).Where("username=?", username).Find(&member)
	return &member
}

func (memberService *MemberService) FindByUsernameInTenant(username string, tenantId uint64) (*models.Member, error) {
	db := memberService.DB
	query := `
			select m.id as id, m.username as username, m.display_name as display_name, tm.role as role 
			from members m
			join tenant_members tm on tm.member_id = m.id
			join tenants t on t.id = tm.tenant_id
			where t.tenant_id=? and username= ?;`
	var member models.Member
	err := db.Raw(query, tenantId, username).Scan(&member).Error
	if err != nil {
		utils.Log("error", err.Error())
		return nil, err
	} else {
		return &member, nil
	}
}

func (memberService *MemberService) FindWithUsername(username string) *models.Member {
	db := memberService.DB
	member := models.Member{}
	//tenantService := NewTenantService(db)

	//	var tenantMembers []models.TenantMember

	err := db.Model(&models.Member{}).Preload("Tenants").Where("username=?", username).Find(&member).Error
	if err != nil {
		utils.Log("error", err.Error())
		return nil
	}
	//err =db.Model(&models.TenantMember{}).Find(&tenantMembers).Error
	//if err !=nil {
	//	utils.Log("error", err.Error())
	//	return nil
	//}
	//
	//
	//for _, tms := range tenantMembers {
	//	if uint64(tms.MemberId) == member.ID {
	//		 tenant := &models.Tenant{}
	//		err := db.Model(&models.Tenant{}).Where(" id=?", tms.TenantId).Find(&tenant).Error
	//		if err != nil {
	//			utils.Log("error", err.Error())
	//			return  nil
	//		}
	//		//	tenant := tenantService.FindById(uint(tms.TenantId))
	//		if tenant != nil {
	//			member.Tenants = append(member.Tenants, tenant)
	//		}
	//	}
	//}

	return &member
}

// This function finds Members by given id and returns funded Member
func (memberService *MemberService) FindById(id uint) *models.Member {
	db := memberService.DB
	member := models.Member{}
	db.Model(&models.Member{}).Where("id=?", id).Find(&member)
	return &member
}

/**
* remove Member from database by given Member id
* If the Member is deleted, code 1 will be returned. Otherwise, code 0 will be returned
 */
func (memberService *MemberService) DeleteById(id uint, tenantId int, currentUsername string) error {
	tx := memberService.DB.Begin()
	var member models.Member
	err := tx.Model(&models.Member{}).Where("id=?", id).Find(&member).Error
	if err != nil {
		tx.Rollback()
		utils.Log("error", err.Error())
		return err
	}

	if member.ID == 0 {
		err = errors.New(error_messages.MemberNotFound)
		tx.Rollback()
		utils.Log("error", err.Error())
		return err
	}
	if member.Username == currentUsername {
		err = errors.New(error_messages.SelfMemberChangeNotAllowed)
		tx.Rollback()
		utils.Log("error", err.Error())
		return err
	}

	var tenant models.Tenant
	err = tx.Model(&models.Tenant{}).Where("tenant_id=?", tenantId).Find(&tenant).Error
	if err != nil {
		utils.Log("error", err.Error())
		tx.Rollback()
		return err
	}
	if tenant.ID == 0 {
		err = errors.New(error_messages.TenantNotfound)
		utils.Log("error", err.Error())
		tx.Rollback()
		return err
	}
	err = tx.Unscoped().Model(&models.TenantMember{}).Where("member_id=? and tenant_id =?", id, tenant.ID).Delete(models.TenantMember{}).Error
	if err != nil {
		utils.Log("error", err.Error())
		tx.Rollback()
		return err
	}

	go updateStore(uint64(tenant.TenantId), member.Username, "remove")
	//if err != nil {
	//	tx.Rollback()
	//	utils.Log("error", err.Error())
	//	return err
	//}

	enforcer := globals.CasbinEnforcer
	_, err = enforcer.DeleteRolesForUserInDomain(member.Username, fmt.Sprintf("%d", tenant.TenantId))
	if err != nil {
		_ = updateStore(uint64(tenant.TenantId), member.Username, "add")
		utils.Log("error", err.Error())
		tx.Rollback()
		return err
	}
	//enforcer.SavePolicy()
	enforcer.InvalidateCache()
	//_ = enforcer.LoadPolicy()
	tx.Commit()

	return nil
}

// This function returns array of Members
func (memberService *MemberService) FindAll(
	tenantId int,
	page uint,
	perPage uint,
	orderBy *commons.Ordering,
	filters *[]commons.Filtering) (*commons.ResultSet, error) {

	resultSet := &commons.ResultSet{}
	tx := memberService.DB.Begin()
	var tenant models.Tenant
	err := tx.Model(&models.Tenant{}).Where("tenant_id=?", tenantId).Find(&tenant).Error
	if err != nil {
		tx.Rollback()
		return nil, err
	}

	if tenant.ID == 0 {
		tx.Rollback()
		err = errors.New(error_messages.TenantNotfound)
		return nil, err
	}
	var members []models.Member
	err = tx.Model(&tenant).Order("members.username asc").
		Select("members.username as username",
			"tenant_members.role as role",
			"tenant_members.member_id as id",
			"members.display_name as display_name").Association("Members").Find(&members)
	if err != nil {
		tx.Rollback()
		return nil, err
	}
	tx.Commit()
	resultSet.Data = &members

	//params := &helpers.FindAllParams{
	//	//	TenantId: tenantId,
	//	Db:      memberService.DB,
	//	Model:   models.Member{},
	//	OrderBy: orderBy,
	//	Filters: filters,
	//	Page:    page,
	//	PerPage: perPage,
	//}
	//resultSet := helpers.FindAllGeneric(params)

	return resultSet, nil
}

// This function updates the given Member
func (memberService *MemberService) Update(member *models.Member) (*models.Member, error) {
	db := memberService.DB
	membersTbl := utils.GetTableSchema(member.TenantId, tables.Members)
	query := db.Table(membersTbl).Where("id=?", member.ID).Select("*").Updates(&member)
	if query.Error != nil {
		utils.Log("error", query.Error)
		return nil, query.Error
	}
	return member, nil
}

// find member by given id and tenant id and load member's tenants
func (memberService *MemberService) LoadMemberTenants(id uint, tenantId int) *models.Member {
	db := memberService.DB
	member := models.Member{}

	preloads := &[]string{"Tenants"}
	query := helpers.ParsePreLoads(db, preloads, nil)
	err := query.Model(&models.Member{}).Where("id=?", id).Find(&member).Error
	if err != nil {
		utils.Log("error", err.Error())
		return nil
	}

	return &member
}

func (memberService *MemberService) GetTenants(username string, tenantId uint64) []models.Tenant {
	var tenants []models.Tenant
	tenantMembersTbl := utils.GetTableSchema(int64(tenantId), tables.TenantMembers)
	db := memberService.DB
	member := memberService.FindWithUsername(strings.TrimSpace(username))
	query := db.Table("tenants").
		Joins(fmt.Sprintf("join %s t on t.member_id=? AND t.tenant_id=tenants.id", tenantMembersTbl), member.ID)

	query = query.Scan(&tenants)

	return tenants
}

func (memberService *MemberService) AddTenant(username string, tenantId uint64) error {
	db := memberService.DB
	tenantService := NewTenantService(db)
	member := memberService.FindWithUsername(strings.TrimSpace(username))
	tenant := tenantService.FindByTenantId(tenantId)
	if tenant == nil {
		return errors.New(error_messages.TenantNotfound)
	}
	db.Model(&tenant).Association("Members").Append(member)

	return nil
}

func (memberService *MemberService) SetRole(
	username string,
	roleName string,
	tenantId uint64,
	currentUsername string) error {

	roleName = strings.Trim(strings.ToLower(roleName), " ")
	username = strings.Trim(strings.ToLower(username), " ")
	currentUsername = strings.Trim(strings.ToLower(currentUsername), " ")
	if username == currentUsername {
		err := errors.New(error_messages.SelfRoleChangeNotAllowed)
		utils.Log("error", err.Error())
		return err
	}
	tx := memberService.DB.Begin()
	var member models.Member
	err := tx.Model(&models.Member{}).Where("username= ?", username).Find(&member).Error
	if err != nil {
		tx.Rollback()
		utils.Log("error", err.Error())
		return err
	}

	if member.ID == 0 {
		err = errors.New(error_messages.MemberNotFound)
		tx.Rollback()
		utils.Log("error", err.Error())
		return err
	}

	var tenant models.Tenant
	err = tx.Model(&models.Tenant{}).Where("tenant_id= ?", tenantId).Find(&tenant).Error
	if err != nil {
		tx.Rollback()
		utils.Log("error", err.Error())
		return err
	}

	if tenant.ID == 0 {
		err = errors.New(error_messages.TenantNotfound)
		tx.Rollback()
		utils.Log("error", err.Error())
		return err
	}

	var oldRole string
	err = tx.Model(&models.TenantMember{}).Where("member_id =? and tenant_id = ? ", member.ID, tenant.ID).
		Pluck("role", &oldRole).Error
	if err != nil {
		tx.Rollback()
		utils.Log("error", err.Error())
		return err
	}
	var count int64
	err = tx.Model(&models.TenantMember{}).Where("member_id =? and tenant_id = ? ", member.ID, tenant.ID).
		Count(&count).Error
	if err != nil {
		tx.Rollback()
		utils.Log("error", err.Error())
		return err
	}
	if count > 0 {
		err = tx.Model(&models.TenantMember{}).Where("member_id =? and tenant_id = ? ", member.ID, tenant.ID).
			Update("Role", roleName).Error
		if err != nil {
			tx.Rollback()
			utils.Log("error", err.Error())
			return err
		}
	} else {
		err = tx.Model(&models.TenantMember{}).Create(&models.TenantMember{
			Role:     roleName,
			MemberId: member.ID,
			TenantId: tenant.ID,
		}).Error
		if err != nil {
			tx.Rollback()
			utils.Log("error", err.Error())
			return err
		}
	}

	if oldRole != "" {
		_, err = memberService.enforcer.DeleteRoleForUserInDomain(username, oldRole, strconv.FormatUint(tenantId, 10))
		if err != nil {
			tx.Rollback()
			utils.Log("error", err.Error())
			return err
		}
	}

	_, err = memberService.enforcer.AddRoleForUserInDomain(username, roleName, strconv.FormatUint(tenantId, 10))
	if err != nil {
		tx.Rollback()
		utils.Log("error", err.Error())
		return err
	} else {
		//_ = memberService.enforcer.SavePolicy()
		memberService.enforcer.InvalidateCache()
		//	_ = memberService.enforcer.LoadPolicy()
		tx.Commit()
		return nil
	}

}
