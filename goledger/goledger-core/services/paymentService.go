package services

import (
	"errors"
	"fmt"
	"github.com/360EntSecGroup-Skylar/excelize/v2"
	ptime "github.com/yaa110/go-persian-calendar"
	"goledger/commons"
	"goledger/config"
	commons2 "goledger/goledger-core/commons"
	"goledger/goledger-core/enums"
	"goledger/goledger-core/error_messages"
	"goledger/goledger-core/models"
	"goledger/goledger-core/schemaHelper"
	"goledger/helpers"
	"goledger/utils"
	"gorm.io/gorm"
	"strings"
	"time"
)

type PaymentService struct {
	DB *gorm.DB
}

func NewPaymentService(db *gorm.DB) *PaymentService {

	return &PaymentService{DB: db}
}

func validate(entity *models.Payment) error {

	//if entity.Amount <= 0 {
	//	return errors.New(error_messages.ZeroPaymentAmount)
	//}

	if strings.Trim(entity.Description, " ") == "" {
		return errors.New(error_messages.EmptyPaymentDescription)
	}

	if entity.Lines == nil || len(entity.Lines) == 0 {
		return errors.New(error_messages.EmptyPaymentLines)
	}

	//for _,line :=range entity.Lines {
	//	line.PaymentId = entity.ID
	//}

	return nil
}

// This function reads the Payment model from the input and stores it in the database.
func (service *PaymentService) Create(entity *models.Payment, tenantId int64, db *gorm.DB) (*models.Payment, error) {

	err := validate(entity)
	if err != nil {
		utils.Log("error", err.Error())
		return nil, err
	}

	var tx *gorm.DB
	if db == nil {
		tx = schemaHelper.Start(service.DB, tenantId)
	} else {
		tx = db
	}

	settingService := NewSettingService(tx)
	extraAccountService := NewExtraAccountService(tx)
	journalService := NewJournalService(tx)

	setting, err := settingService.FindByTenantId(uint(tenantId))
	if err != nil {
		if db == nil {
			schemaHelper.Rollback(tx)
		}
		utils.Log("error", err.Error())
		return nil, err
	}

	journal := &models.Journal{}
	journal.Datetime = entity.DateTime
	journal.IsAutomatic = true
	journal.BookID = entity.BookID
	journal.TenantId = entity.TenantId
	journal.Memo = entity.Description
	//journal.RefId = entity.ID

	var cheques []*models.Cheque
	entity.Amount = 0

	for _, line := range entity.Lines {
		entity.Amount += line.Amount
		line.BookID = entity.BookID
		line.TenantId = entity.TenantId
		transaction := &models.Transaction{}
		transaction.TenantId = entity.TenantId
		transaction.BookID = entity.BookID
		transaction.Datetime = journal.Datetime
		transaction.JournalID = journal.ID

		if entity.PaymentType == models.PAY {
			transaction.Credit = line.Amount
			transaction.Debit = 0
		} else {
			transaction.Debit = line.Amount
			transaction.Credit = 0
		}

		extraAccount := extraAccountService.FindById(line.ExtraAccountId, int(tenantId))
		if extraAccount == nil || extraAccount.ID == 0 {
			line.ExternalCode = strings.Trim(line.ExternalCode, " ")
			line.ExternalName = strings.Trim(line.ExternalName, " ")
			if line.ExternalCode != "" && line.ExternalName != "" {

				extType := ""
				switch line.LineType {
				case models.LineTypeCheque:
					if entity.PaymentType == models.PAY {
						extType = "bank"
					} else {
						extType = "person"
					}

					break
				case models.LineTypeBank:
					extType = "bank"
					break
				case models.LineTypeCash:
					extType = "cash"
					break
				case models.LineTypeSalary:
					extType = "salary"
					break
				}
				exAccount, err := extraAccountService.CreateByExternalCode(extType,
					line.ExternalCode,
					line.ExternalName,
					line.ExternalMeta,
					uint64(tenantId),
					tx)
				if err != nil {
					utils.Log("error", err.Error())
					if db == nil {
						schemaHelper.Rollback(tx)
					}
					return nil, err
				} else if exAccount == nil {
					err = errors.New(error_messages.ExtraAccountNotFound)
					utils.Log("error", err.Error())
					if db == nil {
						schemaHelper.Rollback(tx)
					}
					return nil, err
				}
				extraAccount = exAccount

			} else {
				if db == nil {
					schemaHelper.Rollback(tx)
				}
				msg := fmt.Sprintf("%s|%d", error_messages.ExtraAccountNotFound, line.ExtraAccountId)
				error := errors.New(msg)
				utils.Log("error", error.Error())
				return nil, error
			}
		}

		switch line.LineType {
		case models.LineTypeCheque:
			chequeType := models.ReceivableCheque
			if entity.PaymentType == models.PAY {
				chequeType = models.PayableCheque
			}
			cheque := &models.Cheque{
				ChequeStatus:  models.ChequeReceived,
				Amount:        line.Amount,
				BankName:      line.BankName,
				BranchName:    line.BankBranch,
				ChequeType:    chequeType,
				ChequeDueDate: line.ChequeDueDate,
				ChequeNumber:  line.ChequeNumber,
				PersonId:      line.ExtraAccountId,
				BookId:        line.BookID,
			}
			err := tx.Model(&models.Cheque{}).Create(&cheque).Error
			if err != nil {
				utils.Log("error", err)
				if db == nil {
					schemaHelper.Rollback(tx)
				}
				return nil, err
			}
			line.ChequeId = cheque.ID
			cheques = append(cheques, cheque)
			if chequeType == models.PayableCheque {
				transaction.DefaultAccountID = uint64(setting.PayableDocsAccountCode)
			} else {
				transaction.DefaultAccountID = uint64(setting.ReceivableDocsAccountCode)
			}
			transaction.ExtraAccountID = uint64(extraAccount.Code)

			break
		case models.LineTypeCash:

			transaction.DefaultAccountID = uint64(setting.CashAccountCode)
			transaction.ExtraAccountID = uint64(extraAccount.Code)
			break
		case models.LineTypeBank:

			transaction.DefaultAccountID = uint64(setting.BankAccountCode)
			transaction.ExtraAccountID = uint64(extraAccount.Code)
			break
		case models.LineTypeSalary:
			break
		default:
			break
		}
		if strings.Trim(line.Description, " ") != "" {
			transaction.Memo = line.Description
		} else {
			transaction.Memo = entity.Description
		}
		journal.Transactions = append(journal.Transactions, transaction)
	}

	transaction := &models.Transaction{}
	transaction.TenantId = entity.TenantId
	transaction.BookID = entity.BookID
	transaction.Datetime = journal.Datetime
	transaction.JournalID = journal.ID

	person := extraAccountService.FindById(entity.PersonId, int(tenantId))
	if person == nil || person.ID == 0 {

		// create person if not exists
		entity.PersonExternalCode = strings.Trim(entity.PersonExternalCode, " ")
		entity.PersonExternalName = strings.Trim(entity.PersonExternalName, " ")
		if entity.PersonExternalCode != "" && entity.PersonExternalName != "" {
			person, err = extraAccountService.CreateByExternalCode("person",
				entity.PersonExternalCode,
				entity.PersonExternalName,
				entity.PersonExternalMeta,
				uint64(tenantId),
				tx)
			if err != nil {
				utils.Log("error", err.Error())
				schemaHelper.Rollback(tx)
				return nil, err
			} else if person == nil {
				err = errors.New(error_messages.ExtraAccountNotFound)
				utils.Log("error", err.Error())
				schemaHelper.Rollback(tx)
				return nil, err
			}
		} else {

			if db == nil {
				schemaHelper.Rollback(tx)
			}
			msg := fmt.Sprintf("%s|%d", error_messages.ExtraAccountNotFound, entity.PersonId)
			error := errors.New(msg)
			utils.Log("error", error.Error())
			return nil, error
		}
	}

	if entity.PaymentType == models.PAY {
		transaction.Credit = 0
		transaction.Debit = entity.Amount
		transaction.DefaultAccountID = uint64(setting.PayableAccountCode)
	} else {
		transaction.Credit = entity.Amount
		transaction.Debit = 0
		transaction.DefaultAccountID = uint64(setting.ReceivableAccountCode)
	}

	transaction.ExtraAccountID = uint64(person.Code)
	transaction.Memo = entity.Description
	journal.Transactions = append(journal.Transactions, transaction)

	savedJournal, err := journalService.CreateByExternalCode(*journal, tx)
	if err != nil {
		utils.Log("error", err)
		if db == nil {
			schemaHelper.Rollback(tx)
		}
		return nil, err
	}
	entity.JournalId = savedJournal.ID

	err = tx.Model(&models.Payment{}).Create(entity).Error
	if err != nil {
		if db == nil {
			schemaHelper.Rollback(tx)
		}
		utils.Log("error", err.Error())
		return nil, err
	}

	err = tx.Model(&savedJournal).Select("RefId").Updates(&models.Journal{RefId: entity.ID}).Error
	if err != nil {
		utils.Log("error", err)
		if db == nil {
			schemaHelper.Rollback(tx)
		}
		return nil, err
	}

	for _, ch := range cheques {
		err = insertChequeHistory(ch, savedJournal.ID, entity.DateTime, tx)
		if err != nil {
			utils.Log("error", err)
			if db == nil {
				schemaHelper.Rollback(tx)
			}
			return nil, err
		}
	}
	if db == nil {
		schemaHelper.Commit(tx)
	}

	return entity, nil
}

// This function finds Payment by given id and returns funded Book
func (service *PaymentService) FindById(id uint64, tenantId int64) (*models.Payment, error) {
	tx := schemaHelper.Start(service.DB, tenantId)
	model := &models.Payment{}
	err := tx.Preload("Lines.ExtraAccount").Preload("Lines.Cheque").Preload("Person").Where("id=? ", id).Find(model).Error
	if err != nil {
		schemaHelper.Rollback(tx)
		utils.Log("error", err)
		return nil, err
	}
	schemaHelper.Commit(tx)
	return model, nil
}

/**
remove Payment from database by given book id
If the Payment is deleted, code 1 will be returned. Otherwise, code 0 will be returned
*/
func (service *PaymentService) DeleteById(id uint64, tenantId int64, db *gorm.DB) (int64, error) {
	var tx *gorm.DB
	if db == nil {
		tx = schemaHelper.Start(service.DB, tenantId)
	} else {
		tx = db
	}

	var payment models.Payment
	err := tx.Model(&models.Payment{}).Preload("Lines").Preload("Lines.Cheque").Preload("Lines.Cheque.History").Where("id=?", id).Find(&payment).Error
	if err != nil {
		if db == nil {
			schemaHelper.Rollback(tx)
		}
		utils.Log("error", err.Error())
		return -2, err
	}

	if payment.ID <= 0 {
		if db == nil {
			schemaHelper.Rollback(tx)
		}
		msg := fmt.Sprintf("%s", error_messages.PaymentNotFound)
		err = errors.New(msg)
		utils.Log("error", err.Error())
		return -3, err
	}

	if payment.InvoiceId > 0 && db == nil {

		err = errors.New(error_messages.AutomaticPaymentUpdateOrDeleteNotAllowed)
		utils.Log("error", err.Error())
		schemaHelper.Rollback(tx)
		return -8, err
	}
	if err = ensureJournalMutable(tx, payment.JournalId); err != nil {
		if db == nil {
			schemaHelper.Rollback(tx)
		}
		return -8, err
	}

	for _, line := range payment.Lines {
		if line.LineType == models.LineTypeCheque && line.Cheque != nil {

			if line.Cheque.ChequeStatus != models.ChequeReceived {
				error := errors.New(error_messages.PaymentHasChequeAndDeleteNotAllowed)
				if db == nil {
					schemaHelper.Rollback(tx)
				}
				return -4, error
			} else {
				if line.Cheque.History != nil {
					for _, history := range line.Cheque.History {
						if err = ensureJournalMutable(tx, history.JournalId); err != nil {
							if db == nil {
								schemaHelper.Rollback(tx)
							}
							return -5, err
						}

						err = tx.Delete(&models.Journal{}, history.JournalId).Error
						if err != nil {
							utils.Log("error", err.Error())
							if db == nil {
								schemaHelper.Rollback(tx)
							}
							return -5, err
						}
						err = tx.Where("journal_id=?", history.JournalId).Delete(&models.Transaction{}).Error
						if err != nil {
							utils.Log("error", err.Error())
							if db == nil {
								schemaHelper.Rollback(tx)
							}
							return -5, err
						}

						err = tx.Delete(&history).Error
						if err != nil {
							utils.Log("error", err.Error())
							if db == nil {
								schemaHelper.Rollback(tx)
							}
							return -5, err
						}
					}
				}
				err = tx.Delete(&line.Cheque).Error
				if err != nil {
					utils.Log("error", err.Error())
					if db == nil {
						schemaHelper.Rollback(tx)
					}
					return -6, err
				}
			}
		}
		err = tx.Delete(&line).Error
		if err != nil {
			utils.Log("error", err.Error())
			if db == nil {
				schemaHelper.Rollback(tx)
			}
			return -7, err
		}
	}

	err = tx.Delete(&models.Journal{}, payment.JournalId).Error
	if err != nil {
		utils.Log("error", err.Error())
		if db == nil {
			schemaHelper.Rollback(tx)
		}
		return -8, err
	}
	err = tx.Where("journal_id=?", payment.JournalId).Delete(&models.Transaction{}).Error
	if err != nil {
		utils.Log("error", err.Error())
		if db == nil {
			schemaHelper.Rollback(tx)
		}
		return -9, err
	}

	res := tx.Where("id=?", id).Delete(models.Payment{})
	if res.Error != nil {
		if db == nil {
			schemaHelper.Rollback(tx)
		}
		utils.Log("error", res.Error.Error())
		return -1, res.Error
	}

	if db == nil {
		schemaHelper.Commit(tx)
	}
	return res.RowsAffected, nil
}

//This function returns array of Payment
func (service *PaymentService) FindAll(tenantId int, page uint, perPage uint, orderBy *commons.Ordering, filters *[]commons.Filtering, ignorePagination bool) commons.ResultSet {

	params := &helpers.FindAllParams{
		TenantId:         tenantId,
		Model:            models.Payment{},
		Db:               service.DB,
		Page:             page,
		PerPage:          perPage,
		OrderBy:          orderBy,
		Filters:          filters,
		PreLoads:         &[]string{"Person"},
		Selects:          &[]string{"id", "date_time", "description", "person_id", "amount", "created_at", "payment_type", "journal_id"},
		IgnorePagination: ignorePagination,
	}
	resultSet := helpers.FindAllGeneric(params)

	return resultSet
}

// This function updates the given Book
func (service *PaymentService) Update(model *models.Payment, tenantId int64, db *gorm.DB) (*models.Payment, error) {

	err := validate(model)
	if err != nil {
		utils.Log("error", err.Error())
		return nil, err
	}

	var tx *gorm.DB
	if db == nil {
		tx = schemaHelper.Start(service.DB, tenantId)
	} else {
		tx = db
	}

	journalService := NewJournalService(tx)
	settingService := NewSettingService(tx)
	extraAccountService := NewExtraAccountService(tx)

	setting, err := settingService.FindByTenantId(uint(tenantId))
	if err != nil {
		utils.Log("error", err.Error())
		return nil, err
	}

	var payment models.Payment
	err = tx.Model(&models.Payment{}).
		Preload("Lines.Cheque").
		Where("id=?", model.ID).Find(&payment).Error
	if err != nil {

		utils.Log("error", err)
		if db == nil {
			schemaHelper.Rollback(tx)
		}
		return nil, err
	}

	if payment.ID == 0 {
		err = errors.New(error_messages.PaymentNotFound)
		utils.Log("error", err)
		if db == nil {
			schemaHelper.Rollback(tx)
		}
		return nil, err
	}

	if payment.InvoiceId > 0 && db == nil {
		err = errors.New(error_messages.AutomaticPaymentUpdateOrDeleteNotAllowed)
		utils.Log("error", err)
		schemaHelper.Rollback(tx)
		return nil, err
	}

	journal := journalService.FindById(payment.JournalId, int(tenantId))
	if journal == nil {
		journal = &models.Journal{
			Datetime:    model.DateTime,
			BookID:      model.BookID,
			RefId:       payment.ID,
			Memo:        model.Description,
			IsAutomatic: true,
			Type:        enums.JournalTypes().NormalJournal,
		}
	}
	journal.RefId = payment.ID
	journal.Transactions = []*models.Transaction{}
	journal.Datetime = model.DateTime
	journal.BookID = model.BookID
	journal.TenantId = model.TenantId
	journal.Memo = model.Description

	err = tx.Model(&models.Payment{}).
		Where("id=?", payment.ID).
		Select("PersonId", "Amount", "DateTime", "Meta", "Description", "RefNumber", "BookID").
		Updates(models.Payment{
			PersonId:    model.PersonId,
			Amount:      model.Amount,
			DateTime:    model.DateTime,
			Meta:        model.Meta,
			Description: model.Description,
			RefNumber:   model.RefNumber,
			BookID:      model.BookID,
		}).Error
	if err != nil {
		if db == nil {
			schemaHelper.Rollback(tx)
		}
		utils.Log("error", err)
		return nil, err
	}

	var deleteList []*models.PaymentLine
	var updateMap map[*models.PaymentLine]*models.PaymentLine
	updateMap = make(map[*models.PaymentLine]*models.PaymentLine)
	//var updateList []*models.PaymentLine
	var insertList []*models.PaymentLine
	model.Amount = 0
	for _, modelLine := range model.Lines {
		model.Amount += modelLine.Amount
		modelLine.BookID = model.BookID
		if modelLine.ID == 0 {
			insertList = append(insertList, modelLine)
		}

	}
	for _, line := range payment.Lines {
		var exists *models.PaymentLine

		for _, modelLine := range model.Lines {
			modelLine.PaymentId = model.ID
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

		if dl.LineType == models.LineTypeCheque {
			cheque := &models.Cheque{}
			err := tx.Model(models.Cheque{}).Preload("History").Find(cheque, dl.ChequeId).Error
			if err != nil {
				utils.Log("error", err)
				if db == nil {
					schemaHelper.Rollback(tx)
				}
				return nil, err
			}

			if cheque != nil && cheque.ID > 0 {
				if cheque.ChequeStatus != models.ChequeReceived {
					err := errors.New(error_messages.DeleteChequeNotAllowed)
					utils.Log("error", err)
					if db == nil {
						schemaHelper.Rollback(tx)
					}
					return nil, err

				}

				err = tx.Model(models.Cheque{}).Delete(&cheque).Error
				if err != nil {
					utils.Log("error", err)
					if db == nil {
						schemaHelper.Rollback(tx)
					}
					return nil, err

				}

				err = tx.Model(models.ChequeHistory{}).Where(" cheque_id=? ", cheque.ID).Delete(&models.ChequeHistory{}).Error
				if err != nil {
					utils.Log("error", err)
					if db == nil {
						schemaHelper.Rollback(tx)
					}
					return nil, err

				}
			}
		}
		err = tx.Where("payment_id=? and id=?", payment.ID, dl.ID).Delete(models.PaymentLine{}).Error
		if err != nil {
			utils.Log("error", err)
			if db == nil {
				schemaHelper.Rollback(tx)
			}
			return nil, err
		}
	}
	ignoreCreateCheque := false
	for original, upd := range updateMap {

		if upd.LineType == models.LineTypeCheque {
			cheque := &models.Cheque{}
			err := tx.Model(models.Cheque{}).Preload("History").Find(cheque, original.ChequeId).Error
			if err != nil {
				utils.Log("error", err)
				if db == nil {
					schemaHelper.Rollback(tx)
				}
				return nil, err
			}

			if cheque != nil && cheque.ID > 0 {
				if cheque.ChequeStatus != models.ChequeReceived {
					err := errors.New(error_messages.DeleteChequeNotAllowed)
					utils.Log("warning", err)
					//	schemaHelper.Rollback(tx)
					ignoreCreateCheque = true

					model.Amount -= upd.Amount
					upd = original
					model.Amount += original.Amount
				} else {

					err = tx.Model(models.Cheque{}).Delete(&cheque).Error
					if err != nil {
						utils.Log("error", err)
						if db == nil {
							schemaHelper.Rollback(tx)
						}
						return nil, err
					}

					err = tx.Model(models.ChequeHistory{}).Where(" cheque_id=? ", cheque.ID).Delete(&models.ChequeHistory{}).Error
					if err != nil {
						utils.Log("error", err)
						if db == nil {
							schemaHelper.Rollback(tx)
						}
						return nil, err
					}
				}
			}
		}

		transaction := &models.Transaction{}
		transaction.TenantId = model.TenantId
		transaction.BookID = model.BookID
		transaction.Datetime = journal.Datetime
		transaction.JournalID = journal.ID

		extraAccount := extraAccountService.FindById(upd.ExtraAccountId, int(tenantId))
		if extraAccount == nil || extraAccount.ID == 0 {
			upd.ExternalCode = strings.Trim(upd.ExternalCode, " ")
			upd.ExternalName = strings.Trim(upd.ExternalName, " ")
			if upd.ExternalCode != "" && upd.ExternalName != "" {

				extType := ""
				switch upd.LineType {
				case models.LineTypeCheque:
					if model.PaymentType == models.PAY {
						extType = "bank"
					} else {
						extType = "person"
					}

					break
				case models.LineTypeBank:
					extType = "bank"
					break
				case models.LineTypeCash:
					extType = "cash"
					break
				case models.LineTypeSalary:
					extType = "salary"
					break
				}
				exAccount, err := extraAccountService.CreateByExternalCode(extType,
					upd.ExternalCode,
					upd.ExternalName,
					upd.ExternalMeta,
					uint64(tenantId),
					tx)
				if err != nil {
					utils.Log("error", err.Error())
					if db == nil {
						schemaHelper.Rollback(tx)
					}
					return nil, err
				} else if exAccount == nil {
					err = errors.New(error_messages.ExtraAccountNotFound)
					utils.Log("error", err.Error())
					if db == nil {
						schemaHelper.Rollback(tx)
					}
					return nil, err
				}
				extraAccount = exAccount

			} else {
				if db == nil {
					schemaHelper.Rollback(tx)
				}
				msg := fmt.Sprintf("%s|%d", error_messages.ExtraAccountNotFound, upd.ExtraAccountId)
				error := errors.New(msg)
				utils.Log("error", error.Error())
				return nil, error
			}
		}

		transaction, err := handleUpdateLineDetails(upd, transaction, payment.PaymentType, setting, uint64(extraAccount.Code), model.DateTime, journal.ID, tx, ignoreCreateCheque)
		if err != nil {
			if db == nil {
				schemaHelper.Rollback(tx)
			}
			utils.Log("error", err.Error())
			return nil, err
		}

		if strings.Trim(upd.Description, " ") != "" {
			transaction.Memo = upd.Description
		} else {
			transaction.Memo = model.Description
		}
		journal.Transactions = append(journal.Transactions, transaction)
		upd.BookID = model.BookID
		err = tx.Model(&models.PaymentLine{}).Where("payment_id=? and id =?", payment.ID, upd.ID).Select("*").Updates(upd).Error
		if err != nil {
			utils.Log("error", err)
			if db == nil {
				schemaHelper.Rollback(tx)
			}
			return nil, err
		}
	}

	for _, ins := range insertList {

		transaction := &models.Transaction{}
		transaction.TenantId = model.TenantId
		transaction.BookID = model.BookID
		transaction.Datetime = journal.Datetime
		transaction.JournalID = journal.ID

		ins.PaymentId = payment.ID
		ins.BookID = model.BookID

		transaction = &models.Transaction{}
		transaction.TenantId = model.TenantId
		transaction.BookID = model.BookID
		transaction.Datetime = journal.Datetime
		transaction.JournalID = journal.ID

		extraAccount := extraAccountService.FindById(ins.ExtraAccountId, int(tenantId))
		if extraAccount == nil || extraAccount.ID == 0 {

			ins.ExternalCode = strings.Trim(ins.ExternalCode, " ")
			ins.ExternalName = strings.Trim(ins.ExternalName, " ")
			if ins.ExternalCode != "" && ins.ExternalName != "" {

				extType := ""
				switch ins.LineType {
				case models.LineTypeCheque:
					if model.PaymentType == models.PAY {
						extType = "bank"
					} else {
						extType = "person"
					}

					break
				case models.LineTypeBank:
					extType = "bank"
					break
				case models.LineTypeCash:
					extType = "cash"
					break
				case models.LineTypeSalary:
					extType = "salary"
					break
				}
				exAccount, err := extraAccountService.CreateByExternalCode(extType,
					ins.ExternalCode,
					ins.ExternalName,
					ins.ExternalMeta,
					uint64(tenantId),
					tx)
				if err != nil {
					utils.Log("error", err.Error())
					if db == nil {
						schemaHelper.Rollback(tx)
					}
					return nil, err
				} else if exAccount == nil {
					err = errors.New(error_messages.ExtraAccountNotFound)
					utils.Log("error", err.Error())
					if db == nil {
						schemaHelper.Rollback(tx)
					}
					return nil, err
				}
				extraAccount = exAccount

			} else {
				if db == nil {
					schemaHelper.Rollback(tx)
				}
				msg := fmt.Sprintf("%s|%d", error_messages.ExtraAccountNotFound, ins.ExtraAccountId)
				error := errors.New(msg)
				utils.Log("error", error.Error())
				return nil, error
			}
		}

		transaction, err := handleUpdateLineDetails(ins, transaction, payment.PaymentType, setting, uint64(extraAccount.Code), model.DateTime, journal.ID, tx, false)
		if err != nil {
			if db == nil {
				schemaHelper.Rollback(tx)
			}
			utils.Log("error", err.Error())
			return nil, err
		}
		if strings.Trim(ins.Description, " ") != "" {
			transaction.Memo = ins.Description
		} else {
			transaction.Memo = model.Description
		}
		journal.Transactions = append(journal.Transactions, transaction)
		ins.BookID = model.BookID
		err = tx.Model(models.PaymentLine{}).Create(ins).Error
		if err != nil {
			utils.Log("error", err)
			if db == nil {
				schemaHelper.Rollback(tx)
			}
			return nil, err
		}
	}

	transaction := &models.Transaction{}
	transaction.TenantId = model.TenantId
	transaction.BookID = model.BookID
	transaction.Datetime = journal.Datetime
	transaction.JournalID = journal.ID

	person := extraAccountService.FindById(model.PersonId, int(tenantId))
	if person == nil || person.ID == 0 {

		// create person if not exists
		model.PersonExternalCode = strings.Trim(model.PersonExternalCode, " ")
		model.PersonExternalName = strings.Trim(model.PersonExternalName, " ")
		if model.PersonExternalCode != "" && model.PersonExternalName != "" {
			person, err = extraAccountService.CreateByExternalCode("person",
				model.PersonExternalCode,
				model.PersonExternalName,
				model.PersonExternalMeta,
				uint64(tenantId),
				tx)
			if err != nil {
				utils.Log("error", err.Error())
				schemaHelper.Rollback(tx)
				return nil, err
			} else if person == nil {
				err = errors.New(error_messages.ExtraAccountNotFound)
				utils.Log("error", err.Error())
				schemaHelper.Rollback(tx)
				return nil, err
			}
		} else {

			if db == nil {
				schemaHelper.Rollback(tx)
			}
			msg := fmt.Sprintf("%s|%d", error_messages.ExtraAccountNotFound, person.ID)
			error := errors.New(msg)
			utils.Log("error", error.Error())
			return nil, error
		}
	}

	if payment.PaymentType == models.PAY {
		transaction.Credit = 0
		transaction.Debit = model.Amount
		transaction.DefaultAccountID = uint64(setting.PayableAccountCode)
	} else {
		transaction.Credit = model.Amount
		transaction.Debit = 0
		transaction.DefaultAccountID = uint64(setting.ReceivableAccountCode)
	}

	transaction.ExtraAccountID = uint64(person.Code)

	transaction.Memo = model.Description
	journal.Transactions = append(journal.Transactions, transaction)

	savedJournal, err := journalService.UpdateByCode(journal, tx)
	if err != nil {
		utils.Log("error", err)
		if db == nil {
			schemaHelper.Rollback(tx)
		}
		return nil, err
	}

	err = tx.Model(&models.Payment{}).Where("id=?", payment.ID).Select("JournalId", "Amount").Updates(&models.Payment{JournalId: savedJournal.ID, Amount: model.Amount}).Error
	if err != nil {
		utils.Log("error", err)
		if db == nil {
			schemaHelper.Rollback(tx)
		}
		return nil, err
	}
	if db == nil {
		schemaHelper.Commit(tx)
	}

	return model, nil
}

func (service *PaymentService) GetExcelReport(data *[]models.Payment) ([]byte, error) {

	f := excelize.NewFile()
	sheetName := "Sheet1"

	// Create a new sheet.
	sheetIndex := f.NewSheet(sheetName)
	f.SetActiveSheet(sheetIndex)

	columns := map[string]interface{}{
		"A1": "شناسه",
		"B1": "شناسه سند",
		"C1": "تاریخ",
		"D1": "شخص",
		"E1": "شرح",
		"F1": "مبلغ",
	}

	style, err := f.NewStyle(config.ExcelReportHeaderStyle)
	if err == nil {
		f.SetCellStyle(sheetName, "A1", "F1", style)
	}

	for k, v := range columns {
		f.SetCellValue(sheetName, k, v)
	}

	i := 1
	for _, record := range *data {

		i++

		person := ""

		if record.Person != nil {
			person = record.Person.Name
		}
		result := map[string]interface{}{
			fmt.Sprintf("A%d", i): record.ID,
			fmt.Sprintf("B%d", i): record.JournalId,
			fmt.Sprintf("C%d", i): ptime.New(*record.DateTime).Format(config.JalaliDateTimeFormat),
			fmt.Sprintf("D%d", i): person,
			fmt.Sprintf("E%d", i): record.Description,
			fmt.Sprintf("F%d", i): record.Amount,
		}

		for k, v := range result {
			f.SetCellValue(sheetName, k, v)
		}
	}

	utils.SetExcelCellWidth(f, sheetName)

	buffer, err := f.WriteToBuffer()
	if err != nil {
		utils.Log("error", err.Error())
		return nil, err
	}
	return buffer.Bytes(), nil
}

func handleUpdateLineDetails(line *models.PaymentLine,
	transaction *models.Transaction,
	paymentType models.PaymentType,
	setting *models.Setting,
	extraAccountCode uint64,
	dateTime *time.Time,
	journalId uint64,
	tx *gorm.DB,
	ignoreCreate bool) (*models.Transaction, error) {

	if paymentType == models.PAY {
		transaction.Credit = line.Amount
		transaction.Debit = 0
	} else {
		transaction.Debit = line.Amount
		transaction.Credit = 0
	}

	switch line.LineType {
	case models.LineTypeCheque:
		chequeType := models.ReceivableCheque
		if paymentType == models.PAY {
			chequeType = models.PayableCheque
		}
		var cheque *models.Cheque
		if ignoreCreate == false {
			cheque = &models.Cheque{
				ChequeStatus:  models.ChequeReceived,
				Amount:        line.Amount,
				BankName:      line.BankName,
				BranchName:    line.BankBranch,
				ChequeType:    chequeType,
				ChequeDueDate: line.ChequeDueDate,
				ChequeNumber:  line.ChequeNumber,
				PersonId:      line.ExtraAccountId,
				BookId:        line.BookID,
			}

			err := tx.Model(&models.Cheque{}).Create(&cheque).Error
			if err != nil {
				return nil, err
			}
			line.ChequeId = cheque.ID
		} else {
			cheque = line.Cheque
		}
		if chequeType == models.PayableCheque {
			transaction.DefaultAccountID = uint64(setting.PayableDocsAccountCode)
		} else {
			transaction.DefaultAccountID = uint64(setting.ReceivableDocsAccountCode)
		}
		transaction.ExtraAccountID = extraAccountCode
		transaction.Meta = &commons2.JSONB{"cheque_id": cheque.ID}
		if ignoreCreate == false {
			err := insertChequeHistory(cheque, journalId, dateTime, tx)
			if err != nil {
				utils.Log("error", err)
				//	schemaHelper.Rollback(tx)
				return nil, err
			}
		}

		break

	case models.LineTypeCash:

		transaction.DefaultAccountID = uint64(setting.CashAccountCode)
		transaction.ExtraAccountID = extraAccountCode
		break
	case models.LineTypeBank:

		transaction.DefaultAccountID = uint64(setting.BankAccountCode)
		transaction.ExtraAccountID = extraAccountCode
		break
	case models.LineTypeSalary:
		break
	default:
		break
	}
	return transaction, nil
}

func insertChequeHistory(cheque *models.Cheque, journalId uint64, datetime *time.Time, db *gorm.DB) error {

	history := &models.ChequeHistory{
		JournalId:    journalId,
		ChequeId:     cheque.ID,
		DateTime:     datetime,
		ChequeStatus: cheque.ChequeStatus,

		Description: "",
	}

	if cheque.ChequeType == models.PayableCheque {
		history.Description = "ارایه چک"
	} else {
		history.Description = "دریافت چک"
	}
	err := db.Model(&models.ChequeHistory{}).Create(history).Error

	return err
}
