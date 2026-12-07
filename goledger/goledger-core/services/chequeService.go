package services

import (
	"errors"
	"fmt"
	"goledger/commons"
	commons2 "goledger/goledger-core/commons"
	"goledger/goledger-core/enums"
	"goledger/goledger-core/error_messages"
	"goledger/goledger-core/models"
	"goledger/goledger-core/schemaHelper"
	"goledger/helpers"
	"goledger/utils"
	"gorm.io/gorm"
	"time"
)

type ChequeService struct {
	DB *gorm.DB
}

func NewChequeService(db *gorm.DB) *ChequeService {
	return &ChequeService{DB: db}
}

//// This function reads the Payment model from the input and stores it in the database.
//func (service *ChequeService) Create(entity *models.Cheque, tenantId int64 ) (*models.Cheque, error) {
//	tx := schemaHelper.Start(service.DB,tenantId)
//
//	// check query execution has error .
//	err := tx.Create(&entity).Error
//	if err != nil {
//		schemaHelper.Rollback(tx)
//		utils.Log("error",err.Error())
//		return nil, err
//	}
//
//	schemaHelper.Commit(tx)
//	return entity, nil
//}

// This function finds Payment by given id and returns funded Book
func (service *ChequeService) FindById(id uint64, tenantId int64) (*models.Cheque, error) {
	tx := schemaHelper.Start(service.DB, tenantId)
	model := models.Cheque{}
	err := tx.Where("id=?", id).Preload("Person").Preload("History").Find(&model).Error
	if err != nil {
		schemaHelper.Rollback(tx)
		utils.Log("error", err)
		return nil, err
	}
	schemaHelper.Commit(tx)
	return &model, nil
}

/**
remove Payment from database by given book id
If the Payment is deleted, code 1 will be returned. Otherwise, code 0 will be returned
*/
func (service *ChequeService) DeleteById(id uint, tenantId int64) (int64, error) {
	tx := schemaHelper.Start(service.DB, tenantId)

	res := tx.Where("id=?", id).Delete(models.Cheque{})
	if res.Error != nil {
		schemaHelper.Rollback(tx)
		utils.Log("error", res.Error)
		return -1, res.Error
	}
	schemaHelper.Commit(tx)
	return res.RowsAffected, nil
}

//This function returns array of Cheque
func (service *ChequeService) FindAll(tenantId int, page uint, perPage uint, orderBy *commons.Ordering, filters *[]commons.Filtering) commons.ResultSet {

	params := &helpers.FindAllParams{
		TenantId: tenantId,
		Model:    models.Cheque{},
		Db:       service.DB,
		Page:     page,
		PerPage:  perPage,
		OrderBy:  orderBy,
		Filters:  filters,
		PreLoads: &[]string{"Person"},
	}
	resultSet := helpers.FindAllGeneric(params)

	return resultSet
}

// This function updates the given Book
func (service *ChequeService) Update(model *models.Cheque, tenantId int64) (*models.Cheque, error) {
	tx := schemaHelper.Start(service.DB, tenantId)
	query := tx.Where("id=?", model.ID).Model(&models.Payment{}).Select("*").Updates(&model)
	if query.Error != nil {
		return nil, query.Error
	}
	return model, nil
}

func (service *ChequeService) PassCheque(id uint64,
	datetime *time.Time,
	extraAccountCode uint64,
	entranceType string,
	tenantId int64) error {

	tx := schemaHelper.Start(service.DB, tenantId)

	journalService := NewJournalService(tx)
	settingService := NewSettingService(tx)

	setting, err := settingService.FindByTenantId(uint(tenantId))
	if err != nil {
		utils.Log("error", err.Error())
		return err
	}

	cheque := models.Cheque{}
	err = tx.Where("id=?", id).Preload("Person").Find(&cheque).Error
	if err != nil {
		utils.Log("error", err)
		schemaHelper.Rollback(tx)
		return err
	}

	if cheque.ID == 0 {
		schemaHelper.Rollback(tx)
		err = errors.New("cheque not found")
		utils.Log("error", err)
		return err
	}

	journal := &models.Journal{
		Datetime: datetime,
		BookID:   cheque.BookId,
		//	RefId:       payment.ID,
		Memo:        fmt.Sprintf("پاس کردن چک شماره %s - %s", cheque.ChequeNumber, cheque.Person.Name),
		IsAutomatic: true,
		Type:        enums.JournalTypes().NormalJournal,
	}
	journal.TenantId = tenantId

	var debitAccount uint64
	var creditAccount uint64
	var creditExtraAccountCode uint64

	if cheque.ChequeType == models.PayableCheque {
		creditAccount = uint64(setting.BankAccountCode)
		debitAccount = uint64(setting.PayableDocsAccountCode)
	} else {
		switch entranceType {
		case enums.PassChequeEntrenceTypes().CASH:
			debitAccount = uint64(setting.CashAccountCode)
			break
		case enums.PassChequeEntrenceTypes().PERSON:
			debitAccount = uint64(setting.PeopleAccountCode)
			break
		case enums.PassChequeEntrenceTypes().BANK:
			debitAccount = uint64(setting.BankAccountCode)
		default:
			debitAccount = uint64(setting.BankAccountCode)
			break

		}
		creditAccount = uint64(setting.ReceivableDocsAccountCode)
		creditExtraAccountCode = uint64(cheque.Person.Code)
	}

	switch cheque.ChequeStatus {
	case models.ChequePassed:
		err = errors.New("cheque passed already")
		break
	case models.ChequeGivenBack:
		err = removeHistoryOnUpdate(&cheque, tx)
		break
	case models.ChequeSpent:
		err = removeHistoryOnUpdate(&cheque, tx)
		break
	case models.ChequeReturned:
		err = removeHistoryOnUpdate(&cheque, tx)
		break
	case models.ChequeTransferedToBank:
		creditAccount = uint64(setting.PassingDocsAccountCode)
		creditExtraAccountCode = cheque.ProcessingBankAccountCode
		extraAccountCode = cheque.ProcessingBankAccountCode
	case models.ChequeReceived:
		break

	}

	if err != nil {
		schemaHelper.Rollback(tx)
		utils.Log("error", err)
		return err
	}

	if cheque.ChequeType == models.PayableCheque && cheque.ChequeBookID != nil {
		var chequeBook models.ChequeBook
		if err := tx.First(&chequeBook, *cheque.ChequeBookID).Error; err != nil {
			schemaHelper.Rollback(tx)
			return fmt.Errorf("load payable cheque book: %w", err)
		}
		var bank models.ExtraAccount
		if err := tx.First(&bank, chequeBook.BankExtraAccountID).Error; err != nil {
			schemaHelper.Rollback(tx)
			return fmt.Errorf("load cheque book bank account: %w", err)
		}
		if cheque.ChequeStatus == models.ChequeTransferedToBank {
			debitAccount = uint64(setting.PassingDocsAccountCode)
		}
		creditAccount = uint64(setting.BankAccountCode)
		creditExtraAccountCode = uint64(bank.Code)
	}

	res := tx.Model(&cheque).Select("ChequeStatus").Updates(&models.Cheque{ChequeStatus: models.ChequePassed})
	if res.Error != nil {
		utils.Log("error", res.Error)
		schemaHelper.Rollback(tx)
		return res.Error
	}

	if cheque.ChequeType == models.PayableCheque {
		extraAccountCode = uint64(cheque.Person.Code)
	}

	debitTnx := &models.Transaction{
		Datetime:         journal.Datetime,
		BookID:           journal.BookID,
		Memo:             fmt.Sprintf("پاس کردن چک شماره %s - %s", cheque.ChequeNumber, cheque.Person.Name),
		Debit:            cheque.Amount,
		Credit:           0,
		ExtraAccountID:   extraAccountCode,
		DefaultAccountID: debitAccount,

		Meta: &commons2.JSONB{"cheque_id": cheque.ID},
	}

	journal.Transactions = append(journal.Transactions, debitTnx)

	creditTnx := &models.Transaction{
		Datetime:         journal.Datetime,
		BookID:           journal.BookID,
		Memo:             fmt.Sprintf("پاس کردن چک شماره %s - %s", cheque.ChequeNumber, cheque.Person.Name),
		Credit:           cheque.Amount,
		Debit:            0,
		ExtraAccountID:   creditExtraAccountCode,
		DefaultAccountID: creditAccount,
		Meta:             &commons2.JSONB{"cheque_id": cheque.ID},
	}

	journal.Transactions = append(journal.Transactions, creditTnx)

	savedJournal, err := journalService.CreateByExternalCode(*journal, tx)
	if err != nil {
		utils.Log("error", err)
		schemaHelper.Rollback(tx)
		return err
	}

	history := &models.ChequeHistory{
		JournalId:    savedJournal.ID,
		ChequeId:     cheque.ID,
		DateTime:     journal.Datetime,
		ChequeStatus: models.ChequePassed,
		Description:  "بابت پاس شدن چک",
	}

	err = tx.Model(&models.ChequeHistory{}).Create(history).Error
	if err != nil {
		utils.Log("error", err)
		schemaHelper.Rollback(tx)
		return err
	}
	schemaHelper.Commit(tx)
	return nil
}

func (service *ChequeService) PassingProgressCheque(id uint64,
	datetime *time.Time,
	extraAccountCode uint64,
	tenantId int64) error {

	tx := schemaHelper.Start(service.DB, tenantId)

	journalService := NewJournalService(tx)
	settingService := NewSettingService(tx)

	setting, err := settingService.FindByTenantId(uint(tenantId))
	if err != nil {
		utils.Log("error", err.Error())
		return err
	}

	var cheque models.Cheque
	err = tx.Model(&models.Cheque{}).Preload("Person").Preload("History").Where("id=? ", id).Find(&cheque).Error
	if err != nil {
		utils.Log("error", err)
		schemaHelper.Rollback(tx)
		return err
	}

	if cheque.ID == 0 {
		schemaHelper.Rollback(tx)
		err = errors.New("cheque not found")
		utils.Log("error", err)
		return err
	}

	journal := &models.Journal{
		Datetime: datetime,
		BookID:   cheque.BookId,
		//	RefId:       payment.ID,
		Memo:        fmt.Sprintf("واگذار به بانک چک شماره %s - %s", cheque.ChequeNumber, cheque.Person.Name),
		IsAutomatic: true,
		Type:        enums.JournalTypes().NormalJournal,
	}
	journal.TenantId = tenantId
	var debitAccount uint64
	var creditAccount uint64

	debitAccount = uint64(setting.PassingDocsAccountCode)

	switch cheque.ChequeStatus {
	case models.ChequePassed:
		err = removeHistoryOnUpdate(&cheque, tx)
		break
	case models.ChequeGivenBack:
		err = removeHistoryOnUpdate(&cheque, tx)
		break
	case models.ChequeSpent:
		err = removeHistoryOnUpdate(&cheque, tx)
		break
	case models.ChequeReturned:
		err = removeHistoryOnUpdate(&cheque, tx)
		break
	case models.ChequeTransferedToBank:
		err = errors.New("cheque transferred to bank already")
	case models.ChequeReceived:
	default:
		break
	}

	if err != nil {
		utils.Log("error", err)
		schemaHelper.Rollback(tx)
		return err
	}

	if cheque.ChequeType == models.PayableCheque {
		creditAccount = uint64(setting.PayableDocsAccountCode)
	} else {
		creditAccount = uint64(setting.ReceivableDocsAccountCode)
	}

	res := tx.Model(&cheque).Select("ChequeStatus", "ProcessingBankAccountCode").Updates(&models.Cheque{ChequeStatus: models.ChequeTransferedToBank, ProcessingBankAccountCode: extraAccountCode})
	if res.Error != nil {
		utils.Log("error", res.Error)
		schemaHelper.Rollback(tx)
		return res.Error
	}

	if cheque.ChequeType == models.PayableCheque {
		extraAccountCode = uint64(cheque.Person.Code)
	}

	debitTnx := &models.Transaction{
		Datetime:         journal.Datetime,
		BookID:           journal.BookID,
		Memo:             fmt.Sprintf("واگذار به بانک چک شماره %s - %s", cheque.ChequeNumber, cheque.Person.Name),
		Debit:            cheque.Amount,
		Credit:           0,
		ExtraAccountID:   extraAccountCode,
		DefaultAccountID: debitAccount,
		Meta:             &commons2.JSONB{"cheque_id": cheque.ID},
	}

	journal.Transactions = append(journal.Transactions, debitTnx)

	creditTnx := &models.Transaction{
		Datetime:         journal.Datetime,
		BookID:           journal.BookID,
		Memo:             fmt.Sprintf("واگذار به بانک چک شماره %s - %s", cheque.ChequeNumber, cheque.Person.Name),
		Credit:           cheque.Amount,
		Debit:            0,
		ExtraAccountID:   uint64(cheque.Person.Code),
		DefaultAccountID: creditAccount,
		Meta:             &commons2.JSONB{"cheque_id": cheque.ID},
	}

	journal.Transactions = append(journal.Transactions, creditTnx)

	savedJournal, err := journalService.CreateByExternalCode(*journal, tx)
	if err != nil {
		utils.Log("error", err)
		schemaHelper.Rollback(tx)
		return err
	}

	history := &models.ChequeHistory{
		JournalId:    savedJournal.ID,
		ChequeId:     cheque.ID,
		DateTime:     journal.Datetime,
		ChequeStatus: models.ChequeTransferedToBank,
		Description:  fmt.Sprintf("واگذار به بانک چک شماره %s - %s", cheque.ChequeNumber, cheque.Person.Name),
	}

	err = tx.Model(&models.ChequeHistory{}).Create(history).Error
	if err != nil {
		utils.Log("error", err)
		schemaHelper.Rollback(tx)
		return err
	}
	schemaHelper.Commit(tx)
	return nil
}

func (service *ChequeService) GiveBackCheque(id uint64,
	datetime *time.Time,
	tenantId int64) error {

	tx := schemaHelper.Start(service.DB, tenantId)

	journalService := NewJournalService(tx)
	settingService := NewSettingService(tx)

	setting, err := settingService.FindByTenantId(uint(tenantId))
	if err != nil {
		utils.Log("error", err.Error())
		return err
	}

	var cheque models.Cheque
	err = tx.Model(&models.Cheque{}).Preload("Person").Where("id=? ", id).Find(&cheque).Error
	if err != nil {
		utils.Log("error", err)
		schemaHelper.Rollback(tx)
		return err
	}

	if cheque.ID == 0 {
		schemaHelper.Rollback(tx)
		err = errors.New("cheque not found")
		utils.Log("error", err)
		return err
	}

	journal := &models.Journal{
		Datetime: datetime,
		BookID:   cheque.BookId,
		//	RefId:       payment.ID,
		Memo:        fmt.Sprintf(" عودت چک شماره %s - %s", cheque.ChequeNumber, cheque.Person.Name),
		IsAutomatic: true,
		Type:        enums.JournalTypes().NormalJournal,
	}
	journal.TenantId = tenantId
	var debitAccount uint64
	var creditAccount uint64

	if cheque.ChequeType == models.PayableCheque {
		debitAccount = uint64(setting.PayableAccountCode)
	} else {
		debitAccount = uint64(setting.ReceivableAccountCode)
	}

	switch cheque.ChequeStatus {

	case models.ChequeGivenBack:
		err = errors.New("cheque given back already")
		break
	case models.ChequeSpent:
		err = removeHistoryOnUpdate(&cheque, tx)
		break
	case models.ChequePassed:
		err = removeHistoryOnUpdate(&cheque, tx)
		break
	case models.ChequeTransferedToBank:
		err = removeHistoryOnUpdate(&cheque, tx)
		break
	case models.ChequeReturned:
		err = removeHistoryOnUpdate(&cheque, tx)
		break
	case models.ChequeReceived:
	default:
		break
	}

	if err != nil {
		utils.Log("error", err)
		schemaHelper.Rollback(tx)
		return err
	}

	if cheque.ChequeType == models.PayableCheque {
		creditAccount = uint64(setting.PayableDocsAccountCode)
	} else {
		creditAccount = uint64(setting.ReceivableDocsAccountCode)
	}

	res := tx.Model(&cheque).Select("ChequeStatus").Updates(&models.Cheque{ChequeStatus: models.ChequeGivenBack})
	if res.Error != nil {
		utils.Log("error", res.Error)
		schemaHelper.Rollback(tx)
		return res.Error
	}

	debitTnx := &models.Transaction{
		Datetime:         journal.Datetime,
		BookID:           journal.BookID,
		Memo:             fmt.Sprintf("عودت چک شماره %s - %s", cheque.ChequeNumber, cheque.Person.Name),
		Debit:            cheque.Amount,
		Credit:           0,
		ExtraAccountID:   uint64(cheque.Person.Code),
		DefaultAccountID: debitAccount,
		Meta:             &commons2.JSONB{"cheque_id": cheque.ID},
	}

	journal.Transactions = append(journal.Transactions, debitTnx)

	creditTnx := &models.Transaction{
		Datetime:         journal.Datetime,
		BookID:           journal.BookID,
		Memo:             fmt.Sprintf("عودت چک شماره %s - %s", cheque.ChequeNumber, cheque.Person.Name),
		Credit:           cheque.Amount,
		Debit:            0,
		ExtraAccountID:   uint64(cheque.Person.Code),
		DefaultAccountID: creditAccount,
		Meta:             &commons2.JSONB{"cheque_id": cheque.ID},
	}

	journal.Transactions = append(journal.Transactions, creditTnx)

	savedJournal, err := journalService.CreateByExternalCode(*journal, tx)
	if err != nil {
		utils.Log("error", err)
		schemaHelper.Rollback(tx)
		return err
	}

	history := &models.ChequeHistory{
		JournalId:    savedJournal.ID,
		ChequeId:     cheque.ID,
		DateTime:     journal.Datetime,
		ChequeStatus: models.ChequeGivenBack,
		Description:  fmt.Sprintf("عودت چک شماره %s - %s", cheque.ChequeNumber, cheque.Person.Name),
	}

	err = tx.Model(&models.ChequeHistory{}).Create(history).Error
	if err != nil {
		utils.Log("error", err)
		schemaHelper.Rollback(tx)
		return err
	}
	schemaHelper.Commit(tx)
	return nil
}

func (service *ChequeService) BackToReceiveStatus(id uint64, tenantId uint64) error {
	tx := schemaHelper.Start(service.DB, int64(tenantId))
	var cheque models.Cheque
	err := tx.Model(&models.Cheque{}).Preload("History").Where("id=?", id).Find(&cheque).Error
	if err != nil {
		utils.Log("error", err)
		schemaHelper.Rollback(tx)
		return err
	}

	if cheque.ID == 0 {
		schemaHelper.Rollback(tx)
		err = errors.New(error_messages.ChequeNotFound)
		utils.Log("error", err)
		return err
	}
	err = removeHistoryOnUpdate(&cheque, tx)
	if err != nil {
		schemaHelper.Rollback(tx)
		utils.Log("error", err)
		return err
	}
	err = tx.Model(&cheque).Select("ChequeStatus", "ProcessingBankAccountCode").Updates(&models.Cheque{ChequeStatus: models.ChequeReceived, ProcessingBankAccountCode: 0}).Error
	if err != nil {
		schemaHelper.Rollback(tx)
		utils.Log("error", err)
		return err
	}
	schemaHelper.Commit(tx)
	return nil

}

func (service *ChequeService) ReturnCheque(id uint64,
	datetime *time.Time,
	extraAccountCode uint64,
	bookId uint64,
	tenantId int64) error {

	tx := schemaHelper.Start(service.DB, tenantId)

	journalService := NewJournalService(tx)
	settingService := NewSettingService(tx)

	setting, err := settingService.FindByTenantId(uint(tenantId))
	if err != nil {
		utils.Log("error", err.Error())
		return err
	}

	cheque := models.Cheque{}
	err = tx.Where("id=? and book_id=?", id, bookId).Preload("Person").Find(&cheque).Error
	if err != nil {
		utils.Log("error", err)
		schemaHelper.Rollback(tx)
		return err
	}

	if cheque.ID == 0 {
		schemaHelper.Rollback(tx)
		err = errors.New("cheque not found")
		utils.Log("error", err)
		return err
	}

	journal := &models.Journal{
		Datetime: datetime,
		BookID:   bookId,
		//	RefId:       payment.ID,
		Memo:        fmt.Sprintf("برگشت چک شماره %s - %s", cheque.ChequeNumber, cheque.Person.Name),
		IsAutomatic: true,
		Type:        enums.JournalTypes().NormalJournal,
	}
	journal.TenantId = tenantId

	var debitAccount uint64
	var creditAccount uint64

	if cheque.ChequeType == models.PayableCheque {
		schemaHelper.Rollback(tx)
		err = errors.New(error_messages.PayableChequeReturnNotAllowed)
		utils.Log("error", err)
		return err
	} else {
		debitAccount = uint64(setting.ReturnChequeAccountCode)
		creditAccount = uint64(setting.PassingDocsAccountCode)
	}

	switch cheque.ChequeStatus {
	case models.ChequePassed:
		err = removeHistoryOnUpdate(&cheque, tx)
		break
	case models.ChequeGivenBack:
		err = removeHistoryOnUpdate(&cheque, tx)
		break
	case models.ChequeSpent:
		err = removeHistoryOnUpdate(&cheque, tx)
		break
	case models.ChequeReturned:
		err = errors.New("cheque returned already")
		break
	case models.ChequeTransferedToBank:
		creditAccount = uint64(setting.PassingDocsAccountCode)
		break
	case models.ChequeReceived:
		creditAccount = uint64(setting.ReceivableDocsAccountCode)
		break

	}

	if err != nil {
		schemaHelper.Rollback(tx)
		utils.Log("error", err)
		return err
	}

	res := tx.Model(&cheque).Select("ChequeStatus").Updates(&models.Cheque{ChequeStatus: models.ChequeReturned})
	if res.Error != nil {
		utils.Log("error", res.Error)
		schemaHelper.Rollback(tx)
		return res.Error
	}

	debitTnx := &models.Transaction{
		Datetime:         journal.Datetime,
		BookID:           journal.BookID,
		Memo:             fmt.Sprintf("برگشت چک شماره %s - %s", cheque.ChequeNumber, cheque.Person.Name),
		Debit:            cheque.Amount,
		Credit:           0,
		ExtraAccountID:   uint64(cheque.Person.Code),
		DefaultAccountID: debitAccount,

		Meta: &commons2.JSONB{"cheque_id": cheque.ID},
	}

	journal.Transactions = append(journal.Transactions, debitTnx)

	creditTnx := &models.Transaction{
		Datetime:         journal.Datetime,
		BookID:           journal.BookID,
		Memo:             fmt.Sprintf("پاس کردن چک شماره %s - %s", cheque.ChequeNumber, cheque.Person.Name),
		Credit:           cheque.Amount,
		Debit:            0,
		ExtraAccountID:   uint64(cheque.Person.Code),
		DefaultAccountID: creditAccount,
		Meta:             &commons2.JSONB{"cheque_id": cheque.ID},
	}

	journal.Transactions = append(journal.Transactions, creditTnx)

	savedJournal, err := journalService.CreateByExternalCode(*journal, tx)
	if err != nil {
		utils.Log("error", err)
		schemaHelper.Rollback(tx)
		return err
	}

	history := &models.ChequeHistory{
		JournalId:    savedJournal.ID,
		ChequeId:     cheque.ID,
		DateTime:     journal.Datetime,
		ChequeStatus: models.ChequePassed,
		Description:  "بابت پاس شدن چک",
	}

	err = tx.Model(&models.ChequeHistory{}).Create(history).Error
	if err != nil {
		utils.Log("error", err)
		schemaHelper.Rollback(tx)
		return err
	}
	schemaHelper.Commit(tx)
	return nil
}

func removeHistoryOnUpdate(cheque *models.Cheque, tx *gorm.DB) error {

	for _, history := range cheque.History {
		if history.ChequeStatus != models.ChequeReceived {
			if err := ensureJournalMutable(tx, history.JournalId); err != nil {
				return err
			}

			err := tx.Where("journal_id=?", history.JournalId).Delete(&models.Transaction{}).Error
			if err != nil {
				return err

			}

			err = tx.Delete(&models.Journal{}, history.JournalId).Error
			if err != nil {
				return err

			}
		}
	}
	return tx.Where("cheque_id=? and cheque_status <> 1", cheque.ID).Delete(&models.ChequeHistory{}).Error
}
