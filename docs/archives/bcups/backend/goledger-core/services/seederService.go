package services

import (
	"fmt"
	"github.com/casbin/casbin/v2"
	"goledger/config"
	"goledger/goledger-api/globals"
	"goledger/goledger-core/database"
	"goledger/goledger-core/enums"
	"goledger/goledger-core/models"
	"goledger/goledger-core/schemaHelper"
	"goledger/queries"
	"goledger/utils"
	"gorm.io/gorm"
	"strings"
	"time"
)

type SeederService struct {
	DB        *gorm.DB
	TenantId  int64
	UsesInApi bool
	enforcer  *casbin.CachedEnforcer
}

//json files path
const (
	basePath                      = "./data/seeds/general"
	booksJsonFilePath             = basePath + "/books.json"
	accountGroupsJsonFilePath     = basePath + "/account_groups.json"
	extraAccountsJsonFilePath     = basePath + "/extra_accounts.json"
	membersJsonFilePath           = basePath + "/members.json"
	accountsJsonFilePath          = basePath + "/accounts.json"
	templatesJsonFilePath         = basePath + "/templates.json"
	settingsJsonFilePath          = basePath + "/settings.json"
	extraAccountTypesJsonFilePath = basePath + "/extra_account_types.json"
	tenantsJsonFilePath           = basePath + "/tenants.json"
	metaPropertiesJsonFilePath    = basePath + "/extra_account_meta_properties.json"
	warehousesFilePath            = basePath + "/warehouses.json"
	unitsFilePath                 = basePath + "/units.json"
	taxesFilePath                 = basePath + "/taxes.json"
	inventorySheetTypesFilePath   = basePath + "/inventory_sheet_types.json"
	invoiceConfigsFilePath        = basePath + "/invoice_configs.json"
	rolesFilePath                 = basePath + "/roles.json"
)

// generate new seeder service
func NewSeederService(db *gorm.DB) *SeederService {
	if db == nil {
		dbTmp, err := database.GetConnection()
		if err != nil {
			utils.Log("error", err.Error())
		} else {
			db = dbTmp
		}
	}

	return &SeederService{DB: db, enforcer: globals.CasbinEnforcer}
}

// initial seederService in out of box .
func (service *SeederService) Init(tenantId int, usesInApi bool) error {

	service.UsesInApi = usesInApi

	if usesInApi {
		service.TenantId = int64(tenantId)
		//service.createPartitionTableForTenant()
		err, _ := service.SeedFromJsonFiles(nil)
		return err
	} else {

		db := service.DB
		//tables := enums.NewTables()
		var tenants []models.Tenant
		tenantSeederError := utils.CastJsonFileToModel(tenantsJsonFilePath, &tenants)
		if tenantSeederError != nil {
			utils.Log("error", tenantSeederError.Error())
			return tenantSeederError
		} else {
			tx := db.Begin()
			//tenantService := NewTenantService(service.DB)
			err := tx.Migrator().AutoMigrate(&models.Tenant{})
			if err != nil {
				utils.Log("error", err.Error())
				tx.Rollback()
				return err
			}
			err = tx.Migrator().AutoMigrate(&models.Member{})
			if err != nil {
				utils.Log("error", err.Error())
				tx.Rollback()
				return err
			}
			err = tx.Migrator().AutoMigrate(&models.TenantMember{})
			if err != nil {
				utils.Log("error", err.Error())
				tx.Rollback()
				return err
			}

			tx.Commit()
			tx = db.Begin()

			for i := 0; i < len(tenants); i++ {
				tenant := models.Tenant{}

				err := tx.Model(&models.Tenant{}).Where("name=?", tenants[i].Name).Limit(1).Find(&tenant).Error
				if err != nil {
					utils.Log("error", err.Error())
					return err
				}
				service.TenantId = tenants[i].TenantId
				if tenant.ID == 0 {
					err = db.Model(&models.Tenant{}).Create(&tenants[i]).Error
					if err != nil {
						tx.Rollback()
						utils.Log("error", err.Error())
						return err
					}

					err = db.Exec(fmt.Sprintf(queries.CreateSchemaQuery, utils.GetSchema(tenants[i].TenantId))).Error
					if err != nil {
						tx.Rollback()
						utils.Log("error", err.Error())
						return err
					}

					if tenants[i].Policies != nil && len(tenants[i].Policies) > 0 {
						for _, policy := range tenants[i].Policies {
							service.enforcer.AddPolicy(policy.Subject, policy.Domain, policy.Object, policy.Action)
						}
						//	service.enforcer.SavePolicy()
						service.enforcer.InvalidateCache()
					}

				}

			}
			//	_ = service.enforcer.LoadPolicy()
			tx.Commit()
			tx = db.Begin()
			memberService := NewMemberService(service.DB)
			//	tenantService := NewTenantService(service.DB)
			var members []models.Member

			memberSeederError := utils.CastJsonFileToModel(membersJsonFilePath, &members)
			if memberSeederError != nil {
				tx.Rollback()
				utils.Log("error", memberSeederError.Error())
				return memberSeederError
			} else {
				enforcer := globals.CasbinEnforcer
				for i := 0; i < len(members); i++ {
					member := memberService.FindByUsername(strings.TrimSpace(members[i].Username))

					if member == nil || member.ID == 0 {
						members[i].TenantId = service.TenantId
						if err := applyMemberPassword(&members[i]); err != nil {
							tx.Rollback()
							utils.Log("error", err.Error())
							return err
						}

						err := tx.Model(&models.Member{}).Create(&members[i]).Error
						if err != nil {
							tx.Rollback()
							utils.Log("error", err.Error())
							return err
						}
						member = &members[i]
					} else if err := syncMemberPassword(tx, member, members[i].Password); err != nil {
						tx.Rollback()
						utils.Log("error", err.Error())
						return err
					}
					for _, tId := range members[i].TenantIds {
						//tenant := tenantService.FindById(uint(tId))
						var tenant models.Tenant
						err := tx.Model(&models.Tenant{}).Where("tenant_id=?", tId).Scan(&tenant).Error
						if err != nil {
							tx.Rollback()
							utils.Log("error", err.Error())
							return err
						}

						if tenant.ID == 0 {
							continue
						}
						tnMemeber := models.TenantMember{
							TenantId: tenant.ID,
							MemberId: member.ID,
							Role:     members[i].Role,
						}

						countMember := int64(0)
						err = tx.Model(&models.TenantMember{}).Where("tenant_id=? and member_id=?", tenant.ID, member.ID).Count(&countMember).Error
						if err != nil {
							tx.Rollback()
							utils.Log("error", err.Error())
							return err
						}

						if countMember <= 0 {
							err = tx.Model(&models.TenantMember{}).Create(&tnMemeber).Error
							//err = tx.Model(tenant).Association("Members").Append(&members[i])
							if err != nil {
								tx.Rollback()
								utils.Log("error", err.Error())
								return err
							}

							_, err = enforcer.AddRoleForUserInDomain(members[i].Username, members[i].Role, fmt.Sprintf("%d", tenant.TenantId))
							if err != nil {
								tx.Rollback()
								utils.Log("error", err.Error())
								return err
							}
						}

					}

				}
				//	enforcer.SavePolicy()
				enforcer.InvalidateCache()
				//_ = enforcer.LoadPolicy()
			}

			//for i := 0; i < len(members); i++ {
			//	for _, t := range members[i].TenantIds {
			//
			//		var memCount int64 = 0
			//		member := memberService.FindByUsername(strings.TrimSpace(members[i].Username))
			//		tenant := tenantService.FindById(uint(t))
			//		tx.Model(&models.TenantMember{}).Where("tenant_id=? AND member_id=?", tenant.ID, member.ID).Count(&memCount)
			//
			//		if memCount == 0 {
			//			member := memberService.FindWithUsername(members[i].Username)
			//			tnMemeber := models.TenantMember{
			//				TenantId: int64(tenant.ID),
			//				MemberId: int64(member.ID),
			//				Role:     "admin",
			//			}
			//			tx.Model(&models.TenantMember{}).Save(&tnMemeber)
			//		}
			//	}
			//}

			tx.Commit()

			var tenantsList []models.Tenant
			db.Model(&models.Tenant{}).Find(&tenantsList)
			fmt.Println("load all tenants and seed json files per each tenants .")

			for _, tenant := range tenantsList {
				service.TenantId = tenant.TenantId
				//if service.getModelCount(utils.GetTableSchema(service.TenantId, tables.Settings), int64(tenantId)) == 0 {
				//	service.createPartitionTableForTenant()
				//}
				err = InitMigrations(tenant, db)
				if err != nil {
					continue
				} else {
					err, _ := service.SeedFromJsonFiles(nil)
					if err != nil {
						return err
					}
				}
			}

		}
	}
	return nil
}

// seed json files into files homonym database tables .
func (service *SeederService) SeedFromJsonFiles(tenant *models.Tenant) (error, bool) {
	if tenant != nil {
		service.TenantId = tenant.TenantId
	}
	enforcer := globals.CasbinEnforcer

	if tenant != nil && tenant.SeedData.Members != nil {
		memberTx := service.DB.Begin()

		//	memberTx.Statement.Schema = &schema.Schema{Name:  fmt.Sprintf("SET search_path to tenant_%d", tenant.TenantId)}
		//	memberTx.Statement.TableExpr = nil
		memberService := NewMemberService(service.DB)
		var members []models.Member
		members = tenant.SeedData.Members
		for i := 0; i < len(members); i++ {
			member := memberService.FindByUsername(strings.TrimSpace(members[i].Username))

			if member == nil || member.ID == 0 {
				if err := applyMemberPassword(&members[i]); err != nil {
					memberTx.Rollback()
					utils.Log("error", err.Error())
					return err, false
				}
				err := memberTx.Model(&models.Member{}).Create(&members[i]).Error
				if err != nil {
					memberTx.Rollback()
					utils.Log("error", err.Error())
					return err, false
				}
				member = &members[i]
			}
			members[i].TenantId = tenant.TenantId

			tnMemeber := models.TenantMember{
				TenantId: tenant.ID,
				MemberId: member.ID,
				Role:     members[i].Role,
			}

			countMember := int64(0)
			err := memberTx.Model(&models.TenantMember{}).Where("tenant_id=? and member_id=?", tenant.ID, member.ID).Count(&countMember).Error
			if err != nil {
				memberTx.Rollback()
				utils.Log("error", err.Error())
				return err, false
			}

			if countMember <= 0 {

				err := memberTx.Model(&models.TenantMember{}).Create(&tnMemeber).Error
				//err = tx.Model(tenant).Association("Members").Append(&members[i])
				if err != nil {
					memberTx.Rollback()
					utils.Log("error", err.Error())
					return err, false
				}

				_, err = enforcer.AddRoleForUserInDomain(members[i].Username, members[i].Role, fmt.Sprintf("%d", tenant.TenantId))
				if err != nil {
					memberTx.Rollback()
					utils.Log("error", err.Error())
					return err, false
				}

			}

			//	enforcer.SavePolicy()
			enforcer.InvalidateCache()
			//	_ = enforcer.LoadPolicy()
		}
		memberTx.Commit()
	}
	tx := schemaHelper.Start(service.DB, service.TenantId)
	//	tx.Session(&gorm.Session{PrepareStmt: false})
	tables := enums.NewTables()

	accountService := NewAccountService(service.DB)

	//
	//if service.UsesInApi {
	//	history := models.SeedHistory{}
	//	tx.Find(&history)
	//	// prevent to persist and seed repeat data for tenant .
	//	if history.ID != 0 {
	//		return nil, true
	//	}
	//}

	///var templates []models.Template
	var books []models.Book
	var accountGroups []models.AccountGroup
	var extraAccounts []models.ExtraAccount
	//var members []models.Member
	var accounts []models.Account
	var settings []models.Setting
	//var metaProperties []models.MetaProperties
	var extraAccountTypes []models.ExtraAccountType

	var bookSeederError error
	if tenant != nil {
		books = tenant.SeedData.Books
	} else {
		bookSeederError = utils.CastJsonFileToModel(booksJsonFilePath, &books)
	}
	if bookSeederError != nil {
		schemaHelper.Rollback(tx)
		utils.Log("error", bookSeederError.Error())
		return bookSeederError, false
	} else {
		if service.getModelCount(utils.GetTableSchema(service.TenantId, tables.Books), service.TenantId) == 0 {
			for i := 0; i < len(books); i++ {
				books[i].TenantId = service.TenantId
				books[i].StartDate = books[i].StartDate.UTC()
				books[i].EndDate = books[i].EndDate.UTC()
				//	service.createPartitionTableForTenant(books[i].StartDate, books[i].EndDate)
				err := tx.Model(&models.Book{}).Create(&books[i]).Error
				if err != nil {
					schemaHelper.Rollback(tx)
					utils.Log("error", err.Error())
					return err, false
				}
				openingJournal := &models.Journal{
					BookID:      books[i].ID,
					IsAutomatic: false,
					Type:        enums.JournalTypes().StartJournal,
					Approved:    true,
					Datetime:    &books[i].StartDate,
					Seq:         1,
					Status:      enums.JournalStatuses().ACCEPTED,
					Memo:        fmt.Sprintf("سند افتتاحیه %s", books[i].Name),
				}

				err = tx.Model(&models.Journal{}).Create(openingJournal).Error
				if err != nil {
					schemaHelper.Rollback(tx)
					utils.Log("error", err.Error())
					return err, false
				}
			}
		}

	}

	var roles []models.Role
	var rolesSeederError error
	if tenant != nil {
		roles = tenant.SeedData.Roles
	} else {
		rolesSeederError = utils.CastJsonFileToModel(rolesFilePath, &roles)
	}
	if rolesSeederError != nil {
		schemaHelper.Rollback(tx)
		utils.Log("error", rolesSeederError.Error())
		return rolesSeederError, false
	} else {
		if service.getModelCount(utils.GetTableSchema(service.TenantId, tables.Roles), service.TenantId) == 0 {
			for i := 0; i < len(roles); i++ {
				err := tx.Model(&models.Role{}).Create(&roles[i]).Error
				if err != nil {
					schemaHelper.Rollback(tx)
					utils.Log("error", err.Error())
					return err, false
				}

			}
		}
	}

	var accountGroupSeederError error
	if tenant != nil {
		accountGroups = tenant.SeedData.AccountGroups
	} else {
		accountGroupSeederError = utils.CastJsonFileToModel(accountGroupsJsonFilePath, &accountGroups)
	}
	if accountGroupSeederError != nil {
		schemaHelper.Rollback(tx)
		utils.Log("error", accountGroupSeederError.Error())
		return accountGroupSeederError, false
	} else {
		//tx.Table(utils.GetTableSchema(service.TenantId, tables.AccountGroups)).AutoMigrate(&models.AccountGroup{})
		if service.getModelCount(utils.GetTableSchema(service.TenantId, tables.AccountGroups), service.TenantId) == 0 {
			for i := 0; i < len(accountGroups); i++ {
				accountGroups[i].TenantId = service.TenantId
				err := tx.Model(&models.AccountGroup{}).Create(&accountGroups[i]).Error
				if err != nil {
					schemaHelper.Rollback(tx)
					utils.Log("error", err.Error())
					return err, false
				}
			}
		}
	}

	var accountSeederError error

	if tenant != nil {
		accounts = tenant.SeedData.Accounts
	} else {
		accountSeederError = utils.CastJsonFileToModel(accountsJsonFilePath, &accounts)
	}
	if accountSeederError != nil {
		schemaHelper.Rollback(tx)
		utils.Log("error", accountSeederError.Error())
		return accountGroupSeederError, false
	} else {
		//tx.Table(utils.GetTableSchema(service.TenantId, tables.Accounts)).AutoMigrate(&models.Account{})
		if service.getModelCount(utils.GetTableSchema(service.TenantId, tables.Accounts), service.TenantId) == 0 {
			for i := 0; i < len(accounts); i++ {
				accounts[i].TenantId = service.TenantId
				if accounts[i].Level == 1 {
					code := utils.ConvertIntToString(accounts[i].Code)
					code = code[0:config.AccountGroupCodeLength]
					accountGroup := models.AccountGroup{}
					tx.Model(&models.AccountGroup{}).Where("code=?", code).Find(&accountGroup)
					accounts[i].GroupID = uint(accountGroup.ID)
					accounts[i].IsRoot = true
				} else {
					accountGroupCode := utils.ConvertIntToString(accounts[i].Code)
					accountGroupCode = accountGroupCode[0:config.AccountGroupCodeLength]
					accountGroup := models.AccountGroup{}
					tx.Model(&models.AccountGroup{}).Where(" code=?", accountGroupCode).Find(&accountGroup)
					accounts[i].GroupID = uint(accountGroup.ID)

					parent := models.Account{}
					parentCode := utils.ConvertIntToString(accounts[i].Code)
					parentCode = parentCode[0 : config.RootAccountCodeLength+config.AccountGroupCodeLength]
					tx.Model(&models.Account{}).Where("code=?", parentCode).Find(&parent)
					pCode, _ := utils.ConvertStringToInt(parentCode)
					if int64(parent.Code) == pCode {
						accounts[i].ParentID = parent.ID
						accounts[i].Ancestors = append(accounts[i].Ancestors, int64(parent.ID))
						//	parent.HasChildren = true
						accounts[i].IsRoot = false
						err := tx.Model(&models.Account{}).Where("id=? ", parent.ID).Select("HasChildren").Updates(&models.Account{HasChildren: true}).Error
						if err != nil {
							schemaHelper.Rollback(tx)
							utils.Log("error", err.Error())
							return err, false
						}
					} else {
						msg := fmt.Sprintf("account with parent code {%d} is not valid with parent with code {%d}", accounts[i].Code, pCode)
						utils.Log("error", msg)
					}

				}

				ag := models.AccountGroup{}
				tx.Model(&models.AccountGroup{}).Where("id=?", accounts[i].GroupID).Find(&ag)
				accounts[i].Nature = ag.Nature

				err := tx.Model(&models.Account{}).Create(&accounts[i]).Error
				if err != nil {
					schemaHelper.Rollback(tx)
					utils.Log("error", err.Error())
					return err, false
				}

			}
		}
	}

	var extraAccountTypesError error
	if tenant != nil {
		extraAccountTypes = tenant.SeedData.ExtraAccountTypes
	} else {
		extraAccountTypesError = utils.CastJsonFileToModel(extraAccountTypesJsonFilePath, &extraAccountTypes)
	}
	if extraAccountTypesError != nil {
		schemaHelper.Rollback(tx)
		utils.Log("error", extraAccountTypesError.Error())
		return extraAccountTypesError, false
	} else {
		//tx.Table(utils.GetTableSchema(service.TenantId, tables.ExtraAccountTypes)).AutoMigrate(&models.ExtraAccountType{})
		if service.getModelCount(utils.GetTableSchema(service.TenantId, tables.ExtraAccountTypes), service.TenantId) == 0 {
			for i := 0; i < len(extraAccountTypes); i++ {
				extraAccountTypes[i].TenantId = service.TenantId
				err := tx.Model(&models.ExtraAccountType{}).Create(&extraAccountTypes[i]).Error
				if err != nil {
					schemaHelper.Rollback(tx)
					utils.Log("error", err.Error())
					return err, false
				}

				for _, relation := range extraAccountTypes[i].Relations {
					account := accountService.FindByCodeWithTx(relation, uint64(service.TenantId), tx)

					if account != nil && account.ID > 0 {
						//relationModel := models.ExtraAccountTypesAccounts{
						//	ExtraAccountTypeId: int64(extraAccounts[i].ExtraAccountTypeId),
						//	AccountId:          int64(account.ID),
						//}

						err = tx.Model(&account).Association("ExtraAccountsTypes").Append(&extraAccountTypes[i])
						//err = tx.Table(relationsTbl).Save(&relationModel).Error
						if err != nil {
							schemaHelper.Rollback(tx)
							fmt.Printf("extra account code: %d , relation code : %d\n", extraAccounts[i].Code, account.Code)
							utils.Log("error", err.Error())
							return err, false
						}
					}
				}

			}
		}
	}

	var extraAccountSeederError error
	if tenant != nil {
		extraAccounts = tenant.SeedData.ExtraAccounts
	} else {
		extraAccountSeederError = utils.CastJsonFileToModel(extraAccountsJsonFilePath, &extraAccounts)
	}
	//	relationsTbl := utils.GetTableSchema(service.TenantId, tables.ExtraAccountTypesAccountsRelations)
	if extraAccountSeederError != nil {
		schemaHelper.Rollback(tx)
		utils.Log("error", extraAccountSeederError.Error())
		return extraAccountSeederError, false
	} else {
		//tx.Table(utils.GetTableSchema(service.TenantId, tables.ExtraAccounts)).AutoMigrate(&models.ExtraAccount{})
		if service.getModelCount(utils.GetTableSchema(service.TenantId, tables.ExtraAccounts), service.TenantId) == 0 {
			for i := 0; i < len(extraAccounts); i++ {
				extraAccounts[i].Modified = extraAccounts[i].Modified.UTC()
				extraAccounts[i].TenantId = service.TenantId
				extraAccountType := models.ExtraAccountType{}
				typeIdStr := (fmt.Sprintf("%d", extraAccounts[i].Code))[0:2]
				err := tx.Model(&models.ExtraAccountType{}).Where("code=?", typeIdStr).Find(&extraAccountType).Error
				if err != nil {
					schemaHelper.Rollback(tx)
					utils.Log("error", err.Error())
				}
				extraAccounts[i].ExtraAccountTypeId = extraAccountType.ID
				//typeId, err := utils.ConvertStringToInt(typeIdStr)
				//if err != nil {
				//	tx.Rollback()
				//	utils.Log("error", err.Error())
				//	return err, false
				//}
				//extraAccounts[i].ExtraAccountTypeId = typeId
				err = tx.Model(&models.ExtraAccount{}).Create(&extraAccounts[i]).Error
				if err != nil {
					schemaHelper.Rollback(tx)
					utils.Log("error", err.Error())
					return err, false
				}

			}
		}

	}

	//templateSeederError := utils.CastJsonFileToModel(templatesJsonFilePath, &templates)
	//if templateSeederError != nil {
	//	utils.Log("error", templateSeederError.Error())
	//	return templateSeederError, false
	//} else {
	//	tx.AutoMigrate(&models.Template{})
	//
	//	sequenceSubstituteValue = 0
	//	for i := 0; i < len(templates); i++ {
	//		templates[i].TenantId = service.TenantId
	//
	//		if templates[i].Name == "register-gift" {
	//
	//			account := accountService.FindByCode("111", int(service.TenantId))
	//			templates[i].Keys[0].AccountID = account.ID
	//			account = accountService.FindByCode("112", int(service.TenantId))
	//			templates[i].Keys[1].AccountID = account.ID
	//
	//		} else if templates[i].Name == "charge-account" {
	//
	//			account := accountService.FindByCode("112", int(service.TenantId))
	//			templates[i].Keys[0].AccountID = account.ID
	//			account = accountService.FindByCode("111", int(service.TenantId))
	//			templates[i].Keys[1].AccountID = account.ID
	//
	//		} else if templates[i].Name == "order-void" {
	//
	//			account := accountService.FindByCode("111", int(service.TenantId))
	//			templates[i].Keys[0].AccountID = account.ID
	//			account = accountService.FindByCode("112", int(service.TenantId))
	//			templates[i].Keys[1].AccountID = account.ID
	//			account = accountService.FindByCode("113", int(service.TenantId))
	//			templates[i].Keys[2].AccountID = account.ID
	//
	//		} else if templates[i].Name == "marketing" {
	//
	//			account := accountService.FindByCode("111", int(service.TenantId))
	//			templates[i].Keys[0].AccountID = account.ID
	//			account = accountService.FindByCode("112", int(service.TenantId))
	//			templates[i].Keys[1].AccountID = account.ID
	//
	//		} else if templates[i].Name == "marketing-pay" {
	//
	//			account := accountService.FindByCode("111", int(service.TenantId))
	//			templates[i].Keys[0].AccountID = account.ID
	//			account = accountService.FindByCode("112", int(service.TenantId))
	//			templates[i].Keys[1].AccountID = account.ID
	//			account = accountService.FindByCode("113", int(service.TenantId))
	//			templates[i].Keys[2].AccountID = account.ID
	//
	//		}
	//
	//		for x := range templates[i].Keys {
	//			templates[i].Keys[x].TenantId = service.TenantId
	//		}
	//
	//		tx.Create(&templates[i])
	//		sequenceSubstituteValue++
	//	}
	//	setTableSequence("templates_id_seq", &models.Template{}, tx, sequenceSubstituteValue)
	//
	//}
	var settingSeederError error
	if tenant != nil {
		settings = append(settings, tenant.SeedData.Setting)
	} else {
		settingSeederError = utils.CastJsonFileToModel(settingsJsonFilePath, &settings)
	}
	if settingSeederError != nil {
		schemaHelper.Rollback(tx)
		utils.Log("error", settingSeederError.Error())
		return settingSeederError, false
	} else {
		//tx.Table(utils.GetTableSchema(service.TenantId, tables.Settings)).AutoMigrate(&models.Setting{})
		if service.getModelCount(utils.GetTableSchema(service.TenantId, tables.Settings), service.TenantId) == 0 {
			for i := 0; i < len(settings); i++ {
				settings[i].TenantId = service.TenantId
				//settings[i].ExtraData = nil
				err := tx.Model(&models.Setting{}).Create(&settings[i]).Error
				if err != nil {
					schemaHelper.Rollback(tx)
					utils.Log("error", err.Error())
					return err, false
				}
			}
			///setTableSequence("settings_id_seq", &models.Setting{}, tx, sequenceSubstituteValue)
		}
	}

	var warehouseSeederError error
	var warehouses []models.Warehouse
	if tenant != nil {
		warehouses = tenant.SeedData.Warehouses
	} else {
		warehouseSeederError = utils.CastJsonFileToModel(warehousesFilePath, &warehouses)
	}
	if warehouseSeederError != nil {
		schemaHelper.Rollback(tx)
		utils.Log("error", warehouseSeederError.Error())
		return warehouseSeederError, false
	} else {
		//tx.Table(utils.GetTableSchema(service.TenantId, tables.AccountGroups)).AutoMigrate(&models.AccountGroup{})
		if service.getModelCount(utils.GetTableSchema(service.TenantId, tables.Warehouses), service.TenantId) == 0 {
			for i := 0; i < len(warehouses); i++ {

				err := tx.Model(&models.Warehouse{}).Create(&warehouses[i]).Error
				if err != nil {
					schemaHelper.Rollback(tx)
					utils.Log("error", err.Error())
					return err, false
				}
			}
		}
	}

	var unitsSeederError error
	var units []models.ProductUnit
	if tenant != nil {
		units = tenant.SeedData.ProductUnits
	} else {
		unitsSeederError = utils.CastJsonFileToModel(unitsFilePath, &units)
	}
	if unitsSeederError != nil {
		schemaHelper.Rollback(tx)
		utils.Log("error", unitsSeederError.Error())
		return unitsSeederError, false
	} else {
		//tx.Table(utils.GetTableSchema(service.TenantId, tables.AccountGroups)).AutoMigrate(&models.AccountGroup{})
		if service.getModelCount(utils.GetTableSchema(service.TenantId, tables.ProductUnits), service.TenantId) == 0 {
			for i := 0; i < len(units); i++ {

				err := tx.Model(&models.ProductUnit{}).Create(&units[i]).Error
				if err != nil {
					schemaHelper.Rollback(tx)
					utils.Log("error", err.Error())
					return err, false
				}
			}
		}
	}

	var taxesSeederError error
	var taxes []models.Tax
	if tenant != nil {
		taxes = tenant.SeedData.Taxes
	} else {
		taxesSeederError = utils.CastJsonFileToModel(taxesFilePath, &taxes)
	}
	if taxesSeederError != nil {
		schemaHelper.Rollback(tx)
		utils.Log("error", taxesSeederError.Error())
		return taxesSeederError, false
	} else {
		//tx.Table(utils.GetTableSchema(service.TenantId, tables.AccountGroups)).AutoMigrate(&models.AccountGroup{})
		if service.getModelCount(utils.GetTableSchema(service.TenantId, tables.Taxes), service.TenantId) == 0 {
			for i := 0; i < len(taxes); i++ {

				err := tx.Model(&models.Tax{}).Create(&taxes[i]).Error
				if err != nil {
					schemaHelper.Rollback(tx)
					utils.Log("error", err.Error())
					return err, false
				}
			}
		}
	}

	var sheetTypeSeederError error
	var sheetTypes []models.InventorySheetType
	if tenant != nil {
		sheetTypes = tenant.SeedData.InventorySheetTypes
	} else {
		sheetTypeSeederError = utils.CastJsonFileToModel(inventorySheetTypesFilePath, &sheetTypes)
	}
	if sheetTypeSeederError != nil {
		schemaHelper.Rollback(tx)
		utils.Log("error", sheetTypeSeederError.Error())
		return sheetTypeSeederError, false
	} else {
		//tx.Table(utils.GetTableSchema(service.TenantId, tables.AccountGroups)).AutoMigrate(&models.AccountGroup{})
		if service.getModelCount(utils.GetTableSchema(service.TenantId, tables.InventorySheetTypes), service.TenantId) == 0 {
			for i := 0; i < len(sheetTypes); i++ {

				err := tx.Model(&models.InventorySheetType{}).Create(&sheetTypes[i]).Error
				if err != nil {
					schemaHelper.Rollback(tx)
					utils.Log("error", err.Error())
					return err, false
				}
			}
		}
	}

	var invoiceConfigSeederError error
	var invoiceConfigs []models.InvoiceConfig
	if tenant != nil {
		invoiceConfigs = tenant.SeedData.InvoiceConfigs
	} else {
		invoiceConfigSeederError = utils.CastJsonFileToModel(invoiceConfigsFilePath, &invoiceConfigs)
	}
	if invoiceConfigSeederError != nil {
		schemaHelper.Rollback(tx)
		utils.Log("error", invoiceConfigSeederError.Error())
		return invoiceConfigSeederError, false
	} else {
		//tx.Table(utils.GetTableSchema(service.TenantId, tables.AccountGroups)).AutoMigrate(&models.AccountGroup{})
		if service.getModelCount(utils.GetTableSchema(service.TenantId, tables.InvoiceConfigs), service.TenantId) == 0 {
			for i := 0; i < len(invoiceConfigs); i++ {

				err := tx.Model(&models.InvoiceConfig{}).Create(&invoiceConfigs[i]).Error
				if err != nil {
					schemaHelper.Rollback(tx)
					utils.Log("error", err.Error())
					return err, false
				}
			}
		}
	}

	//seedsHistory := models.SeedHistory{}
	//
	//err := tx.Table(utils.GetTableSchema(service.TenantId, tables.SeedHistories)).Save(&seedsHistory).Error
	//if err != nil {
	//	tx.Rollback()
	//	utils.Log("error", err.Error())
	//	return err, false
	//}
	schemaHelper.Commit(tx)
	return nil, true
}

// create partition per tenant id
func (service *SeederService) createPartitionTableForTenant(from time.Time, to time.Time) {
	//db := service.DB
	//fmt.Println("start to create partition for journals and transactions")
	//tables := enums.NewTables()
	//
	//transactionsTbl := utils.GetTableSchema(service.TenantId, tables.Transactions)
	//journalsTbl := utils.GetTableSchema(service.TenantId, tables.Journals)
	//
	//journalsPartition := fmt.Sprintf("journals_%d", 1)
	//transactionsPartition := fmt.Sprintf("journals_%d", 1)
	//
	//q1 := db.Exec(fmt.Sprintf(queries.CrateTransactionTablePartitionQuery, transactionsPartition, transactionsTbl, from, to))
	//
	//if q1.Error != nil {
	//	utils.Log("error", q1.Error)
	//}
	//
	//q2 := db.Exec(fmt.Sprintf(queries.CreateJournalTablePartitionQuery, journalsPartition, journalsTbl, from, to))
	//
	//if q2.Error != nil {
	//	utils.Log("error", q2.Error)
	//}
}

/**
* set value to postgres tables sequences .
* @param sequenceTableName
* @param model
* @param gorm db
* @param substituteValue
 */
func setTableSequence(sequenceTableName string, model interface{}, db *gorm.DB, substituteValue int) {
	//// sequence default value
	//sequenceValue := 0
	//
	//// get max id from database and set sequenceValue field equal to max id
	//scanError := db.Model(model).Select("max(id)").Row().Scan(&sequenceValue)
	//
	//// check error
	//if scanError != nil {
	//	// if there was an error , set sequenceValue equal to substituteValue
	//	sequenceValue = substituteValue
	//	utils.Log("error", scanError.Error())
	//}
	//
	//if sequenceValue <= 0 {
	//	sequenceValue = 1
	//}
	//
	//// this query sets sequence number to CurrentValue column in postgres tables sequences
	//query := fmt.Sprintf(`SELECT setval('%s', %d, true);`, string(sequenceTableName), sequenceValue)
	//queryExec := db.Exec(query)
	//
	//if queryExec.Error != nil {
	//	utils.Log("error", queryExec.Error)
	//}
}

func (service *SeederService) getModelCount(tbl string, tenantId int64) int64 {
	var count int64 = 0
	service.DB.Table(tbl).Count(&count)
	return count
}

func applyMemberPassword(member *models.Member) error {
	if strings.TrimSpace(member.Password) == "" {
		return nil
	}
	hash, err := utils.HashPassword(member.Password)
	if err != nil {
		return err
	}
	member.PasswordHash = hash
	member.Password = ""
	return nil
}

func syncMemberPassword(tx *gorm.DB, member *models.Member, password string) error {
	if member == nil || member.ID == 0 || strings.TrimSpace(password) == "" {
		return nil
	}
	if member.PasswordHash != "" && utils.CheckPassword(member.PasswordHash, password) {
		return nil
	}
	hash, err := utils.HashPassword(password)
	if err != nil {
		return err
	}
	return tx.Model(&models.Member{}).Where("id = ?", member.ID).Update("password_hash", hash).Error
}
