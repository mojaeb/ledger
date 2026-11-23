package services

import (
	"fmt"
	"github.com/pkg/errors"
	"goledger/config"
	"goledger/goledger-core/enums"
	"goledger/goledger-core/error_messages"
	"goledger/goledger-core/models"
	"goledger/utils"
	"strings"
)

func (service *SeederService) SeedFromHttpRequest(tenant *models.Tenant) []error {
	db := service.DB

	seedData := tenant.SeedData
	books := seedData.Books
	var errorsList []error

	extraAccountTypeService := NewExtraAccountTypeService(db)
	accountService := NewAccountService(db)

	tables := enums.NewTables()
	err := InitMigrations(*tenant, db)
	if err != nil {
		errorsList = append(errorsList, err)
		return errorsList
	}
	booksTbl := utils.GetTableSchema(service.TenantId, tables.Books)
	if service.getModelCount(utils.GetTableSchema(service.TenantId, tables.Books), tenant.TenantId) == 0 {
		for i := 0; i < len(seedData.Books); i++ {
			books[i].TenantId = tenant.TenantId
			books[i].StartDate = books[i].StartDate.UTC()
			books[i].EndDate = books[i].EndDate.UTC()
			db.Table(booksTbl).Create(&books[i])
		}
	}

	accountGroups := seedData.AccountGroups
	accountGroupsTbl := utils.GetTableSchema(service.TenantId, tables.AccountGroups)
	if service.getModelCount(utils.GetTableSchema(service.TenantId, tables.AccountGroups), tenant.TenantId) == 0 {
		for i := 0; i < len(accountGroups); i++ {
			accountGroups[i].TenantId = tenant.TenantId
			db.Table(accountGroupsTbl).Create(&accountGroups[i])
		}
	}

	extraAccountTypes := seedData.ExtraAccountTypes
	extraAccountTypesTbl := utils.GetTableSchema(service.TenantId, tables.ExtraAccountTypes)
	if service.getModelCount(utils.GetTableSchema(service.TenantId, tables.ExtraAccountTypes), tenant.TenantId) == 0 {
		for i := 0; i < len(extraAccountTypes); i++ {
			extraAccountTypes[i].TenantId = tenant.TenantId
			db.Table(extraAccountTypesTbl).Create(&extraAccountTypes[i])
		}
	}

	//metaProperties := seedData.MetaProperties
	//metaPropertiesTbl := utils.GetTableSchema(service.TenantId, tables.MetaProperties)
	//if service.getModelCount(utils.GetTableSchema(service.TenantId, tables.MetaProperties), tenant.TenantId) == 0 {
	//	for i := 0; i < len(metaProperties); i++ {
	//		metaProperties[i].TenantId = tenant.TenantId
	//		code, _ := utils.ConvertStringToInt(metaProperties[i].Code)
	//		ac := NewExtraAccountTypeService(service.DB).FindByCode(int(code), uint64(tenant.TenantId))
	//		if ac != nil {
	//			metaProperties[i].ExtraAccountTypeId = ac.ID
	//		}
	//		cr := db.Table(metaPropertiesTbl).Create(&metaProperties[i])
	//		if cr.Error != nil {
	//			utils.Log("error", cr.Error)
	//		}
	//
	//	}
	//}

	accounts := seedData.Accounts
	accountsTbl := utils.GetTableSchema(service.TenantId, tables.Accounts)
	if service.getModelCount(utils.GetTableSchema(service.TenantId, tables.Accounts), tenant.TenantId) == 0 {
		for i := 0; i < len(accounts); i++ {
			accounts[i].TenantId = tenant.TenantId
			if accounts[i].Level == 1 {
				code := utils.ConvertIntToString(accounts[i].Code)
				code = code[0:config.AccountGroupCodeLength]
				accountGroup := models.AccountGroup{}
				db.Table(accountGroupsTbl).Where("code=?", code).Find(&accountGroup)
				accounts[i].GroupID = uint(accountGroup.ID)
				accounts[i].IsRoot = true
			} else {
				accountGroupCode := utils.ConvertIntToString(accounts[i].Code)
				accountGroupCode = accountGroupCode[0:config.AccountGroupCodeLength]
				accountGroup := models.AccountGroup{}
				db.Table(accountGroupsTbl).Where(" code=?", accountGroupCode).Find(&accountGroup)
				accounts[i].GroupID = uint(accountGroup.ID)

				parent := models.Account{}
				parentCode := utils.ConvertIntToString(accounts[i].Code)
				parentCode = parentCode[0 : config.RootAccountCodeLength+config.AccountGroupCodeLength]
				db.Table(accountsTbl).Where("code=?", parentCode).Find(&parent)
				pCode, _ := utils.ConvertStringToInt(parentCode)
				if int64(parent.Code) == pCode {
					accounts[i].ParentID = parent.ID
					accounts[i].Ancestors = append(accounts[i].Ancestors, int64(parent.ID))
					parent.HasChildren = true
					parent.IsRoot = false
					db.Table(accountsTbl).Where("id=?", parent.ID).Select("*").Updates(&parent)
				} else {
					msg := fmt.Sprintf("account with parent code {%d} is not valid with parent with code {%d}", accounts[i].Code, pCode)
					utils.Log("error", msg)
				}
			}

			ag := models.AccountGroup{}
			db.Table(accountGroupsTbl).Where(" id=?", accounts[i].GroupID).Find(&ag)
			accounts[i].Nature = ag.Nature

			db.Table(accountsTbl).Create(&accounts[i])

		}
	}

	extraAccounts := seedData.ExtraAccounts
	accountAndExtraAccountTypeRelationTbl := utils.GetTableSchema(service.TenantId, tables.ExtraAccountTypesAccountsRelations)

	if service.getModelCount(utils.GetTableSchema(service.TenantId, tables.ExtraAccounts), tenant.TenantId) == 0 {
		for i := 0; i < len(extraAccounts); i++ {
			extraAccounts[i].Modified = extraAccounts[i].Modified.UTC()
			extraAccounts[i].TenantId = tenant.TenantId
			extraAccountType := models.ExtraAccountType{}
			er := db.Table(extraAccountTypesTbl).Where("key=?", "cash").Find(&extraAccountType)
			extraAccounts[i].ExtraAccountTypeId = extraAccountType.ID
			if er.Error != nil {
				fmt.Println(er.Error)
			}

			db.Table(extraAccountTypesTbl).Create(&extraAccounts[i])

			for _, relation := range extraAccounts[i].Relations {
				account := accountService.FindByCode(relation, uint64(tenant.TenantId))
				extraAccount := extraAccountTypeService.FindByCode(relation, uint64(service.TenantId))
				if extraAccount != nil {
					relationModel := models.ExtraAccountTypesAccounts{
						ExtraAccountTypeId: int64(extraAccount.ID),
						AccountId:          int64(account.ID),
					}
					db.Table(accountAndExtraAccountTypeRelationTbl).Save(&relationModel)
				}
			}

		}
	}

	settings := seedData.Setting
	settingsTbl := utils.GetTableSchema(service.TenantId, tables.Settings)
	if service.getModelCount(utils.GetTableSchema(service.TenantId, tables.Settings), tenant.TenantId) == 0 {

		settings.TenantId = tenant.TenantId
		cr := db.Table(settingsTbl).Create(&settings)
		if cr.Error != nil {
			utils.Log("error", cr.Error)
		}
	}

	var allMembers []models.Member

	db.Model(&models.Member{}).Find(&allMembers)

	for x := range seedData.Members {
		findRepeatMember := false
		for _, member := range allMembers {
			fmt.Println(member)
			if strings.TrimSpace(seedData.Members[x].Username) == strings.TrimSpace(member.Username) {
				findRepeatMember = true
				errorsList = append(errorsList, errors.Errorf("%s|%s", error_messages.MemberUsernameIsRepeatError, seedData.Members[x].Username))
			}
		}

		if findRepeatMember == false {

			createUserQuery := db.Table(tables.Members).Save(&seedData.Members[x])
			if createUserQuery.Error != nil {
				utils.Log("error", createUserQuery.Error)
			} else {

				tnMemeber := models.TenantMember{
					TenantId: tenant.ID,
					MemberId: seedData.Members[x].ID,
					Role:     "admin",
				}
				db.Table(tables.TenantMembers).Save(&tnMemeber)
			}
		}
	}

	//seedsHistory := models.SeedHistory{}
	//seedsHistory.TenantId = tenant.TenantId
	//db.Save(&seedsHistory)
	return errorsList
}
