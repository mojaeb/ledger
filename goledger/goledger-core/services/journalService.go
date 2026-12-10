package services

import (
	"encoding/json"
	"fmt"
	"github.com/pkg/errors"
	"github.com/shopspring/decimal"
	"goledger/commons"
	"goledger/config"
	coreCommons "goledger/goledger-core/commons"
	"goledger/goledger-core/database"
	"goledger/goledger-core/enums"
	"goledger/goledger-core/error_messages"
	"goledger/goledger-core/models"
	"goledger/goledger-core/schemaHelper"
	"goledger/goledger-core/validators"
	"goledger/helpers"
	"goledger/utils"
	"gorm.io/gorm"
	"strings"
	"time"
)

type JournalService struct {
	DB        *gorm.DB
	validator *validators.JournalValidator
}

var (
	pdfFile   = "pdf"
	excelFile = "excel"
)

func NewJournalService(db *gorm.DB) *JournalService {
	if db == nil {
		dbTmp, err := database.GetConnection()
		if err != nil {
			utils.Log("error", err.Error())
		} else {
			db = dbTmp

		}
	}

	validator := validators.JournalValidator{}

	return &JournalService{DB: db, validator: &validator}
}

func (service *JournalService) CreateByExternalCode(journal models.Journal, tx *gorm.DB) (*models.Journal, error) {
	//	journalsTbl := utils.GetTableSchema(journal.TenantId, tables.Journals)
	//	transactionsTbl := utils.GetTableSchema(journal.TenantId, tables.Transactions)
	//	extraAccountsTbl := utils.GetTableSchema(journal.TenantId, tables.ExtraAccounts)
	journalTypes := enums.JournalTypes()
	//db := service.DB

	//db.NamingStrategy = &schema.NamingStrategy{TablePrefix: utils.GetSchemaPrefix(journal.TenantId)}

	shoudlCompleteTX := false
	if tx == nil {
		tx = schemaHelper.Start(service.DB, journal.TenantId)
		shoudlCompleteTX = true
	}

	extraAccountService := NewExtraAccountService(tx)
	extraAccountTypeService := NewExtraAccountTypeService(tx)

	if journal.Datetime == nil || journal.Datetime.IsZero() {
		now := time.Now()
		journal.Datetime = &now
	}

	if err := EnsurePeriodOpen(tx, journal.BookID, *journal.Datetime, journal.Type); err != nil {
		if shoudlCompleteTX {
			schemaHelper.Rollback(tx)
		}
		return nil, err
	}

	if journal.Type == 0 {
		journal.Type = journalTypes.NormalJournal
	}
	date := journal.Datetime.UTC()
	journal.Datetime = &date

	// check journal hs a book id
	if journal.BookID != 0 {
		bookService := NewBookService(tx)
		book := bookService.FindById(journal.BookID, journal.TenantId)
		// check journal's datetime is between book's startDate and endDate

		if book.ID == 0 {

			err := errors.New(error_messages.BookNotFound)

			if shoudlCompleteTX == true {
				schemaHelper.Rollback(tx)
			}
			utils.Log("error", err.Error())
			return nil, err

		}
		if book.PeriodState == "opening" && journal.Type != journalTypes.StartJournal {
			if shoudlCompleteTX {
				schemaHelper.Rollback(tx)
			}
			return nil, ErrOpeningPeriodNotFinalized
		}
		date := journal.Datetime.Truncate(24 * time.Hour)
		book.StartDate = book.StartDate.Truncate(24 * time.Hour)
		book.EndDate = book.EndDate.Truncate(24 * time.Hour)
		if date.After(book.EndDate) || date.Before(book.StartDate) {
			//message := fmt.Sprintf("journalDateTimeError|%s|%s|%s", ptime.New(*journal.Datetime).Format(config.JalaliDateTimeFormat), ptime.New(book.StartDate).Format(config.JalaliDateTimeFormat), ptime.New(book.EndDate).Format(config.JalaliDateTimeFormat))
			err := errors.New(error_messages.JournalDateTimeError)

			if shoudlCompleteTX == true {
				schemaHelper.Rollback(tx)
			}
			utils.Log("error", err.Error())
			return nil, err

		}
		if book.PeriodState == "running" && book.OpeningDate != nil && date.Before(book.OpeningDate.UTC().Truncate(24*time.Hour)) {
			if shoudlCompleteTX {
				schemaHelper.Rollback(tx)
			}
			return nil, ErrBeforeOpeningDate
		}
	}

	err := service.validator.Validate(&journal)
	if err != nil {
		if shoudlCompleteTX == true {
			schemaHelper.Rollback(tx)
		}
		utils.Log("error", err.Error())
		return nil, err
	} else {

		journal.Status = enums.JournalStatuses().PENDING
		journal.Approved = false
		var accountIds []uint64

		accountService := NewAccountService(tx)
		extraAccountsHistory := make(map[string]*models.ExtraAccount)

		for i := range journal.Transactions {

			account := accountService.FindByCode(int(journal.Transactions[i].DefaultAccountID), uint64(journal.TenantId))
			if account != nil && account.ID > 0 {
				journal.Transactions[i].DefaultAccountID = account.ID
				journal.Transactions[i].GeneralAccountID = account.ParentID
				accountIds = append(accountIds, account.ID)
			} else {
				err = errors.New(error_messages.AccountNotFound)
				if shoudlCompleteTX == true {
					schemaHelper.Rollback(tx)
				}
				utils.Log("error", err.Error())
				return nil, err

			}

			var accountParentTransactionsCount int64 = 0

			if account.ParentID != 0 {
				err = tx.Model(&models.Transaction{}).Where("default_account_id=?", account.ParentID).Count(&accountParentTransactionsCount).Error
				if err != nil {
					if shoudlCompleteTX == true {
						schemaHelper.Rollback(tx)
					}
					utils.Log("error", err.Error())
					return nil, err
				}
			}

			if accountParentTransactionsCount > 0 {
				err = errors.New(error_messages.ParentHasJournal)

				if shoudlCompleteTX == true {
					schemaHelper.Rollback(tx)
				}
				utils.Log("error", err.Error())
				return nil, err

			} else if account.HasChildren {
				err = errors.New(error_messages.AccountHasChildren)

				if shoudlCompleteTX == true {
					schemaHelper.Rollback(tx)
				}
				utils.Log("error", err.Error())
				return nil, err

			}

			if journal.Transactions[i].ExternalCode != nil {

				var extraIds []int

				externalCode := journal.Transactions[i].ExternalCode
				extraAccountType := extraAccountTypeService.FindByCode(externalCode.Type, uint64(journal.TenantId))
				var code int
				if extraAccountType != nil && extraAccountType.ID > 0 {
					err := tx.Model(&models.ExtraAccount{}).Select("COALESCE(MAX(code),0)").Where("extra_account_type_id=? and deleted_at is null", extraAccountType.ID).Row().Scan(&code)
					if err != nil {
						if shoudlCompleteTX == true {
							schemaHelper.Rollback(tx)
						}
						utils.Log("error", err.Error())
						return nil, err
					}
				} else {
					err = errors.New(fmt.Sprintf("%s|%d", error_messages.AccountGroupNotFoundWithCode, externalCode.Type))
					if shoudlCompleteTX == true {
						schemaHelper.Rollback(tx)
					}
					utils.Log("error", err.Error())
					return nil, err
				}

				var extraAccount *models.ExtraAccount
				if extraAccountsHistory[externalCode.Code] == nil {
					extraAccount = extraAccountService.FindByExternalCode(externalCode.Code, extraAccountType.ID, uint64(journal.TenantId))
				} else {
					extraAccount = extraAccountsHistory[externalCode.Code]
				}

				if extraAccount == nil || extraAccount.ID == 0 {

					exType := NewExtraAccountTypeService(tx).FindByCode(externalCode.Type, uint64(journal.TenantId))
					if code == 0 {
						tmpCode := fmt.Sprintf("%02d00000", exType.Code)
						code64, _ := utils.ConvertStringToInt(tmpCode)
						code = int(code64)
					}
					code = code + 1

					codeStr := fmt.Sprintf("%d", code)

					extraAccountCodeMaxLength := config.ExtraAccountTypeCodeLength + config.ExtraAccountsCodeLength
					if len(codeStr) > extraAccountCodeMaxLength {
						err = errors.Errorf("%s|%d", error_messages.ExtraAccountCodeLenError, extraAccountCodeMaxLength)
						if shoudlCompleteTX == true {
							schemaHelper.Rollback(tx)
						}
						utils.Log("error", err.Error())
						return nil, err
					}
					externalCode.Name = utils.RemoveInvalidUnicodeCharacters(externalCode.Name)
					extraAccount := models.ExtraAccount{
						Name:               externalCode.Name,
						Code:               code,
						Status:             "active",
						ExternalCode:       externalCode.Code,
						ExtraAccountTypeId: exType.ID,
						Meta:               externalCode.Meta,
					}

					extraIds = append(extraIds, int(extraAccount.ExtraAccountTypeId))
					err = tx.Model(&models.ExtraAccount{}).Create(&extraAccount).Error
					if err != nil {
						if shoudlCompleteTX == true {
							schemaHelper.Rollback(tx)
						}
						utils.Log("error", err.Error())
						return nil, err
					}

					if extraAccountsHistory[extraAccount.ExternalCode] == nil {
						extraAccountsHistory[extraAccount.ExternalCode] = &extraAccount
					}

					exId := extraAccount.ID

					journal.Transactions[i].ExtraAccountID = exId
					//extraIds = append(extraIds, int(exType.ID))
					if accountService.HasRelationWithExtraAccountType(int(account.ID), int(exType.ID), journal.TenantId) == false {
						err = accountService.AddExtraAccountType(account.ID, int(journal.TenantId), []uint64{exType.ID})
						if err != nil {
							if shoudlCompleteTX == true {
								schemaHelper.Rollback(tx)
							}
							utils.Log("error", err.Error())
							return nil, err
						}
					}

				} else {

					if strings.TrimSpace(externalCode.Name) != strings.TrimSpace(extraAccount.Name) {
						externalCode.Name = utils.RemoveInvalidUnicodeCharacters(externalCode.Name)
						err = tx.Model(&models.ExtraAccount{}).Where("id=? ", extraAccount.ID).Select("Name").Updates(&models.ExtraAccount{Name: externalCode.Name}).Error
						if err != nil {
							if shoudlCompleteTX == true {
								schemaHelper.Rollback(tx)
							}
							utils.Log("error", err.Error())
							return nil, err
						}
					}
					extraIds = append(extraIds, int(extraAccount.ExtraAccountTypeId))

					if accountService.HasRelationWithExtraAccountType(int(account.ID), int(extraAccount.ExtraAccountTypeId), journal.TenantId) == false {
						err = accountService.AddExtraAccountType(account.ID, int(journal.TenantId), []uint64{extraAccount.ExtraAccountTypeId})
						if err != nil {
							if shoudlCompleteTX == true {
								schemaHelper.Rollback(tx)
							}
							utils.Log("error", err.Error())
							return nil, err
						}
					}
					journal.Transactions[i].ExtraAccountID = extraAccount.ID
				}
			} else {

				if journal.Transactions[i].ExtraAccountID != 0 {

					extraAccount := extraAccountService.FindByCode(int(journal.Transactions[i].ExtraAccountID), uint64(journal.TenantId))

					if extraAccount != nil && extraAccount.ID > 0 {
						journal.Transactions[i].ExtraAccountID = extraAccount.ID
						if accountService.HasRelationWithExtraAccountType(int(account.ID), int(extraAccount.ExtraAccountTypeId), journal.TenantId) == false {
							err = accountService.AddExtraAccountType(account.ID, int(journal.TenantId), []uint64{extraAccount.ExtraAccountTypeId})
							if err != nil {
								if shoudlCompleteTX == true {
									schemaHelper.Rollback(tx)
								}
								utils.Log("error", err.Error())
								return nil, err
							}
						}
					} else {
						err = errors.New(error_messages.ExtraAccountNotFound)

						if shoudlCompleteTX == true {
							schemaHelper.Rollback(tx)
						}
						utils.Log("error", err.Error())
						return nil, err

					}
				}

			}

			date := journal.Transactions[i].Datetime.UTC()
			journal.Transactions[i].Datetime = &date

		}
		seq := 0

		err = tx.Model(&models.Journal{}).Select(" COALESCE(MAX(seq),0)").Where(" book_id=?", journal.BookID).Row().Scan(&seq)
		//	err = tx.Raw(" select currval('journals_id_seq');").Scan(&seq).Error
		if err != nil {
			if shoudlCompleteTX == true {
				schemaHelper.Rollback(tx)
			}
			utils.Log("error", err.Error())
			return nil, err
		}

		journal.Seq = seq + 1
		// check query error .

		query := tx.Model(&models.Journal{}).Save(&journal)
		if query.Error != nil {
			if shoudlCompleteTX == true {
				schemaHelper.Rollback(tx)
			}
			utils.Log("error", query.Error.Error())
			return nil, query.Error
		}
		if shoudlCompleteTX == true {
			schemaHelper.Commit(tx)
		}

		//go accountService.UpdateBalance(uint64(journal.TenantId), accountIds, journal.BookID)

		return &journal, nil
	}
}

// create journal .
func (service *JournalService) Create(journal models.Journal, tx *gorm.DB) (*models.Journal, error) {
	journalTypes := enums.JournalTypes()

	//journalsTbl := utils.GetTableSchema(journal.TenantId, tables.Journals)
	//transactionsTbl := utils.GetTableSchema(journal.TenantId, tables.Transactions)
	//extraAccountTypesAccountsTbl := utils.GetTableSchema(journal.TenantId, tables.ExtraAccountTypesAccountsRelations)

	//setting := models.Setting{}

	commitTx := false
	if tx == nil {
		//tx = service.DB.Begin()
		tx = schemaHelper.Start(service.DB, journal.TenantId)
		commitTx = true
	}
	{
		checkDate := time.Now()
		if journal.Datetime != nil && !journal.Datetime.IsZero() {
			checkDate = *journal.Datetime
		}
		if err := EnsurePeriodOpen(tx, journal.BookID, checkDate, journal.Type); err != nil {
			if commitTx {
				schemaHelper.Rollback(tx)
			}
			return nil, err
		}
	}
	settingService := NewSettingService(tx)
	setting, err := settingService.FindByTenantId(uint(journal.TenantId))
	if err != nil {
		if commitTx == true {
			schemaHelper.Rollback(tx)
		}
		utils.Log("error", err.Error())
		return nil, err
	}
	//err := tx.Model(&models.Setting{}).First(&setting).Error
	//
	//if err != nil {
	//	if commitTx == true {
	//		schemaHelper.Rollback(tx)
	//	}
	//	return nil, err
	//
	//}

	//db := service.DB

	defer func() {
		if r := recover(); r != nil {
			//tx.Rollback()
			if commitTx == true {
				schemaHelper.Rollback(tx)
			}
			return
		}
	}()

	if journal.Datetime.IsZero() {
		now := time.Now()
		journal.Datetime = &now
	}

	if journal.Type == 0 {
		journal.Type = journalTypes.NormalJournal
	}
	date := journal.Datetime.UTC()
	journal.Datetime = &date

	// check journal hs a book id
	if journal.BookID != 0 {
		bookService := NewBookService(tx)
		book := bookService.FindById(journal.BookID, journal.TenantId)
		//	var book models.Book
		//	err := tx.Model(&models.Book{}).Where("id=?", journal.BookID).Find(&book).Error
		// check journal's datetime is between book's startDate and endDate
		if err != nil {
			if commitTx == true {
				schemaHelper.Rollback(tx)
			}
			return nil, err
		}
		if book.ID == 0 {
			if commitTx == true {
				schemaHelper.Rollback(tx)
			}
			return nil, errors.New(error_messages.BookNotFound)
		}
		if book.PeriodState == "opening" && journal.Type != journalTypes.StartJournal {
			if commitTx == true {
				schemaHelper.Rollback(tx)
			}
			return nil, ErrOpeningPeriodNotFinalized
		}

		date := journal.Datetime.Truncate(24 * time.Hour)
		book.StartDate = book.StartDate.Truncate(24 * time.Hour)
		book.EndDate = book.EndDate.Truncate(24 * time.Hour)
		if date.After(book.EndDate) || date.Before(book.StartDate) {
			if commitTx == true {
				schemaHelper.Rollback(tx)
			}
			//message := fmt.Sprintf("journalDateTimeError|%s|%s|%s", ptime.New(*journal.Datetime).Format(config.JalaliDateTimeFormat), ptime.New(book.StartDate).Format(config.JalaliDateTimeFormat), ptime.New(book.EndDate).Format(config.JalaliDateTimeFormat))

			return nil, errors.New(error_messages.JournalDateTimeError)
		}
		if book.PeriodState == "running" && book.OpeningDate != nil && date.Before(book.OpeningDate.UTC().Truncate(24*time.Hour)) {
			if commitTx {
				schemaHelper.Rollback(tx)
			}
			return nil, ErrBeforeOpeningDate
		}
	}
	var inventorySheets []*models.InventorySheet

	// prevent to persist opening journal more than one .
	if journal.Type == journalTypes.StartJournal {

		var openingJournalsCount int64 = 0
		err := tx.Model(&models.Journal{}).
			Where("type=? AND book_id = ? ", journalTypes.StartJournal, journal.BookID).
			Count(&openingJournalsCount).Error
		if err != nil {
			if commitTx == true {
				schemaHelper.Rollback(tx)
			}
			utils.Log("error", err.Error())
			return nil, err
		}
		if openingJournalsCount > 0 {
			//tx.Rollback()
			if commitTx == true {
				schemaHelper.Rollback(tx)
			}
			return nil, errors.New(error_messages.StartJournalExists)
		}

	}
	//// prevent to persist closing journal more than one .
	//if journal.Type == journalTypes.EndJournal {
	//
	//	var closingJournalsCount int64 = 0
	//
	//	err = tx.Model(&models.Journal{}).
	//		Where("type=? AND book_id=? ", journalTypes.EndJournal, journal.BookID).
	//		Count(&closingJournalsCount).Error
	//	if err != nil {
	//		if commitTx == true {
	//			schemaHelper.Rollback(tx)
	//		}
	//		utils.Log("error", err.Error())
	//		return nil, err
	//	}
	//	if closingJournalsCount > 0 {
	//		//tx.Rollback()
	//		if commitTx == true {
	//			schemaHelper.Rollback(tx)
	//		}
	//		return nil, errors.New(error_messages.ClosingJournalExists)
	//	}
	//}

	err = service.validator.Validate(&journal)
	if err != nil {
		//tx.Rollback()
		if commitTx == true {
			schemaHelper.Rollback(tx)
		}
		utils.Log("error", err.Error())
		return nil, err
	} else {

		if journal.Status == "" {
			journal.Status = enums.JournalStatuses().PENDING
			journal.Approved = false
		}
		var accountIds []uint64
		//journal.transactions

		seq := 0
		err = tx.Model(&models.Journal{}).Select(" COALESCE(MAX(seq), 0)").Where(" book_id=?", journal.BookID).Row().Scan(&seq)
		if err != nil {
			if commitTx == true {
				schemaHelper.Rollback(tx)
			}
			utils.Log("error", err.Error())
			return nil, err
		}

		journal.Seq = seq + 1
		// check query error .
		transactions := journal.Transactions
		journal.Transactions = nil
		query := tx.Model(&models.Journal{}).Create(&journal)
		if query.Error != nil {
			if commitTx == true {
				schemaHelper.Rollback(tx)
			}
			utils.Log("error", query.Error.Error())
			return nil, query.Error
		}
		journal.Transactions = transactions
		//transactionService := NewTransactionService(nil)
		for i := range journal.Transactions {
			journal.Transactions[i].BookID = journal.BookID
			journal.Transactions[i].JournalID = journal.ID
			journal.Transactions[i].Datetime = journal.Datetime
			account := models.Account{}
			err = tx.Model(&models.Account{}).Where("id=?", journal.Transactions[i].DefaultAccountID).Find(&account).Error
			if err != nil {
				if commitTx == true {
					schemaHelper.Rollback(tx)
				}

				utils.Log("error", err.Error())
				return nil, err
			}
			if account.ID == 0 {
				//tx.Rollback()
				if commitTx == true {
					schemaHelper.Rollback(tx)
				}
				return nil, errors.New(error_messages.AccountNotFound)
			}

			var accountParentTransactionsCount int64 = 0

			if account.ParentID != 0 {
				err = tx.Model(&models.Transaction{}).Where("default_account_id=?", account.ParentID).Count(&accountParentTransactionsCount).Error
				if err != nil {
					if commitTx == true {
						schemaHelper.Rollback(tx)
					}

					utils.Log("error", err.Error())
					return nil, err
				}
			}

			if accountParentTransactionsCount > 0 {
				//	tx.Rollback()
				if commitTx == true {
					schemaHelper.Rollback(tx)
				}
				return nil, errors.New(error_messages.ParentHasJournal)
			} else if account.HasChildren {
				//tx.Rollback()
				if commitTx == true {
					schemaHelper.Rollback(tx)
				}
				return nil, errors.New(error_messages.AccountHasChildren)
			}

			var extraAccount models.ExtraAccount
			if journal.Type == journalTypes.StartJournal && hasOpeningInventory(journal.Transactions[i]) &&
				(account.Code != setting.InventoryAccountcode || journal.Transactions[i].ExtraAccountID == 0) {
				if commitTx {
					schemaHelper.Rollback(tx)
				}
				return nil, errors.New("opening inventory must use the configured inventory account and a product account")
			}
			if journal.Transactions[i].ExtraAccountID != 0 {

				err = tx.Model(&models.ExtraAccount{}).Where("id=?", journal.Transactions[i].ExtraAccountID).Find(&extraAccount).Error
				if err != nil {
					if commitTx == true {
						schemaHelper.Rollback(tx)
					}

					utils.Log("error", err.Error())
					return nil, err
				}
				if extraAccount.ID == 0 {
					if commitTx == true {
						schemaHelper.Rollback(tx)
					}
					err := errors.New(error_messages.ExtraAccountNotFound)
					utils.Log("error", err.Error())
					return nil, err
				}
				if extraAccount.IsBlacklisted && journal.Type == journalTypes.NormalJournal && !journal.IsAutomatic {
					if commitTx {
						schemaHelper.Rollback(tx)
					}
					return nil, ErrPersonBlacklisted
				}

				//
				// Inventory sheet
				//
				if journal.Type == enums.JournalTypes().StartJournal {
					if setting.InventoryAccountcode == account.Code {
						inventorySheets, err = makeInventorySheets(journal.Transactions[i], tx, &extraAccount, inventorySheets, nil)
						if err != nil {
							if commitTx == true {
								schemaHelper.Rollback(tx)
							}
							utils.Log("error", err.Error())
							return nil, err
						}
					}
				}
				//
				// End of inventory sheet
				//

			}

			journal.Transactions[i].DefaultAccountID = account.ID
			journal.Transactions[i].GeneralAccountID = account.ParentID
			journal.Transactions[i].JournalID = journal.ID

			date := journal.Transactions[i].Datetime.UTC()
			journal.Transactions[i].Datetime = &date

			///
			/// Cheque if transaction has cheque then save it
			///
			cheque, err := insertCheque(journal.Transactions[i], &account, &extraAccount, setting, tx)
			if err != nil {
				if commitTx == true {
					schemaHelper.Rollback(tx)
				}
				utils.Log("error", err.Error())
				return nil, err
			}
			if cheque != nil {
				journal.Transactions[i].Meta = &coreCommons.JSONB{"cheque": cheque}
			}
			///
			/// End of cheque process
			///

			transactionTx := tx.Model(&models.Transaction{}).Create(&journal.Transactions[i])
			if transactionTx.Error != nil {
				//	tx.Rollback()
				if commitTx == true {
					schemaHelper.Rollback(tx)
				}
				utils.Log("error", transactionTx.Error)
				return nil, transactionTx.Error
			}

			accountIds = append(accountIds, account.ID)
		}

		if inventorySheets != nil && len(inventorySheets) > 0 {
			if err := service.replaceOpeningInventorySheets(tx, &journal, inventorySheets); err != nil {
				if commitTx {
					schemaHelper.Rollback(tx)
				}
				return nil, err
			}
		}

		if commitTx == true {
			//tx.Commit()
			schemaHelper.Commit(tx)
		}
		//	go accountService.UpdateBalance(uint64(journal.TenantId), accountIds, journal.BookID)

		return &journal, nil
	}
}

func makeInventorySheets(
	transaction *models.Transaction,
	tx *gorm.DB, extraAccount *models.ExtraAccount,
	inventorySheets []*models.InventorySheet,
	originalTransaction *models.Transaction) ([]*models.InventorySheet, error) {

	if originalTransaction != nil {
		//recordOrgModel, err := castInventory(*originalTransaction.Meta)
		//if err != nil {
		//	return nil, err
		//}

		productIdOrg, err := castProductId(*originalTransaction.ExtraAccount.Meta)
		if err != nil {
			return nil, err
		}

		var lastCalculatedTime time.Time
		err = tx.Model(&models.Product{}).Where("id=?", productIdOrg).Select("LastCostCalculation").
			Scan(&lastCalculatedTime).Error
		if err != nil {
			return nil, err
		}

		if !lastCalculatedTime.IsZero() {
			transaction = originalTransaction
			return inventorySheets, nil
		}

	}

	if transaction == nil {
		return inventorySheets, nil
	}

	if transaction.Meta == nil {
		return inventorySheets, nil
	}

	recordModel, err := castInventory(*transaction.Meta)
	if err != nil {
		return nil, err
	}
	if recordModel == nil {
		return inventorySheets, nil
	}
	if recordModel.Quantity <= 0 || recordModel.UnitCostAmount <= 0 || recordModel.WarehouseId == 0 {
		return nil, errors.New("opening inventory requires a warehouse, positive quantity and positive unit cost")
	}
	value := decimal.NewFromFloat(recordModel.UnitCostAmount).Mul(decimal.NewFromFloat(recordModel.Quantity))
	debit := decimal.NewFromFloat(transaction.Debit)
	if transaction.Credit != 0 || (!debit.Equal(value.Round(0)) && !debit.Equal(value)) {
		return nil, errors.New("opening inventory line must debit its inventory value")
	}
	var warehouse models.Warehouse
	if err := tx.First(&warehouse, recordModel.WarehouseId).Error; err != nil {
		return nil, err
	}
	if extraAccount.Meta == nil {
		return nil, errors.New("opening inventory requires a product account")
	}

	productId, err := castProductId(*extraAccount.Meta)
	if err != nil {
		return nil, err
	}
	if productId <= 0 {
		return nil, errors.New("opening inventory requires a product account")
	}

	//if productId > 0 {
	//	var lastCalculatedTime time.Time
	//	err = tx.Model(&models.Product{}).Where("id=?", productId).Select("LastCostCalculation").
	//		Scan(&lastCalculatedTime).Error
	//	if err != nil {
	//		return nil, err
	//	}
	//
	//	if !lastCalculatedTime.IsZero() {
	//		transaction = originalTransaction
	//		return inventorySheets, nil
	//	}
	//} else {
	//	return inventorySheets, nil
	//}

	var sheetType models.InventorySheetType

	err = tx.Model(&models.InventorySheetType{}).Where("category = ?", models.InventorySheetTypeOpening).Limit(1).Scan(&sheetType).Error
	if err != nil {
		return nil, err
	}
	if sheetType.ID == 0 {
		return nil, errors.New("opening inventory sheet type is missing")
	}

	if sheetType.ID > 0 {
		var product models.Product
		err = tx.Model(&models.Product{}).Find(&product, productId).Error
		if err != nil {
			return nil, err
		}
		if product.ID == 0 || product.IsService {
			return nil, errors.New("opening inventory requires a stock product")
		}
		{

			inventoryRecord := &models.InventoryRecord{
				WarehouseId:     recordModel.WarehouseId,
				BookId:          transaction.BookID,
				CostAmount:      transaction.Debit,
				CostUnitAmount:  recordModel.UnitCostAmount,
				UnitAmount:      recordModel.UnitCostAmount,
				CostCalculated:  true,
				ProductId:       product.ID,
				Amount:          transaction.Debit,
				UnitId:          product.UnitId,
				UnitRatio:       product.UnitRatio,
				BigUnitId:       product.BigUnitId,
				QuantityUnit:    recordModel.Quantity,
				Description:     fmt.Sprintf("موجودی ابتدای دوره %s ", product.Title),
				InventoryEffect: sheetType.Effect,
				DateTime:        transaction.Datetime,
			}

			found := false
			for _, sheet := range inventorySheets {
				if sheet.WarehouseId == recordModel.WarehouseId {
					sheet.Records = append(sheet.Records, inventoryRecord)
					found = true
				}
			}
			if !found {
				inventorySheet := &models.InventorySheet{
					BookId:      transaction.BookID,
					WarehouseId: recordModel.WarehouseId,
					IsAutomatic: true,
					JournalId:   transaction.JournalID,
					DateTime:    transaction.Datetime,
					SheetTypeId: sheetType.ID,
					//	SheetType: &sheetType,
					InventoryEffect: sheetType.Effect,
					Description:     "موجودی ابتدای دوره",
				}
				inventorySheet.Records = append(inventorySheet.Records, inventoryRecord)
				inventorySheets = append(inventorySheets, inventorySheet)
			}

		}
	}

	return inventorySheets, nil
}

func (service *JournalService) replaceOpeningInventorySheets(tx *gorm.DB, journal *models.Journal, sheets []*models.InventorySheet) error {
	openingTypes := tx.Model(&models.InventorySheetType{}).Select("id").Where("category = ?", models.InventorySheetTypeOpening)
	var existingIDs []uint64
	if err := tx.Model(&models.InventorySheet{}).
		Where("journal_id = ? AND book_id = ? AND sheet_type_id IN (?)", journal.ID, journal.BookID, openingTypes).
		Pluck("id", &existingIDs).Error; err != nil {
		return err
	}
	if len(existingIDs) == 0 && len(sheets) == 0 {
		return nil
	}
	var calculated int64
	if err := tx.Model(&models.InventoryRecord{}).
		Joins("JOIN inventory_sheets ON inventory_sheets.id = inventory_records.inventory_sheet_id").
		Where("inventory_records.cost_calculated AND inventory_sheets.book_id = ? AND inventory_sheets.deleted_at IS NULL AND inventory_sheets.sheet_type_id NOT IN (?)", journal.BookID, openingTypes).
		Count(&calculated).Error; err != nil {
		return err
	}
	if calculated > 0 {
		return errors.New(error_messages.CanNotUpdateTransactionAfterCostAmountCalculation)
	}
	affected := make(map[uint64]bool)
	for _, sheet := range sheets {
		for _, record := range sheet.Records {
			affected[record.ProductId] = true
		}
	}
	if len(existingIDs) > 0 {
		var removedProductIDs []uint64
		if err := tx.Model(&models.InventoryRecord{}).Where("inventory_sheet_id IN ?", existingIDs).
			Pluck("product_id", &removedProductIDs).Error; err != nil {
			return err
		}
		for _, id := range removedProductIDs {
			affected[id] = true
		}
		if err := tx.Where("inventory_sheet_id IN ?", existingIDs).Delete(&models.InventoryRecord{}).Error; err != nil {
			return err
		}
		if err := tx.Delete(&models.InventorySheet{}, existingIDs).Error; err != nil {
			return err
		}
	}
	for id := range affected {
		var quantity float64
		if err := tx.Model(&models.InventoryRecord{}).
			Select("COALESCE(SUM(quantity * inventory_effect), 0)").
			Where("book_id = ? AND product_id = ?", journal.BookID, id).Row().Scan(&quantity); err != nil {
			return err
		}
		if err := tx.Model(&models.Product{}).Where("id = ?", id).Update("inventory", quantity).Error; err != nil {
			return err
		}
	}
	inventoryService := NewInventoryService(service.DB)
	for _, sheet := range sheets {
		if _, err := inventoryService.Create(sheet, journal.TenantId, tx, true, false); err != nil {
			return err
		}
	}
	return nil
}

func deleteCheque(transaction *models.Transaction, tx *gorm.DB) error {
	if transaction != nil && transaction.Meta != nil {
		cheque, err := castCheque(*transaction.Meta)
		if err != nil {
			return err
		}
		if cheque != nil {
			if cheque.ChequeNumber != "" && cheque.ID > 0 {

				var originalCheque models.Cheque
				err = tx.Model(&models.Cheque{}).Find(&originalCheque, "id=?", cheque.ID).Error
				if err != nil {
					return err
				} else if originalCheque.ID == cheque.ID && cheque.ChequeStatus != models.ChequeReceived {
					err = errors.New(error_messages.UpdateChequeNotAllowed)
					return err
				}
				if originalCheque.ChequeLeafID != nil {
					if err := tx.Model(&models.ChequeLeaf{}).
						Where("id = ? AND cheque_id = ?", *originalCheque.ChequeLeafID, originalCheque.ID).
						Updates(map[string]interface{}{"status": "unused", "cheque_id": nil}).Error; err != nil {
						return err
					}
				}
				var journalIds []uint64
				err = tx.Model(&models.ChequeHistory{}).
					Where("cheque_id=? and journal_id <> ?", cheque.ID, transaction.JournalID).
					Pluck("journal_id", &journalIds).Error
				if err != nil {
					return err
				}
				if err := ensureJournalsMutable(tx, journalIds); err != nil {
					return err
				}

				err = tx.Delete(&models.Transaction{}, "journal_id in (?)", journalIds).Error
				if err != nil {
					return err
				}

				err = tx.Delete(&models.Journal{}, "id in (?)", journalIds).Error
				if err != nil {
					return err
				}

				err = tx.Delete(&models.ChequeHistory{}, "cheque_id= ?", cheque.ID).Error
				if err != nil {
					return err
				}
				err = tx.Delete(&models.Cheque{}, "id= ?", cheque.ID).Error
				if err != nil {
					return err
				}
			}

		}
	}

	return nil

}

func insertCheque(transaction *models.Transaction, account *models.Account, extraAccount *models.ExtraAccount, setting *models.Setting, tx *gorm.DB) (*models.Cheque, error) {
	if transaction != nil && transaction.Meta != nil {
		cheque, err := castCheque(*transaction.Meta)
		if err != nil {

			return nil, err
		}
		var person models.ExtraAccount
		if extraAccount != nil && cheque != nil {
			if cheque.ChequeNumber != "" && cheque.ID > 0 {

				var originalCheque models.Cheque
				err = tx.Model(&models.Cheque{}).Find(&originalCheque, "id=?", cheque.ID).Error
				if err != nil {
					return nil, err
				} else if originalCheque.ID == cheque.ID && cheque.ChequeStatus != models.ChequeReceived {
					err = errors.New(error_messages.UpdateChequeNotAllowed)
					return nil, err
				}
				if originalCheque.ChequeLeafID != nil {
					if err := tx.Model(&models.ChequeLeaf{}).
						Where("id = ? AND cheque_id = ?", *originalCheque.ChequeLeafID, originalCheque.ID).
						Updates(map[string]interface{}{"status": "unused", "cheque_id": nil}).Error; err != nil {
						return nil, err
					}
				}
				var journalIds []uint64

				err = tx.Model(&models.ChequeHistory{}).
					Where("cheque_id=? and journal_id <> ?", cheque.ID, transaction.JournalID).
					Pluck("journal_id", &journalIds).Error
				if err != nil {
					return nil, err
				}
				if err := ensureJournalsMutable(tx, journalIds); err != nil {
					return nil, err
				}

				err = tx.Delete(&models.Transaction{}, "journal_id in (?)", journalIds).Error
				if err != nil {
					return nil, err
				}

				err = tx.Delete(&models.Journal{}, "id in (?)", journalIds).Error
				if err != nil {
					return nil, err
				}

				err = tx.Delete(&models.ChequeHistory{}, "cheque_id= ?", cheque.ID).Error
				if err != nil {
					return nil, err
				}
				err = tx.Delete(&models.Cheque{}, "id= ?", cheque.ID).Error
				if err != nil {
					return nil, err
				}

			}
			var selectedLeaf *models.ChequeLeaf
			if cheque.ChequeLeafID != nil {
				var leaf models.ChequeLeaf
				if err := tx.First(&leaf, *cheque.ChequeLeafID).Error; err != nil {
					return nil, ErrInvalidChequeLeaf
				}
				var chequeBook models.ChequeBook
				if err := tx.First(&chequeBook, leaf.ChequeBookID).Error; err != nil || chequeBook.Status != "active" || leaf.Status != "unused" || leaf.ChequeID != nil || (cheque.ChequeBookID != nil && *cheque.ChequeBookID != leaf.ChequeBookID) {
					return nil, ErrInvalidChequeLeaf
				}
				chequeBookID := leaf.ChequeBookID
				cheque.ChequeBookID = &chequeBookID
				selectedLeaf = &leaf
			} else if cheque.ChequeBookID != nil {
				return nil, ErrInvalidChequeLeaf
			}
			cheque.BookId = transaction.BookID
			cheque.TenantId = transaction.TenantId

			chequeHistory := &models.ChequeHistory{
				JournalId: transaction.JournalID,
				DateTime:  transaction.Datetime,
			}
			switch account.Code {
			case setting.PassingDocsAccountCode:
				cheque.ChequeType = models.ReceivableCheque
				cheque.ChequeStatus = models.ChequeTransferedToBank
				cheque.Amount = transaction.Debit
				cheque.ProcessingBankAccountCode = uint64(extraAccount.Code)
				if cheque.PersonId == 0 {
					err := errors.New(error_messages.ChequePersonIsEmpty)

					return nil, err
				}
				chequeHistory.Description = fmt.Sprintf("واگذار به بانک چک شماره %s", cheque.ChequeNumber)

				break
			case setting.ReceivableDocsAccountCode:
				cheque.ChequeType = models.ReceivableCheque
				cheque.ChequeStatus = models.ChequeReceived
				cheque.PersonId = extraAccount.ID
				cheque.Amount = transaction.Debit
				chequeHistory.Description = fmt.Sprintf("دریافت چک شماره %s", cheque.ChequeNumber)
				break
			case setting.PayableDocsAccountCode:
				cheque.ChequeType = models.PayableCheque
				cheque.ChequeStatus = models.ChequeReceived
				cheque.Amount = transaction.Credit
				cheque.PersonId = extraAccount.ID
				chequeHistory.Description = fmt.Sprintf("ارایه چک شماره %s", cheque.ChequeNumber)
				break
			default:
				break
			}
			if selectedLeaf != nil && cheque.ChequeType != models.PayableCheque {
				return nil, ErrInvalidChequeLeaf
			}

			if cheque.Amount > 0 {
				err := tx.Model(&models.Cheque{}).Create(&cheque).Error
				if err != nil {

					return nil, err
				}
				if selectedLeaf != nil {
					result := tx.Model(&models.ChequeLeaf{}).
						Where("id = ? AND status = ? AND cheque_id IS NULL", selectedLeaf.ID, "unused").
						Updates(map[string]interface{}{"status": "issued", "cheque_id": cheque.ID})
					if result.Error != nil {
						return nil, result.Error
					}
					if result.RowsAffected == 0 {
						return nil, ErrInvalidChequeLeaf
					}
				}

				chequeHistory.ChequeId = cheque.ID
				chequeHistory.ChequeStatus = cheque.ChequeStatus
				err = tx.Model(&models.ChequeHistory{}).Create(chequeHistory).Error
				if err != nil {

					return nil, err
				}

				err = tx.Model(&models.ExtraAccount{}).Find(&person, "id=?", cheque.PersonId).Error
				if err != nil {

					return nil, err
				}
				cheque.Person = person
				return cheque, nil
			}

		}
	}

	return nil, nil

}

func castCheque(meta coreCommons.JSONB) (*models.Cheque, error) {
	var cheque models.Cheque
	chequeMeta, ok := meta["cheque"]
	if ok == true && chequeMeta != nil {
		// convert map to json
		jsonString, err := json.Marshal(chequeMeta)
		if err != nil {
			return nil, err
		}

		// convert json to struct
		err = json.Unmarshal(jsonString, &cheque)
		if err != nil {
			return nil, err
		}
		return &cheque, nil
	}
	return nil, nil
}

type TransactionOpeningInventory struct {
	Quantity       float64 `json:"quantity"`
	UnitCostAmount float64 `json:"unit_cost_amount"`
	WarehouseId    uint64  `json:"warehouse_id"`
}

func hasOpeningInventory(transaction *models.Transaction) bool {
	return transaction.Meta != nil && (*transaction.Meta)["inventory"] != nil
}

func castInventory(meta coreCommons.JSONB) (*TransactionOpeningInventory, error) {
	var model TransactionOpeningInventory
	inventoryMeta, ok := meta["inventory"]
	if ok == true && inventoryMeta != nil {
		// convert map to json
		jsonString, err := json.Marshal(inventoryMeta)
		if err != nil {
			return nil, err
		}

		// convert json to struct
		err = json.Unmarshal(jsonString, &model)
		if err != nil {
			return nil, err
		}
		return &model, nil
	}
	return nil, nil
}

func castProductId(meta coreCommons.JSONB) (int64, error) {

	productIdStr, ok := meta["product_id"]
	if ok == true && productIdStr != nil {
		code, err := utils.ConvertInterfaceToInt(productIdStr)
		if err != nil {
			return 0, err
		}
		return code, nil
	}
	return 0, nil
}

// This function finds Journals by given id and returns funded Journal .
func (service *JournalService) FindById(id uint64, tenantId int) *models.Journal {
	journalsTbl := utils.GetTableSchema(int64(tenantId), tables.Journals)

	transactionsTbl := utils.GetTableSchema(int64(tenantId), tables.Transactions)
	db := service.DB

	accountService := NewAccountService(db)
	accountGroupService := NewAccountGroupService(db)
	extraAccountService := NewExtraAccountService(db)

	journal := models.Journal{}

	//preloads := &[]string{"Transactions", "Transactions.GeneralAccount", "Transactions.GeneralAccount.Category", "Transactions.DefaultAccount", "Transactions.ExtraAccount"}

	db.Table(journalsTbl).Where("id=?", id).Find(&journal)

	var transactions []*models.Transaction
	db.Table(transactionsTbl).Where("journal_id=?", id).Find(&transactions)

	for x := range transactions {
		defaultAccount := accountService.FindById(transactions[x].DefaultAccountID, tenantId)
		if defaultAccount.ID != 0 {
			transactions[x].DefaultAccount = defaultAccount
		}

		if transactions[x].GeneralAccountID != 0 {
			generalAccount := accountService.FindById(transactions[x].GeneralAccountID, tenantId)

			if generalAccount.GroupID != 0 {
				group := accountGroupService.FindById(generalAccount.GroupID, tenantId)
				generalAccount.Group = group
				transactions[x].GeneralAccount = generalAccount
			}
		}

		if transactions[x].ExtraAccountID != 0 {
			extraAccount := extraAccountService.FindById(transactions[x].ExtraAccountID, tenantId)
			transactions[x].ExtraAccount = extraAccount
		}

	}

	journal.Transactions = transactions

	date := journal.Datetime.UTC()
	journal.Datetime = &date
	return &journal
}

// remove Journal from database by given Journal id
// If the Journal is deleted, code 1 will be returned. Otherwise, code 0 will be returned
func (service *JournalService) DeleteById(id uint64, tenantId int) (int, error) {
	//	db := service.DB

	tx := schemaHelper.Start(service.DB, int64(tenantId))

	//	journalsTbl := utils.GetTableSchema(int64(tenantId), tables.Journals)
	//	transactionsTbl := utils.GetTableSchema(int64(tenantId), tables.Transactions)

	var journal models.Journal
	err := tx.Model(&models.Journal{}).Preload("Transactions").Find(&journal, "id=?", id).Error
	if err != nil {
		utils.Log("error", err.Error())
		schemaHelper.Rollback(tx)
		return 0, err
	}
	if journal.ID != id {
		err = errors.New(error_messages.JournalNotFound)
		utils.Log("error", err.Error())
		schemaHelper.Rollback(tx)
		return 0, err
	}

	if journal.Type == enums.JournalTypes().StartJournal {
		err = errors.New(error_messages.JournalOpeningDeleteNotAllowed)
		utils.Log("error", err.Error())
		schemaHelper.Rollback(tx)
		return 0, err
	}

	if err = ensureJournalEditable(journal.Status); err != nil {
		schemaHelper.Rollback(tx)
		return 0, err
	}
	if journal.Datetime != nil {
		if err = EnsurePeriodOpen(tx, journal.BookID, *journal.Datetime, journal.Type); err != nil {
			schemaHelper.Rollback(tx)
			return 0, err
		}
	}

	if journal.Transactions != nil {
		for _, tnx := range journal.Transactions {
			err = deleteCheque(tnx, tx)
			if err != nil {
				utils.Log("error", err.Error())
				schemaHelper.Rollback(tx)
				return 0, err
			}
		}
	}
	count := int(tx.Model(&models.Journal{}).Where("id=? ", id).Delete(models.Journal{}).RowsAffected)
	err = tx.Model(&models.Transaction{}).Where("journal_id=?", id).Delete(&models.Transaction{}).Error
	if err != nil {
		utils.Log("error", err.Error())
		schemaHelper.Rollback(tx)
		return 0, err
	}
	schemaHelper.Commit(tx)
	return count, nil
}

// This function returns array of Journals
func (service *JournalService) FindAll(tenantId int, page uint, perPage uint, orderBy *commons.Ordering, filters *[]commons.Filtering, searchMode bool, output string) commons.ResultSet {

	//db, _ := database.GetConnectionForSchema(utils.GetSchema(int64(tenantId)))

	//journalsTbl := utils.GetTableSchema(int64(tenantId), tables.Journals)
	//transactionsTbl := utils.GetTableSchema(int64(tenantId), tables.Transactions)
	//
	//f := *filters
	//if searchMode {
	//	for x := range f {
	//		if strings.TrimSpace(f[x].FieldName) == "default_account_id" {
	//			query = query.Table(fmt.Sprintf("%s journals", journalsTbl)).Joins(fmt.Sprintf("join %s transactions on transactions.journal_id = journals.id ", transactionsTbl))
	//			f[x].FieldName = fmt.Sprintf("transactions.default_account_id")
	//		} else {
	//			f[x].FieldName = fmt.Sprintf("%s.%s", journalsTbl, f[x].FieldName)
	//		}
	//
	//	}
	//}

	params := &helpers.FindAllParams{
		Db:       service.DB,
		Model:    models.Journal{},
		OrderBy:  orderBy,
		Filters:  filters,
		Schema:   utils.GetSchema(int64(tenantId)),
		Page:     page,
		PerPage:  perPage,
		PreLoads: nil,
		TenantId: tenantId,
		Selects:  &[]string{"id", "seq", "datetime", "status", "type", "book_id", "is_automatic", "ref_id", "created_at", "memo"},
	}
	params.IgnorePagination = false
	if output != "" {
		if strings.TrimSpace(output) == pdfFile || strings.TrimSpace(output) == excelFile {
			params.IgnorePagination = true
		}
	}
	resultSet := helpers.FindAllGeneric(params)
	return resultSet
}

// UpdateJournal(Journal)
func (service *JournalService) UpdateByCode(journal *models.Journal, tx *gorm.DB) (*models.Journal, error) {
	return service.Update(journal, tx, true)
	//db := service.DB
	//shouldCommitTx := false
	//if tx == nil {
	//	tx = db.Begin()
	//	shouldCommitTx = true
	//}
	//journalsTbl := utils.GetTableSchema(journal.TenantId, tables.Journals)
	//transactionsTbl := utils.GetTableSchema(journal.TenantId, tables.Transactions)
	//extraAccountTypesAccountsTbl := utils.GetTableSchema(journal.TenantId, tables.ExtraAccountTypesAccountsRelations)
	//
	//journalTypes := enums.JournalTypes()
	//
	//if journal.Datetime.IsZero() {
	//	now := time.Now()
	//	journal.Datetime = &now
	//}
	//
	//date := journal.Datetime.UTC()
	//journal.Datetime = &date
	//
	//if journal.Type == 0 {
	//	journal.Type = journalTypes.NormalJournal
	//}
	//
	//// check journal hs a book id
	//if journal.BookID != 0 {
	//	bookService := NewBookService(db)
	//	book := bookService.FindById(journal.BookID, journal.TenantId)
	//	// check journal's datetime is between book's startDate and endDate
	//	if journal.Datetime.After(book.EndDate) || journal.Datetime.Before(book.StartDate) {
	//		message := fmt.Sprintf("journalDateTimeError|%s|%s|%s", ptime.New(*journal.Datetime).Format(config.JalaliDateTimeFormat), ptime.New(book.StartDate).Format(config.JalaliDateTimeFormat), ptime.New(book.EndDate).Format(config.JalaliDateTimeFormat))
	//		tx.Rollback()
	//		return nil, errors.New(message)
	//	}
	//}
	//
	//err := service.validator.Validate(journal)
	//
	//if err != nil {
	//	utils.Log("error", err.Error())
	//	if shouldCommitTx == true {
	//		tx.Rollback()
	//	}
	//	return nil, err
	//} else {
	//
	//	journal.Status = enums.JournalStatuses().PENDING
	//	journal.Approved = false
	//	var accountIds []uint64
	//	//journal.transactions
	//	accountService := NewAccountService(db)
	//	//transactionService := NewTransactionService(nil)
	//
	//	deleteTransactions := tx.Table(transactionsTbl).Where("journal_id=? ", journal.ID).Delete(&models.Transaction{})
	//	if deleteTransactions.Error != nil {
	//		fmt.Println("cant delete transaction")
	//		if shouldCommitTx == true {
	//			tx.Rollback()
	//		}
	//		return nil, deleteTransactions.Error
	//	}
	//
	//	for _, line := range journal.Transactions {
	//		account := accountService.FindByCode(int(line.DefaultAccountID),
	//			uint64(journal.TenantId))
	//		if account.ID == 0 {
	//			if shouldCommitTx == true {
	//				tx.Rollback()
	//			}
	//			return nil, errors.New(error_messages.AccountNotFound)
	//		}
	//
	//		var accountParentTransactionsCount int64 = 0
	//
	//		if account.ParentID != 0 {
	//			count := tx.Table(transactionsTbl).Where(" default_account_id=?", account.ParentID).Count(&accountParentTransactionsCount)
	//			if count.Error != nil {
	//				if shouldCommitTx == true {
	//					tx.Rollback()
	//				}
	//				return nil, count.Error
	//			}
	//		}
	//
	//		if accountParentTransactionsCount > 0 {
	//			if shouldCommitTx == true {
	//				tx.Rollback()
	//			}
	//			return nil, errors.New(error_messages.ParentHasJournal)
	//		} else if account.HasChildren {
	//			if shouldCommitTx == true {
	//				tx.Rollback()
	//			}
	//			return nil, errors.New(error_messages.AccountHasChildren)
	//		}
	//
	//		if line.ExtraAccountID != 0 {
	//			extraAccountService := NewExtraAccountService(db)
	//			extraAccount := extraAccountService.FindByCode(int(line.ExtraAccountID), uint64(journal.TenantId))
	//			var count int64 = 0
	//			extraAccountsCount := tx.Table(extraAccountTypesAccountsTbl).Where("account_id=? AND extra_account_type_id=?", account.ID, extraAccount.ExtraAccountTypeId).Count(&count)
	//			if extraAccountsCount.Error != nil {
	//				if shouldCommitTx == true {
	//					tx.Rollback()
	//				}
	//				return nil, extraAccountsCount.Error
	//			}
	//			if count == 0 {
	//				if shouldCommitTx == true {
	//					tx.Rollback()
	//				}
	//				msg := fmt.Sprintf("%s|%s|%s", error_messages.AccountAndExtraAccountTypeRelationError, account.Name, extraAccount.Name)
	//				return nil, errors.New(msg)
	//			}
	//
	//			line.ExtraAccountID = extraAccount.ID
	//		}
	//
	//		line.DefaultAccountID = account.ID
	//		line.GeneralAccountID = account.ParentID
	//		line.JournalID = journal.ID
	//		date := line.Datetime.UTC()
	//		line.Datetime = &date
	//
	//		tr := tx.Table(transactionsTbl).Save(&line)
	//		if tr.Error != nil {
	//			if shouldCommitTx == true {
	//				tx.Rollback()
	//			}
	//			return nil, tr.Error
	//		}
	//		accountIds = append(accountIds, account.ID)
	//
	//	}
	//
	//	//journal.UpdatedAt = time.Now()
	//	transactions := journal.Transactions
	//	journal.Transactions = nil
	//	query := tx.Table(journalsTbl).Where("id=?", journal.ID).Updates(&journal)
	//	if query.Error != nil {
	//		if shouldCommitTx == true {
	//			tx.Rollback()
	//		}
	//		utils.Log("error", query.Error.Error())
	//		return nil, query.Error
	//	}
	//
	//	if shouldCommitTx == true {
	//		defer func() {
	//			if r := recover(); r != nil {
	//				tx.Rollback()
	//				utils.Log("error", r)
	//				return
	//			}
	//		}()
	//
	//		tx.Commit()
	//	}
	//	journal.Transactions = transactions
	//	//accountService.UpdateBalance(uint64(journal.TenantId), accountIds, journal.BookID)
	//	return journal, nil
}

// UpdateJournal(Journal)
func (service *JournalService) Update(model *models.Journal, tx *gorm.DB, byCode bool) (*models.Journal, error) {

	shouldCommitTx := false
	if tx == nil {
		//tx = db.Begin()
		tx = schemaHelper.Start(service.DB, model.TenantId)
		shouldCommitTx = true
	}

	settingService := NewSettingService(tx)
	setting, err := settingService.FindByTenantId(uint(model.TenantId))
	if err != nil {
		utils.Log("error", err.Error())
		return nil, err
	}

	//journalsTbl := utils.GetTableSchema(model.TenantId, tables.Journals)
	//transactionsTbl := utils.GetTableSchema(model.TenantId, tables.Transactions)
	//extraAccountTypesAccountsTbl := utils.GetTableSchema(model.TenantId, tables.ExtraAccountTypesAccountsRelations)

	journalTypes := enums.JournalTypes()

	if model.Datetime.IsZero() {
		now := time.Now()
		model.Datetime = &now
	}

	date := model.Datetime.UTC()
	model.Datetime = &date

	if err := EnsurePeriodOpen(tx, model.BookID, date, model.Type); err != nil {
		if shouldCommitTx {
			schemaHelper.Rollback(tx)
		}
		return nil, err
	}
	if model.ID != 0 {
		var stored []models.Journal
		if err := tx.Select("id", "status", "datetime", "book_id", "type").Where("id = ?", model.ID).Limit(1).Find(&stored).Error; err != nil {
			if shouldCommitTx {
				schemaHelper.Rollback(tx)
			}
			return nil, err
		}
		if len(stored) == 1 {
			if err := ensureJournalEditable(stored[0].Status); err != nil {
				if shouldCommitTx {
					schemaHelper.Rollback(tx)
				}
				return nil, err
			}
			if stored[0].Datetime != nil {
				if err := EnsurePeriodOpen(tx, stored[0].BookID, *stored[0].Datetime, stored[0].Type); err != nil {
					if shouldCommitTx {
						schemaHelper.Rollback(tx)
					}
					return nil, err
				}
			}
		}
	}

	if model.Type == 0 {
		model.Type = journalTypes.NormalJournal
	}

	// check model hs a book id
	if model.BookID != 0 {
		bookService := NewBookService(tx)
		book := bookService.FindById(model.BookID, model.TenantId)
		if book == nil || book.ID == 0 {
			if shouldCommitTx {
				schemaHelper.Rollback(tx)
			}
			return nil, errors.New(error_messages.BookNotFound)
		}
		if book.PeriodState == "opening" && model.Type != journalTypes.StartJournal {
			if shouldCommitTx {
				schemaHelper.Rollback(tx)
			}
			return nil, ErrOpeningPeriodNotFinalized
		}
		if book.PeriodState == "running" && model.Type == journalTypes.StartJournal {
			if shouldCommitTx {
				schemaHelper.Rollback(tx)
			}
			return nil, ErrOpeningJournalLocked
		}
		// check model's datetime is between book's startDate and endDate

		date := model.Datetime.Truncate(24 * time.Hour)
		book.StartDate = book.StartDate.Truncate(24 * time.Hour)
		book.EndDate = book.EndDate.Truncate(24 * time.Hour)
		if date.After(book.EndDate) || date.Before(book.StartDate) {
			//message := fmt.Sprintf("journalDateTimeError|%s|%s|%s", ptime.New(*model.Datetime).Format(config.JalaliDateTimeFormat), ptime.New(book.StartDate).Format(config.JalaliDateTimeFormat), ptime.New(book.EndDate).Format(config.JalaliDateTimeFormat))
			//tx.Rollback()
			if shouldCommitTx == true {
				schemaHelper.Rollback(tx)
			}
			return nil, errors.New(error_messages.JournalDateTimeError)
		}
		if book.PeriodState == "running" && book.OpeningDate != nil && date.Before(book.OpeningDate.UTC().Truncate(24*time.Hour)) {
			if shouldCommitTx {
				schemaHelper.Rollback(tx)
			}
			return nil, ErrBeforeOpeningDate
		}
	}

	err = service.validator.Validate(model)

	if err != nil {
		utils.Log("error", err.Error())
		if shouldCommitTx == true {
			schemaHelper.Rollback(tx)
		}
		return nil, err
	} else {

		model.Status = enums.JournalStatuses().PENDING
		model.Approved = false
		var accountIds []uint64
		accountService := NewAccountService(tx)

		/// new section

		var journal models.Journal
		err = tx.Model(&models.Journal{}).Preload("Transactions").
			Preload("Transactions.ExtraAccount").
			Preload("Transactions.DefaultAccount").
			Find(&journal, "id=?", model.ID).Error
		if err != nil {
			utils.Log("error", err.Error())

			if shouldCommitTx == true {
				schemaHelper.Rollback(tx)
			}
			return nil, err
		} else if journal.ID == 0 {
			err = errors.New(error_messages.JournalNotFound)
			utils.Log("error", err.Error())

			if shouldCommitTx == true {
				schemaHelper.Rollback(tx)
			}
			return nil, err
		}
		journal.TenantId = model.TenantId
		var deleteList []*models.Transaction
		var updateMap map[*models.Transaction]*models.Transaction
		updateMap = make(map[*models.Transaction]*models.Transaction)
		var insertList []*models.Transaction
		var inventorySheets []*models.InventorySheet

		for _, modelLine := range model.Transactions {

			modelLine.BookID = model.BookID
			modelLine.Datetime = model.Datetime
			modelLine.JournalID = model.ID
			var account *models.Account
			/// validate transactions
			if byCode == true {
				account = accountService.FindByCode(int(modelLine.DefaultAccountID),
					uint64(model.TenantId))
			} else {
				account = accountService.FindById(modelLine.DefaultAccountID,
					int(model.TenantId))
			}
			if account == nil && account.ID == 0 {
				//tx.Rollback()
				if shouldCommitTx == true {
					schemaHelper.Rollback(tx)
				}
				return nil, errors.New(error_messages.AccountNotFound)
			}

			var accountParentTransactionsCount int64 = 0

			if account.ParentID != 0 {
				count := tx.Model(&models.Transaction{}).Where(" default_account_id=?", account.ParentID).Count(&accountParentTransactionsCount)
				if count.Error != nil {
					//tx.Rollback()
					if shouldCommitTx == true {
						schemaHelper.Rollback(tx)
					}
					return nil, count.Error
				}
			}

			if accountParentTransactionsCount > 0 {
				//	tx.Rollback()
				if shouldCommitTx == true {
					schemaHelper.Rollback(tx)
				}
				return nil, errors.New(error_messages.ParentHasJournal)
			} else if account.HasChildren {
				//tx.Rollback()
				if shouldCommitTx == true {
					schemaHelper.Rollback(tx)
				}
				return nil, errors.New(error_messages.AccountHasChildren)
			}

			var extraAccount *models.ExtraAccount
			if journal.Type == journalTypes.StartJournal && hasOpeningInventory(modelLine) &&
				(account.Code != setting.InventoryAccountcode || modelLine.ExtraAccountID == 0) {
				if shouldCommitTx {
					schemaHelper.Rollback(tx)
				}
				return nil, errors.New("opening inventory must use the configured inventory account and a product account")
			}
			if modelLine.ExtraAccountID != 0 {
				extraAccountService := NewExtraAccountService(tx)

				if byCode == true {
					extraAccount = extraAccountService.FindByCode(int(modelLine.ExtraAccountID), uint64(model.TenantId))
				} else {
					extraAccount = extraAccountService.FindById(modelLine.ExtraAccountID, int(model.TenantId))
				}

				if extraAccount != nil {
					modelLine.ExtraAccountID = extraAccount.ID
					if extraAccount.IsBlacklisted && model.Type == journalTypes.NormalJournal && !model.IsAutomatic {
						if shouldCommitTx {
							schemaHelper.Rollback(tx)
						}
						return nil, ErrPersonBlacklisted
					}
					//	modelLine.ExtraAccount = extraAccount

					if journal.Type == enums.JournalTypes().StartJournal {

						//
						// Inventory sheet
						//

						if setting.InventoryAccountcode == account.Code {

							inventorySheets, err = makeInventorySheets(modelLine, tx, extraAccount, inventorySheets, nil)
							if err != nil {
								if shouldCommitTx == true {
									schemaHelper.Rollback(tx)
								}
								utils.Log("error", err.Error())
								return nil, err
							}
						}
						//
						// End of inventory sheet
						//

					}

				} else {
					if shouldCommitTx == true {
						schemaHelper.Rollback(tx)
					}
					err = errors.New(error_messages.ExtraAccountNotFound)
					return nil, err
				}
			}

			modelLine.DefaultAccountID = account.ID
			//		modelLine.DefaultAccount = account
			modelLine.GeneralAccountID = account.ParentID

			modelLine.JournalID = model.ID
			date := modelLine.Datetime.UTC()
			modelLine.Datetime = &date

			///
			/// Check if transaction has cheque then save it
			///

			cheque, err := insertCheque(modelLine, account, extraAccount, setting, tx)
			if err != nil {
				if err.Error() == error_messages.UpdateChequeNotAllowed {
					if journal.Transactions != nil {
						for _, tnx := range journal.Transactions {
							if tnx.ID == modelLine.ID {
								modelLine = tnx
								break
							}
						}
					}
				} else {
					if shouldCommitTx == true {
						schemaHelper.Rollback(tx)
					}
					utils.Log("error", err.Error())
					return nil, err
				}
			}
			if cheque != nil {
				modelLine.Meta = &coreCommons.JSONB{"cheque": cheque}
			}

			///
			/// End of cheque process
			///

			accountIds = append(accountIds, account.ID)

			///end of transactions validation

			if modelLine.ID == 0 {
				insertList = append(insertList, modelLine)
			}

		}

		for _, line := range journal.Transactions {
			var exists *models.Transaction

			for _, modelLine := range model.Transactions {
				modelLine.JournalID = model.ID
				if modelLine.ID > 0 && modelLine.ID == line.ID {
					exists = modelLine
					break
				}
			}

			if exists != nil {
				exists.ID = line.ID
				updateMap[line] = exists
			} else {
				deleteList = append(deleteList, line)
			}
		}

		for _, dl := range deleteList {

			err = deleteCheque(dl, tx)
			if err != nil {
				if shouldCommitTx == true {
					schemaHelper.Rollback(tx)
				}
				utils.Log("error", err.Error())
				return nil, err
			}

			err = tx.Where("journal_id=? and id=?", journal.ID, dl.ID).Delete(models.Transaction{}).Error
			if err != nil {
				if shouldCommitTx == true {
					schemaHelper.Rollback(tx)
				}
				utils.Log("error", err.Error())
				return nil, err
			}

		}

		for _, upd := range updateMap {

			upd.BookID = model.BookID

			err = tx.Model(&models.Transaction{}).Where("journal_id=? and id =?", journal.ID, upd.ID).Select("*").Updates(upd).Error
			if err != nil {
				if shouldCommitTx == true {
					schemaHelper.Rollback(tx)
				}
				utils.Log("error", err.Error())
				return nil, err
			}
		}

		for _, ins := range insertList {
			ins.JournalID = journal.ID
			ins.BookID = model.BookID

			utils.Log("debug", fmt.Sprintf("id: %d, default_account_id= %d, debit=%f, credit=%f", ins.ID, ins.DefaultAccountID, ins.Debit, ins.Credit))

			err = tx.Model(models.Transaction{}).Create(ins).Error
			if err != nil {
				if shouldCommitTx == true {
					schemaHelper.Rollback(tx)
				}
				utils.Log("error", err.Error())
				return nil, err
			}
		}

		/// end of new section

		query := tx.Model(&models.Journal{}).Where("id=?", model.ID).
			Select("BookID", "Status", "Datetime", "Approved", "IsAutomatic", "Type", "RefId", "Memo", "OriginalJournalID", "Voided", "VoidReason").
			Updates(&models.Journal{
				BookID:            model.BookID,
				Status:            model.Status,
				Datetime:          model.Datetime,
				Approved:          model.Approved,
				IsAutomatic:       model.IsAutomatic,
				Type:              model.Type,
				RefId:             model.RefId,
				Memo:              model.Memo,
				OriginalJournalID: model.OriginalJournalID,
				Voided:            model.Voided,
				VoidReason:        model.VoidReason,
			})
		if query.Error != nil {
			if shouldCommitTx == true {
				schemaHelper.Rollback(tx)
			}
			utils.Log("error", query.Error.Error())
			return nil, query.Error
		}

		if journal.Type == journalTypes.StartJournal {
			if err := service.replaceOpeningInventorySheets(tx, &journal, inventorySheets); err != nil {
				if shouldCommitTx {
					schemaHelper.Rollback(tx)
				}
				return nil, err
			}
		}

		if shouldCommitTx == true {
			defer func() {
				if r := recover(); r != nil {
					schemaHelper.Rollback(tx)
					utils.Log("error", r)
					return
				}
			}()

			schemaHelper.Commit(tx)
		}

		return model, nil
	}
}

func CanChangeForInventory(line *models.Transaction, tx *gorm.DB) (bool, error) {

	if line.ExtraAccount == nil {
		return true, nil
	}

	productIdOrg, err := castProductId(*line.ExtraAccount.Meta)
	if err != nil {
		return false, err
	}
	deny := false
	if productIdOrg > 0 {
		var lastCalculatedTime time.Time
		err = tx.Model(&models.Product{}).Where("id=?", productIdOrg).Select("LastCostCalculation").
			Scan(&lastCalculatedTime).Error
		if err != nil {
			return false, err
		}
		if !lastCalculatedTime.IsZero() {
			deny = true
		}
	}
	return !deny, nil
}
