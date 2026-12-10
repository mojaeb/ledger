package services

import (
	"fmt"
	"github.com/pkg/errors"
	"goledger/commons"
	"goledger/config"
	"goledger/goledger-core/database"
	"goledger/goledger-core/dtos"
	"goledger/goledger-core/enums"
	"goledger/goledger-core/error_messages"
	"goledger/goledger-core/models"
	"goledger/goledger-core/schemaHelper"
	"goledger/helpers"
	"goledger/utils"
	"gopkg.in/jeevatkm/go-model.v1"
	"gorm.io/gorm"
	"gorm.io/gorm/schema"
	"strconv"
)

type AccountService struct {
	DB *gorm.DB
}

func NewAccountService(db *gorm.DB) *AccountService {

	if db == nil {
		dbTmp, err := database.GetConnection()
		if err != nil {
			utils.Log("error", err.Error())
		} else {
			db = dbTmp

		}
	}
	return &AccountService{DB: db}
}

// This function reads the Account model from the input and stores it in the database.
func (accountService *AccountService) Create(account models.Account, codeStr string, tenantId int64) (*models.Account, error) {
	//db := accountService.DB

	tx := schemaHelper.Start(accountService.DB, tenantId)
	//	accountsTbl := utils.GetTableSchema(tenantId, tables.Accounts)
	//	transactionsTbl := utils.GetTableSchema(tenantId, tables.Transactions)
	//	accountGroupsTbl := utils.GetTableSchema(tenantId, tables.AccountGroups)

	account.HasChildren = false
	accountGroup := models.AccountGroup{}
	err := tx.Model(&models.AccountGroup{}).Where("id=?", account.GroupID).Find(&accountGroup).Error
	if err != nil {
		schemaHelper.Rollback(tx)
		return nil, err
	}
	accountGroupCode := accountGroup.Code

	account.Nature = accountGroup.Nature

	code, err := utils.ConcatStringsToInt(accountGroupCode, codeStr)
	if err != nil {
		schemaHelper.Rollback(tx)
		return nil, err
	}

	if accountGroup.ID == 0 {
		schemaHelper.Rollback(tx)
		return nil, errors.New(error_messages.AccountGroupNotFound)
	}

	account.Status = enums.AccountStatuses().ACTIVE
	var parent *models.Account
	if account.ParentID > 0 {
		var parentId = account.ParentID
		parent = accountService.FindById(parentId, int(tenantId))
		if parent != nil && parent.ID != 0 {
			parentCode := parent.Code
			fullCode, fullCodeErr := utils.ConcatStringsToInt(parentCode, codeStr)
			if fullCodeErr != nil {
				schemaHelper.Rollback(tx)
				return nil, err
			}

			account.Code = fullCode
			var journalCounts int64 = 0
			// Check if the account has a journal
			err = tx.Model(&models.Transaction{}).Where("default_account_id=?", parentId).Count(&journalCounts).Error
			if err != nil {
				schemaHelper.Rollback(tx)
				return nil, err
			}
			// If the parent has a journal, it is not allowed to produce the child .
			if journalCounts > 0 {
				schemaHelper.Rollback(tx)
				return nil, errors.New(error_messages.AccountHasJournal)
			}

			//	parent.HasChildren = true
			err = tx.Model(&models.Account{}).Where("id=?", parent.ID).Select("HasChildren").Updates(&models.Account{
				HasChildren: true,
			}).Error
			if err != nil {
				schemaHelper.Rollback(tx)
				return nil, err
			}

			if account.Type == "" {
				account.Type = parent.Type
			}
			if account.Nature == "" {
				account.Nature = parent.Nature
			}
			if account.GroupID == 0 {
				account.GroupID = parent.GroupID
			}

			account.IsRoot = false
			account.Level = parent.Level + 1

			account.HasChildren = false
			ancestors := make([]int64, 0)
			if parent.Ancestors != nil {
				for i := 0; i < len(parent.Ancestors); i++ {
					ancestors = append(ancestors, parent.Ancestors[i])
				}
				account.Ancestors = ancestors
			} else {
				ancestors = append(ancestors, int64(parent.ID))
				account.Ancestors = ancestors
			}
		} else {
			schemaHelper.Rollback(tx)
			return nil, errors.New(error_messages.ParentNotFound)
		}
	} else {
		account.IsRoot = true

		account.Code = code
		account.Level = 1
		groupId := account.GroupID
		err = tx.Model(&models.AccountGroup{}).Where("id=?", groupId).Find(&accountGroup).Error
		if err != nil {
			schemaHelper.Rollback(tx)
			return nil, err
		}
		if accountGroup.ID != 0 {
			if account.Type == "" {
				account.Type = accountGroup.Type
			}
			if account.Nature == "" {
				account.Nature = accountGroup.Nature
			}
		}
	}

	err = tx.Model(&models.Account{}).Create(&account).Error
	if err != nil {
		schemaHelper.Rollback(tx)
		utils.Log("error", err.Error())
		return nil, err
	} else {
		schemaHelper.Commit(tx)
	}

	return &account, nil
}

func (accountService *AccountService) LoadWithoutRelations(id uint, tenantId int) *models.Account {
	db := accountService.DB
	account := models.Account{}
	accountsTbl := utils.GetTableSchema(int64(tenantId), tables.Accounts)
	db.Table(accountsTbl).Where("id=?", id, tenantId).Find(&account)

	return &account
}

// This function finds Account by given id and returns funded Account
func (accountService *AccountService) FindById(id uint64, tenantId int) *models.Account {

	tx := schemaHelper.Start(accountService.DB, int64(tenantId))
	//
	//accountsTbl := utils.GetTableSchema(int64(tenantId), tables.Accounts)
	//accountGroupsTbl := utils.GetTableSchema(int64(tenantId), tables.AccountGroups)
	//db := accountService.DB
	account := models.Account{}

	//query := db.Table(accountsTbl).Where("id=?", id)
	//
	//query = query.Table(accountsTbl).Find(&account)
	//if account.ParentID != 0 {
	//	parent := models.Account{}
	//	db.Table(accountsTbl).First(&parent, "id=?", account.ParentID)
	//	account.Parent = &parent
	//}
	//
	//if account.GroupID != 0 {
	//	ag := models.AccountGroup{}
	//	db.Table(accountGroupsTbl).First(&ag, "id=?", account.GroupID)
	//	account.Group = &ag
	//}

	err := tx.Model(&models.Account{}).Preload("Parent").Preload("Group").
		Where("id=?", id).Find(&account).Error

	if err != nil {
		schemaHelper.Rollback(tx)
		utils.Log("error", err.Error())
	}

	schemaHelper.Commit(tx)

	return &account

}

/**
* remove Account from database by given Account id
* If the Account is deleted, code 1 will be returned. Otherwise, code 0 will be returned
 */
func (accountService *AccountService) DeleteById(id uint64, tenantId int) error {

	account := accountService.FindById(id, tenantId)

	tx := schemaHelper.Start(accountService.DB, int64(tenantId))

	if account != nil && account.ID != 0 {

		var journalCounts int64 = 0
		// Check if the account has a journal.
		err := tx.Model(&models.Transaction{}).Where("default_account_id=?", account.ID).Count(&journalCounts).Error
		if err != nil {
			schemaHelper.Rollback(tx)
			utils.Log("error", err.Error())
			return err
		}

		// If the account has a journal. It should not be deleted
		if journalCounts > 0 {

			err = errors.New(error_messages.AccountHasJournal)
			schemaHelper.Rollback(tx)
			utils.Log("error", err.Error())
			return err

		} else {

			if account.HasChildren {
				err = errors.New(error_messages.AccountHasChildren)
				schemaHelper.Rollback(tx)
				utils.Log("error", err.Error())
				return err
			}

			if account.IsDefault == true {
				err = errors.New(error_messages.DefaultAccountDeleteNotAllowed)
				schemaHelper.Rollback(tx)
				utils.Log("error", err.Error())
				return err
			}

			query := tx.Model(&models.Account{}).Where("id=?", id).Delete(models.Account{})
			if query.Error == nil {
				if account.ParentID != 0 {
					parent := accountService.FindById(account.ParentID, tenantId)
					if parent != nil {

						var parentChildrenCounts int64 = 0
						// get account's parent children counts
						err = tx.Model(&models.Account{}).Where("parent_id=?", parent.ID).Count(&parentChildrenCounts).Error
						if err != nil {
							schemaHelper.Rollback(tx)
							utils.Log("error", err.Error())
							return err
						}
						// if the parent has no other children so the field hasChildren should be set to false for parent account.
						if parentChildrenCounts <= 0 {

							err = tx.Model(&models.Account{}).Where("id=? ", parent.ID).Select("HasChildren").Updates(&models.Account{HasChildren: false}).Error
							if err != nil {
								schemaHelper.Rollback(tx)
								utils.Log("error", err.Error())
								return err
							}
						}
					}
				}
			} else {
				schemaHelper.Rollback(tx)
				utils.Log("error", err.Error())
				return err
			}
			schemaHelper.Commit(tx)
			return nil
		}
	} else {
		err := errors.New(error_messages.AccountNotFound)
		schemaHelper.Rollback(tx)
		utils.Log("error", err.Error())
		return err
	}
}

// This function returns array of Accounts
func (accountService *AccountService) FindAll(tenantId int, page uint, perPage uint, orderBy *commons.Ordering, filters *[]commons.Filtering, or bool) commons.ResultSet {
	fmt.Println("inside accounts service find all")
	schemaPrefix := utils.GetSchemaPrefix(int64(tenantId))
	params := &helpers.FindAllParams{
		TenantId:       tenantId,
		Schema:         schemaPrefix,
		Db:             accountService.DB,
		Model:          models.Account{},
		OrderBy:        orderBy,
		Filters:        filters,
		Page:           page,
		PerPage:        perPage,
		UseOrCondition: or,
		PreLoads:       &[]string{"Parent", "Group"},
		Selects:        &[]string{"id", "code", "name", "description", "is_root", "level", "has_children", "group_id", "parent_id", "type"},
	}
	resultSet := helpers.FindAllGeneric(params)
	return resultSet
}

// This function updates the given Account
func (accountService *AccountService) Update(account *models.Account, codeStr string, tenantId int64) (*models.Account, error) {
	db := accountService.DB
	transactionsTbl := utils.GetTableSchema(tenantId, tables.Transactions)

	accountsTbl := utils.GetTableSchema(tenantId, tables.Accounts)

	accountGroup := NewAccountGroupService(db).FindById(account.GroupID, int(tenantId))

	if accountGroup.ID == 0 {
		return nil, errors.New(error_messages.AccountGroupNotFound)
	}

	code, err := utils.ConcatStringsToInt(accountGroup.Code, codeStr)
	if err != nil {
		fmt.Println("error in concat group code with code")
		return nil, err
	}

	account.Nature = accountGroup.Nature

	if account.ParentID == 0 {
		account.Code = code
	}

	// check if account has a parent
	if account.ParentID != 0 {

		var mainParentId uint64 = 0
		// get account parent id from database
		err = db.Table(accountsTbl).Select("parent_id").Row().Scan(&mainParentId)
		if err != nil {
			return nil, err
		}

		parent := accountService.FindById(account.ParentID, int(tenantId))
		// Check if the parent of the account wants to be change .
		if account.ParentID != mainParentId {
			if parent != nil && parent.ID != 0 {

				fullCode, fullCodeErr := utils.ConcatStringsToInt(parent.Code, codeStr)
				if fullCodeErr != nil {
					fmt.Println("error in concat parent code with code")
					return nil, fullCodeErr
				}

				if len(codeStr) != config.AccountCodeLength {
					return nil, errors.New(fmt.Sprintf("account's code length is not equal to {%d} .", config.AccountCodeLength))
				}
				account.Code = fullCode

				var journalCounts int64 = 0
				// Check if the parent has a journal .
				db.Table(transactionsTbl).Where("default_account_id=?", parent.ID).Count(&journalCounts)

				// If the parent has a journal, it is not allowed to produce the child .
				if journalCounts > 0 {
					return nil, nil
				}

				//parent.HasChildren = true
				db.Table(accountsTbl).Where("id=?", parent.ID).Select("HasChildren").Updates(&models.Account{HasChildren: true})

				if account.Type == "" {
					account.Type = parent.Type
				}
				if account.Nature == "" {
					account.Nature = parent.Nature
				}
				if account.GroupID == 0 {
					account.GroupID = parent.GroupID
				}

				account.IsRoot = false
				account.Level = parent.Level + 1
				//account.Code = fmt.Sprintf("%s:%s", parent.Code, account.Code)
				account.HasChildren = false
				ancestors := make([]int64, 0)
				if parent.Ancestors != nil {
					for i := 0; i < len(parent.Ancestors); i++ {
						ancestors = append(ancestors, parent.Ancestors[i])
					}
					account.Ancestors = ancestors
				} else {
					ancestors = append(ancestors, int64(parent.ID))
					account.Ancestors = ancestors
				}
			} else {
				return nil, errors.New(error_messages.ParentNotFound)
			}
		} else {
			acCode, err := utils.ConcatStringsToInt(parent.Code, codeStr)
			if err != nil {
				return nil, err
			}
			//parent.HasChildren = true
			db.Table(accountsTbl).Where("id=?", parent.ID).Select("HasChildren").Updates(&models.Account{HasChildren: true})
			if len(codeStr) != config.AccountCodeLength {
				return nil, errors.New(fmt.Sprintf("account's code length is not equal to {%d} .", config.AccountCodeLength))
			}
			account.Code = acCode
		}

	}

	//account.Category = nil
	//account.Parent = nil

	query := db.Table(accountsTbl).Updates(&account).Updates(
		// Updating the Boolean fields. This method can update boolean fields in gorm .
		map[string]interface{}{
			"is_root":      account.IsRoot,
			"has_children": account.HasChildren,
		},
	)
	if query.Error != nil {
		return nil, query.Error
	}
	return account, nil
}

func (accountService *AccountService) AddExtraAccountType(accountId uint64, tenantId int, extraAccountTypeIds []uint64) error {
	db := accountService.DB
	relationTbl := utils.GetTableSchema(int64(tenantId), tables.ExtraAccountTypesAccountsRelations)

	extraAccountTypeService := NewExtraAccountTypeService(db)

	for _, x := range extraAccountTypeIds {
		extraAccountType, err := extraAccountTypeService.FindById(uint(x), tenantId)
		if err != nil {
			utils.Log("error", err.Error())
			return err
		}
		if extraAccountType.ID != 0 {
			relation := models.ExtraAccountTypesAccounts{
				ExtraAccountTypeId: int64(x),
				AccountId:          int64(accountId),
			}
			err := db.Table(relationTbl).Save(&relation).Error
			if err != nil {
				return err
			}

		}
	}

	return nil
}

func (accountService *AccountService) RemoveExtraAccountType(accountId uint64, tenantId int, extraAccountTypeIds []uint64) error {
	db := accountService.DB
	account := accountService.FindById(accountId, tenantId)
	extraAccountTypeService := NewExtraAccountTypeService(db)
	for x := range extraAccountTypeIds {
		extraAccountType, err := extraAccountTypeService.FindById(uint(extraAccountTypeIds[x]), tenantId)
		if err != nil {
			utils.Log("error", err.Error())
			return err
		}
		if extraAccountType.ID != 0 {
			err = db.Model(&account).Association("ExtraAccountsTypes").Delete(extraAccountType)
			if err != nil {
				utils.Log("error", err.Error())
				return err
			}
		}
	}

	return nil
}

type extraAccountIdPool struct {
	ExtraAccountTypeId uint64 `json:"extra_account_type_id"`
}

func (accountService *AccountService) UpdateExtraAccountType(accountId uint64, tenantId int, extraAccountTypeIds []uint64) []error {

	db := schemaHelper.Start(accountService.DB, int64(tenantId))
	account := accountService.FindById(accountId, tenantId)
	hasError := false
	extraAccountTypeService := NewExtraAccountTypeService(accountService.DB)

	var errorsList []error

	allExtraAccountTypeIds := make([]extraAccountIdPool, 0)

	err := db.Debug().Table("extra_account_types_accounts").Select("extra_account_type_id").Where("account_id=?", accountId).Find(&allExtraAccountTypeIds).Error
	if err != nil {
		schemaHelper.Rollback(db)
		errorsList = append(errorsList, err)

		return errorsList
	}

	var extraAccountTypes []models.ExtraAccountType

	///var accountRelatedExtraAccountTypeIds []int

	for x := range allExtraAccountTypeIds {
		relationCount := int64(0)
		requestContainsId := false

		query := db.Table("transactions t").Select("default_account_id,extra_account_id")
		query = query.Joins("join extra_accounts ex on t.extra_account_id = ex.id")
		query = query.Joins("join extra_account_types_accounts ty on ex.extra_account_type_id = ty.extra_account_type_id and t.default_account_id=ty.account_id")
		query = query.Joins("join accounts a on a.id=t.default_account_id")
		query = query.Where(" a.id=? and ty.extra_account_type_id =? ", accountId, allExtraAccountTypeIds[x].ExtraAccountTypeId)
		query = query.Count(&relationCount)
		if query.Error != nil {
			schemaHelper.Rollback(db)
			errorsList = append(errorsList, query.Error)
			return errorsList
		}
		if relationCount > 0 {
			id := allExtraAccountTypeIds[x].ExtraAccountTypeId
			for j := range extraAccountTypeIds {
				if extraAccountTypeIds[j] == id {
					requestContainsId = true
				}
			}

			if requestContainsId == false {
				accountType, _ := extraAccountTypeService.FindById(uint(id), tenantId)
				msg := fmt.Sprintf("%s|%s", error_messages.ExtraAccountGroupHasRelation, accountType.Name)
				errorsList = append(errorsList, errors.New(msg))
				hasError = true
			}
		}
	}

	for _, requestId := range extraAccountTypeIds {

		extraAccountType, err := extraAccountTypeService.FindById(uint(requestId), tenantId)
		if err != nil {
			utils.Log("error", err.Error())
			errorsList = append(errorsList, err)
			schemaHelper.Rollback(db)
			return errorsList
		}
		if extraAccountType.ID != 0 {
			extraAccountTypes = append(extraAccountTypes, *extraAccountType)
		}
	}

	if hasError {
		schemaHelper.Rollback(db)
		return errorsList
	}

	err = db.Model(&account).Association("ExtraAccountsTypes").Replace(extraAccountTypes)
	if err != nil {
		utils.Log("error", err.Error())
		errorsList = append(errorsList, err)
		schemaHelper.Rollback(db)
		return errorsList
	}

	schemaHelper.Commit(db)

	return nil

	//
	//db := accountService.DB
	//account := accountService.FindById(accountId, tenantId)
	//hasError := false
	//extraAccountTypeService := NewExtraAccountTypeService(db)
	//
	//transactionsTbl := utils.GetTableSchema(int64(tenantId), tables.Transactions)
	//relationTbl := utils.GetTableSchema(int64(tenantId), tables.ExtraAccountTypesAccountsRelations)
	//extraAccountsTbl := utils.GetTableSchema(int64(tenantId), tables.ExtraAccounts)
	//accountsTbl := utils.GetTableSchema(int64(tenantId), tables.Accounts)
	//
	//var errorsList []error
	//
	//allExtraAccountTypeIds := make([]extraAccountIdPool, 0)
	//
	//db.Table(relationTbl).Select("extra_account_type_id").Where("account_id=?", accountId).Find(&allExtraAccountTypeIds)
	//
	//var extraAccountTypes []models.ExtraAccountType
	//
	/////var accountRelatedExtraAccountTypeIds []int
	//
	//for x := range allExtraAccountTypeIds {
	//	var relationCount int64 = 0
	//	requestContainsId := false
	//
	//	query := db.Table(fmt.Sprintf("%s t", transactionsTbl)).Select("default_account_id,extra_account_id")
	//	query = query.Joins(fmt.Sprintf("join %s ex on t.extra_account_id = ex.id", extraAccountsTbl))
	//	query = query.Joins(fmt.Sprintf("join %s ty on ex.extra_account_type_id = ty.extra_account_type_id and t.default_account_id=ty.account_id", relationTbl))
	//	query = query.Joins(fmt.Sprintf("join %s a on a.id=t.default_account_id", accountsTbl))
	//	query = query.Where(" a.id=? and ty.extra_account_type_id =?", accountId, allExtraAccountTypeIds[x].ExtraAccountTypeId)
	//	query = query.Count(&relationCount)
	//	if relationCount > 0 {
	//		id := allExtraAccountTypeIds[x].ExtraAccountTypeId
	//		for j := range extraAccountTypeIds {
	//			if extraAccountTypeIds[j] == id {
	//				requestContainsId = true
	//			}
	//		}
	//
	//		if requestContainsId == false {
	//			accountType, _ := extraAccountTypeService.FindById(uint(id), tenantId)
	//			msg := fmt.Sprintf("%s|%s", error_messages.ExtraAccountGroupHasRelation, accountType.Name)
	//			errorsList = append(errorsList, errors.New(msg))
	//			hasError = true
	//		}
	//	}
	//}
	//
	//for _, requestId := range extraAccountTypeIds {
	//
	//	extraAccountType, err := extraAccountTypeService.FindById(uint(requestId), tenantId)
	//	if err != nil {
	//		utils.Log("error", err.Error())
	//		errorsList = append(errorsList, err)
	//		return errorsList
	//	}
	//	if extraAccountType.ID != 0 {
	//		extraAccountTypes = append(extraAccountTypes, *extraAccountType)
	//	}
	//}
	//
	//if hasError {
	//	return errorsList
	//}
	//
	//tx := db.Begin()
	//
	//q := tx.Unscoped().Table(relationTbl).Where("account_id=?", account.ID).Delete(&models.ExtraAccountTypesAccounts{})
	//if q.Error != nil {
	//	tx.Rollback()
	//	hasError = true
	//	errorsList = append(errorsList, q.Error)
	//}
	//
	//for _, extraAccountTypeId := range extraAccountTypeIds {
	//	relation := models.ExtraAccountTypesAccounts{
	//		ExtraAccountTypeId: int64(extraAccountTypeId),
	//		AccountId:          int64(accountId),
	//	}
	//	tx.Table(relationTbl).Save(&relation)
	//}
	//
	//tx.Commit()
	//
	//return nil
}

func (accountService *AccountService) GetExtraAccountTypes(tenantId int, id int, page uint, perPage uint, orderBy *commons.Ordering, filters *[]commons.Filtering) []models.ExtraAccountType {
	account := accountService.FindById(uint64(id), tenantId)
	//query := accountService.DB
	//	extraAccountTypesTbl := utils.GetTableSchemaWithCotation(int64(tenantId), tables.ExtraAccountTypes)
	//  extraAccountTypesRelationTbl := utils.GetTableSchemaWithCotation(int64(tenantId), tables.ExtraAccountTypesAccountsRelations)
	//	query = query.Raw("select * from "+extraAccountTypesTbl+" a left join "+extraAccountTypesRelationTbl+" exa on a.id = exa.extra_account_type_id  where exa.account_id = ? ", account.ID)
	tx := schemaHelper.Start(accountService.DB, int64(tenantId))
	var extraAccountTypes []models.ExtraAccountType
	extraAccountTypes = make([]models.ExtraAccountType, 0)
	err := tx.Model(&models.ExtraAccountType{}).
		Select("extra_account_types.id, extra_account_types.name").
		Joins("left join extra_account_types_accounts exa on extra_account_types.id =  exa.extra_account_type_id ").
		Where(" exa.account_id=?", account.ID).
		Scan(&extraAccountTypes).Error
	if err != nil {
		schemaHelper.Rollback(tx)
		utils.Log("error", err.Error())
		//	return extraAccountTypes
	}
	//	query.Find(&extraAccountTypes)
	return extraAccountTypes
}

func (accountService *AccountService) GetExtraAccounts(tenantId int, id int, page uint, perPage uint, orderBy *commons.Ordering, filters *[]commons.Filtering) *[]models.ExtraAccount {
	db := accountService.DB
	account := models.Account{}
	//preloads := &[]string{"ExtraAccountsTypes"}
	//query := utils.ParsePreLoads(db, preloads)
	query := db
	query.NamingStrategy = &schema.NamingStrategy{TablePrefix: utils.GetSchemaPrefix(int64(tenantId))}

	//accountsTbl := utils.GetTableSchema(int64(tenantId), tables.Accounts)
	extraAccountsTbl := utils.GetTableSchema(int64(tenantId), tables.ExtraAccounts)
	extraAccountsTypesTbl := utils.GetTableSchema(int64(tenantId), tables.ExtraAccountTypesAccountsRelations)
	accountsTbl := utils.GetTableSchema(int64(tenantId), tables.Accounts)
	query = query.Table(accountsTbl).Where("id = ?", id).Find(&account)

	typeIds := make([]uint, 0)
	db.Table(extraAccountsTypesTbl).Where("account_id=?", account.ID).Pluck("extra_account_type_id", &typeIds)
	for x := range account.ExtraAccountsTypes {
		typeIds = append(typeIds, uint(account.ExtraAccountsTypes[x].ID))
	}

	var extraAccounts []models.ExtraAccount
	query = db.Table(extraAccountsTbl)
	if page >= 0 && perPage > 0 {
		query.Offset(int((page - 1) * perPage)).Limit(int(perPage))
	}

	query = query.Where("extra_account_type_id in(?)", typeIds).Find(&extraAccounts)

	return &extraAccounts
}

func (accountService *AccountService) FindByCode(code int, tenantId uint64) *models.Account {
	account := models.Account{}
	accountsTbl := utils.GetTableSchema(int64(tenantId), tables.Accounts)
	accountService.DB.Table(accountsTbl).Where("code=?", code).Find(&account)
	return &account
}

func (accountService *AccountService) FindByCodeWithTx(code int, tenantId uint64, db *gorm.DB) *models.Account {
	account := models.Account{}
	//accountsTbl := utils.GetTableSchema(int64(tenantId), tables.Accounts)
	//db.Table(accountsTbl).Where("code=?", code).Find(&account)
	db.Model(&models.Account{}).Where("code=?", code).Preload("ExtraAccountsTypes").Find(&account)
	return &account
}

func (accountService *AccountService) ChildrenCount(id uint, tenantId int) int64 {
	var count int64 = 0
	accountsTbl := utils.GetTableSchema(int64(tenantId), tables.Accounts)
	accountService.DB.Table(accountsTbl).Where("parent_id=?", id).Count(&count)
	return count
}

func (accountService *AccountService) TransactionsCount(id uint, tenantId int) int64 {
	var count int64 = 0
	transactionsTbl := utils.GetTableSchema(int64(tenantId), tables.Transactions)
	accountService.DB.Table(transactionsTbl).Where("default_account_id=?", id).Count(&count)
	return count
}

func (accountService *AccountService) FindAllWithoutPagination(tenantId int, isRoot string) []models.Account {

	q := accountService.DB
	db := accountService.DB
	accounts := make([]models.Account, 0)
	if isRoot != "" {
		isRootCheck, _ := strconv.ParseBool(isRoot)
		q = q.Where("is_root=?", isRootCheck)
	}

	accountsTbl := utils.GetTableSchema(int64(tenantId), tables.Accounts)
	accountGroupsTbl := utils.GetTableSchema(int64(tenantId), tables.AccountGroups)
	q = q.Model(accountsTbl).Find(&accounts)
	for x := range accounts {
		if accounts[x].ParentID != 0 {
			parent := models.Account{}
			db.Table(accountsTbl).First(&parent, "id=?", accounts[x].ParentID)
			accounts[x].Parent = &parent
		}

		if accounts[x].GroupID != 0 {
			ag := models.AccountGroup{}
			db.Table(accountGroupsTbl).First(&ag, "id=?", accounts[x].GroupID)
			accounts[x].Group = &ag
		}
	}

	return accounts
}

func (accountService *AccountService) MapDtoToAccount(account *models.Account, accountDto dtos.AccountDTO) {
	if account != nil {
		model.Copy(&account, accountDto)
		account.GroupID = accountDto.GroupID
		account.ParentID = accountDto.ParentID
		account.Description = accountDto.Description
		account.Name = accountDto.Name
		account.Nature = accountDto.Nature
		account.Key = accountDto.Key
	}
}

func (accountService *AccountService) GetBalance(accountId uint64, tenantId int, bookId uint64) *dtos.AccountBalanceDTO {
	account := accountService.FindById(accountId, tenantId)
	db := accountService.DB
	acDto := dtos.AccountBalanceDTO{}

	accountCheckCondition := "default_account_id=?"

	if account.IsRoot {
		accountCheckCondition = "general_account_id"
	}
	whereCondition := fmt.Sprintf("%s AND book_id=?", accountCheckCondition)
	db.Model(&models.Transaction{}).Select("SUM(credit) - SUM(debit) as balance").Where(whereCondition, accountId, bookId).Scan(&acDto)

	acDto.AccountName = account.Name
	acDto.AccountId = account.ID

	return &acDto
}

func (accountService *AccountService) UpdateBalance(tenantId uint64, accountIds []uint64, bookId uint64) {

	tx := schemaHelper.Start(accountService.DB, int64(tenantId))

	for _, id := range accountIds {
		acDto := dtos.AccountBalanceDTO{}
		accountCheckCondition := "default_account_id=?"
		account := accountService.FindById(id, int(tenantId))
		if account.IsRoot {
			accountCheckCondition = "general_account_id=?"
		}
		whereCondition := fmt.Sprintf("%s AND book_id=?", accountCheckCondition)
		err := tx.Table(tables.Accounts).Select("SUM(credit) - SUM(debit) as balance").Where(whereCondition, id, bookId).Scan(&acDto).Error

		if err != nil {
			utils.Log("error", err.Error())
			schemaHelper.Rollback(tx)
			break
		}

		account.Balance = acDto.Balance

		if account.ID != 0 {
			err := tx.Table(tables.Accounts).Where("id=?", id).Update("balance", acDto.Balance).Error
			if err != nil {
				utils.Log("error", err.Error)
				schemaHelper.Rollback(tx)
				break
			}
		}

	}
	schemaHelper.Commit(tx)
}

func (accountService *AccountService) HasRelationWithExtraAccountType(accountId int, extraAccountTypeId int, tenantId int64) bool {
	var count int64 = 0
	tbl := utils.GetTableSchema(tenantId, tables.ExtraAccountTypesAccountsRelations)
	accountService.DB.Table(tbl).Where("account_id=? AND extra_account_type_id=?", accountId, extraAccountTypeId).Count(&count)
	return count > 0
}
