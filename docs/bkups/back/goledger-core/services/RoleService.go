package services

import (
	"errors"
	"fmt"
	"github.com/casbin/casbin/v2"
	"goledger/commons"
	"goledger/goledger-api/globals"
	"goledger/goledger-core/error_messages"
	"goledger/goledger-core/models"
	"goledger/goledger-core/schemaHelper"
	"goledger/helpers"
	"goledger/utils"
	"gorm.io/gorm"
	"strings"
)

type RoleService struct {
	DB       *gorm.DB
	enforcer *casbin.CachedEnforcer
}

func NewRoleService(db *gorm.DB) *RoleService {

	return &RoleService{DB: db, enforcer: globals.CasbinEnforcer}
}

func (s *RoleService) Create(model *models.Role, tenantId int64) (*models.Role, error) {

	model.Key = strings.Trim(strings.ToLower(model.Key), " ")

	err := model.IsValid()
	if err != nil {
		utils.Log("error", err.Error())
		return nil, err
	}

	tx := schemaHelper.Start(s.DB, tenantId)
	err = tx.Model(&models.Role{}).Create(&model).Error
	// check response .
	if err != nil {
		utils.Log("error", err.Error())
		schemaHelper.Rollback(tx)
		return nil, err
	}
	schemaHelper.Commit(tx)
	return model, err
}

func (s *RoleService) FindById(id uint, tenantId int) (*models.Role, error) {
	tx := schemaHelper.Start(s.DB, int64(tenantId))
	role := models.Role{}
	err := tx.Where("id=?", id).Find(&role).Error
	if err != nil {
		utils.Log("error", err.Error())
		schemaHelper.Rollback(tx)
		return nil, err
	}
	schemaHelper.Commit(tx)
	return &role, nil
}

func (s *RoleService) FindByKey(key string, tenantId int) (*models.Role, error) {
	tx := schemaHelper.Start(s.DB, int64(tenantId))
	role := models.Role{}
	key = strings.Trim(strings.ToLower(key), " ")
	err := tx.Where("key=?", key).Find(&role).Error
	if err != nil {
		utils.Log("error", err.Error())
		schemaHelper.Rollback(tx)
		return nil, err
	}
	schemaHelper.Commit(tx)
	return &role, nil
}

func (s *RoleService) DeleteById(id uint, tenantId int, currentRole string) error {
	currentRole = strings.Trim(strings.ToLower(currentRole), " ")
	tx := schemaHelper.Start(s.DB, int64(tenantId))
	var role models.Role
	err := tx.Model(&models.Role{}).Where("id=?", id).Find(&role).Error
	if err != nil {
		utils.Log("error", err.Error())
		schemaHelper.Rollback(tx)
		return err
	}

	if role.ID == 0 {
		err = errors.New(error_messages.RoleNotfound)
		utils.Log("error", err.Error())
		schemaHelper.Rollback(tx)
		return err
	}

	if currentRole == role.Key {
		err = errors.New(error_messages.SelfRoleChangeNotAllowed)
		utils.Log("error", err.Error())
		schemaHelper.Rollback(tx)
		return err
	}

	policies := s.enforcer.GetFilteredPolicy(0, role.Key, fmt.Sprintf("%d", tenantId))
	if policies != nil && len(policies) > 0 {
		s.enforcer.RemovePolicies(policies)
		//	s.enforcer.SavePolicy()
		s.enforcer.InvalidateCache()
	}
	//_ = s.enforcer.LoadPolicy()
	err = tx.Where("id=?", id).Delete(models.Role{}).Error
	if err != nil {
		utils.Log("error", err.Error())
		schemaHelper.Rollback(tx)
		return err
	}
	schemaHelper.Commit(tx)
	return nil
}

func (s *RoleService) FindAll(tenantId int, page uint, perPage uint, orderBy *commons.Ordering, filters *[]commons.Filtering) commons.ResultSet {
	params := &helpers.FindAllParams{
		Db:       s.DB,
		TenantId: tenantId,
		Model:    models.Role{},
		OrderBy:  orderBy,
		Filters:  filters,
		Page:     page,
		PerPage:  perPage,
	}
	resultSet := helpers.FindAllGeneric(params)
	return resultSet
}

// update the given Transaction
func (s *RoleService) Update(model *models.Role, tenantId int64) (*models.Role, error) {

	model.Key = strings.Trim(strings.ToLower(model.Key), " ")
	err := model.IsValid()
	if err != nil {
		utils.Log("error", err.Error())
		return nil, err
	}
	tx := schemaHelper.Start(s.DB, tenantId)
	var role models.Role
	err = tx.Model(&models.Role{}).Where("id=?", model.ID).Find(&role).Error
	if err != nil {
		utils.Log("error", err.Error())
		schemaHelper.Rollback(tx)
		return nil, err
	}
	if model.Key != role.Key {
		policies := s.enforcer.GetFilteredPolicy(0, role.Key, fmt.Sprintf("%d", tenantId))
		if policies != nil && len(policies) > 0 {
			s.enforcer.RemovePolicies(policies)
			for _, row := range policies {
				row[0] = role.Key
				s.enforcer.AddPolicy(row)
			}
			//s.enforcer.SavePolicy()
			s.enforcer.InvalidateCache()
		}
	}
	//_ = s.enforcer.LoadPolicy()
	err = tx.Model(&models.Role{}).Where("id=?", role.ID).Select("*").Updates(&model).Error
	if err != nil {
		utils.Log("error", err.Error())
		schemaHelper.Rollback(tx)
		return nil, err
	}
	schemaHelper.Commit(tx)
	return model, nil
}
