package services

import (
	"errors"
	"goledger/commons"
	"goledger/goledger-core/models"
	"goledger/goledger-core/schemaHelper"
	"goledger/helpers"
	"goledger/utils"
	"gorm.io/gorm"
	"strings"
)

type TransferMoneyService struct {
	DB *gorm.DB
}

func NewTransferMoneyService(db *gorm.DB) *TransferMoneyService {

	return &TransferMoneyService{DB: db}
}

// This function reads the Payment model from the input and stores it in the database.
func (service *TransferMoneyService) Create(entity *models.TransferMoney, tenantId int64) (*models.TransferMoney, error) {

	err := entity.Validate()
	if err != nil {
		return nil, err
	}
	tx := schemaHelper.Start(service.DB, tenantId)
	entity.TenantId = tenantId

	settingServie := NewSettingService(tx)

	settings, err := settingServie.FindByTenantId(uint(tenantId))
	if err != nil {
		utils.Log("error", err.Error())
		return nil, err
	}

	extraAccountService := NewExtraAccountService(tx)

	// Create journal
	journal := &models.Journal{}
	journal.Datetime = entity.Datetime
	journal.IsAutomatic = true
	journal.BookID = entity.BookId
	journal.TenantId = entity.TenantId
	journal.Memo = entity.Description

	// Debit Transaction
	var debitAccount uint64
	debitAccount, err = getTransferAccount(entity.TypeDestination, settings)
	if err != nil {
		utils.Log("error", err.Error())
		schemaHelper.Rollback(tx)
		return nil, err
	}

	debitExtraAccount := extraAccountService.FindById(entity.ExtraAccountDestinationId, int(tenantId))
	if debitExtraAccount == nil {
		err = errors.New("extra account not found")
		utils.Log("error", err)
		schemaHelper.Rollback(tx)
		return nil, err
	}
	debitTnx := &models.Transaction{
		BookID:           entity.BookId,
		Datetime:         journal.Datetime,
		Credit:           0,
		Debit:            entity.Amount,
		DefaultAccountID: debitAccount,
		Memo:             journal.Memo,
		ExtraAccountID:   uint64(debitExtraAccount.Code),
	}
	journal.Transactions = append(journal.Transactions, debitTnx)

	// Credit transaction
	var creditAccount uint64
	creditAccount, err = getTransferAccount(entity.TypeSource, settings)
	if err != nil {
		utils.Log("error", err.Error())
		schemaHelper.Rollback(tx)
		return nil, err
	}

	creditExtraAccount := extraAccountService.FindById(entity.ExtraAccountSourceId, int(tenantId))
	if creditExtraAccount == nil {
		err = errors.New("extra account not found")
		utils.Log("error", err)
		schemaHelper.Rollback(tx)
		return nil, err
	}

	creditTnx := &models.Transaction{
		BookID:           entity.BookId,
		Datetime:         journal.Datetime,
		Credit:           entity.Amount,
		Debit:            0,
		DefaultAccountID: creditAccount,
		Memo:             journal.Memo,
		ExtraAccountID:   uint64(creditExtraAccount.Code),
	}
	journal.Transactions = append(journal.Transactions, creditTnx)

	journalService := NewJournalService(tx)
	savedJournal, err := journalService.CreateByExternalCode(*journal, tx)
	if err != nil {
		utils.Log("error", err)
		schemaHelper.Rollback(tx)
		return nil, err
	}
	entity.JournalId = savedJournal.ID

	err = tx.Model(&models.TransferMoney{}).Create(&entity).Error
	if err != nil {
		utils.Log("error", err.Error())
		schemaHelper.Rollback(tx)
		return nil, err
	}
	schemaHelper.Commit(tx)
	return entity, nil
}

func (service *TransferMoneyService) Update(entity *models.TransferMoney, tenantId int64) (*models.TransferMoney, error) {

	err := entity.Validate()
	if err != nil {
		return nil, err
	}
	entity.TenantId = tenantId
	tx := schemaHelper.Start(service.DB, tenantId)

	settingServie := NewSettingService(tx)

	settings, err := settingServie.FindByTenantId(uint(tenantId))
	if err != nil {
		utils.Log("error", err.Error())
		return nil, err
	}

	extraAccountService := NewExtraAccountService(tx)

	var transfer models.TransferMoney
	err = tx.Model(&models.TransferMoney{}).Preload("Journal").Where("id=?", entity.ID).Find(&transfer).Error
	if err != nil {
		utils.Log("error", err.Error())
		schemaHelper.Rollback(tx)
		return nil, err
	}

	// Create journal
	journal := transfer.Journal
	if transfer.Journal == nil {
		journal = &models.Journal{}
	}
	journal.Datetime = entity.Datetime
	journal.IsAutomatic = true
	journal.BookID = entity.BookId
	journal.TenantId = entity.TenantId
	journal.Memo = entity.Description

	// Debit Transaction
	var debitAccount uint64
	debitAccount, err = getTransferAccount(entity.TypeDestination, settings)
	if err != nil {
		utils.Log("error", err.Error())
		schemaHelper.Rollback(tx)
		return nil, err
	}

	debitExtraAccount := extraAccountService.FindById(entity.ExtraAccountDestinationId, int(tenantId))
	if debitExtraAccount == nil {
		err = errors.New("extra account not found")
		utils.Log("error", err)
		schemaHelper.Rollback(tx)
		return nil, err
	}
	debitTnx := &models.Transaction{
		BookID:           entity.BookId,
		Datetime:         journal.Datetime,
		Credit:           0,
		Debit:            entity.Amount,
		DefaultAccountID: debitAccount,
		Memo:             journal.Memo,
		ExtraAccountID:   uint64(debitExtraAccount.Code),
	}
	journal.Transactions = append(journal.Transactions, debitTnx)

	// Credit transaction
	var creditAccount uint64
	creditAccount, err = getTransferAccount(entity.TypeSource, settings)
	if err != nil {
		utils.Log("error", err.Error())
		schemaHelper.Rollback(tx)
		return nil, err
	}

	creditExtraAccount := extraAccountService.FindById(entity.ExtraAccountSourceId, int(tenantId))
	if creditExtraAccount == nil {
		err = errors.New("extra account not found")
		utils.Log("error", err)
		schemaHelper.Rollback(tx)
		return nil, err
	}

	creditTnx := &models.Transaction{
		BookID:           entity.BookId,
		Datetime:         journal.Datetime,
		Credit:           entity.Amount,
		Debit:            0,
		DefaultAccountID: creditAccount,
		Memo:             journal.Memo,
		ExtraAccountID:   uint64(creditExtraAccount.Code),
	}
	journal.Transactions = append(journal.Transactions, creditTnx)

	journalService := NewJournalService(tx)
	savedJournal, err := journalService.UpdateByCode(journal, tx)
	if err != nil {
		utils.Log("error", err)
		schemaHelper.Rollback(tx)
		return nil, err
	}
	entity.JournalId = savedJournal.ID

	err = tx.Model(&entity).
		Select("JournalId", "Amount", "ExtraAccountDestinationId", "ExtraAccountSourceId", "TypeDestination", "TypeSource", "Datetime", "BookId", "Description", "Ref").Updates(models.TransferMoney{
		JournalId:                 savedJournal.ID,
		Amount:                    entity.Amount,
		ExtraAccountDestinationId: entity.ExtraAccountDestinationId,
		ExtraAccountSourceId:      entity.ExtraAccountSourceId,
		TypeDestination:           entity.TypeDestination,
		TypeSource:                entity.TypeSource,
		Datetime:                  entity.Datetime,
		BookId:                    entity.BookId,
		Description:               entity.Description,
		Ref:                       entity.Ref,
	}).Error
	if err != nil {
		schemaHelper.Rollback(tx)
		utils.Log("error", err)
		return nil, err
	}

	schemaHelper.Commit(tx)
	return entity, nil
}

func getTransferAccount(transferType models.TransferMoneyType, setting *models.Setting) (uint64, error) {
	accountCode := uint64(0)
	switch transferType {
	case models.TransferMoneyBank:
		accountCode = uint64(setting.BankAccountCode)
		break
	case models.TransferMoneyCash:
		accountCode = uint64(setting.CashAccountCode)
		break
	case models.TransferMoneySalary:
		return 0, errors.New("Transfer tpye <Salary> is not implemented yet")
	default:
		return 0, errors.New("Unknown Transfer Type")
	}

	return accountCode, nil
}

// This function finds TransferMoney by given id and returns funded Book
func (service *TransferMoneyService) FindById(id uint64, tenantId int64) (*models.TransferMoney, error) {
	tx := schemaHelper.Start(service.DB, tenantId)
	var model models.TransferMoney
	err := tx.Model(&models.TransferMoney{}).Preload("ExtraAccountSource").Preload("ExtraAccountDestination").Where("id=? ", id).Find(&model).Error
	if err != nil {
		schemaHelper.Rollback(tx)
		utils.Log("error", err)
		return nil, err
	}
	schemaHelper.Commit(tx)

	if model.ID == 0 {
		return nil, nil
	}
	return &model, nil
}

func (service *TransferMoneyService) DeleteById(id uint, tenantId int) int {

	tx := schemaHelper.Start(service.DB, int64(tenantId))
	var transfer models.TransferMoney
	err := tx.Model(&models.TransferMoney{}).Preload("Journal").Where("id=?", id).Find(&transfer).Error
	if err != nil {
		utils.Log("error", err.Error())
		schemaHelper.Rollback(tx)
		return -1
	}
	if err = ensureJournalMutable(tx, transfer.JournalId); err != nil {
		schemaHelper.Rollback(tx)
		utils.Log("error", err.Error())
		return -1
	}
	err = tx.Delete(&models.Transaction{}, "journal_id=?", transfer.JournalId).Error
	if err != nil {
		utils.Log("error", err.Error())
		schemaHelper.Rollback(tx)
		return -1
	}
	err = tx.Delete(&models.Journal{}, transfer.JournalId).Error
	if err != nil {
		utils.Log("error", err.Error())
		schemaHelper.Rollback(tx)
		return -1
	}
	err = tx.Delete(&models.TransferMoney{}, transfer.ID).Error
	if err != nil {
		utils.Log("error", err.Error())
		schemaHelper.Rollback(tx)
		return -1
	}

	schemaHelper.Commit(tx)
	return 1
}

// This function returns array of TransferMoney
func (service *TransferMoneyService) FindAll(tenantId int, page uint, perPage uint, orderBy *commons.Ordering, filters *[]commons.Filtering, output string, ignorePagination bool) commons.ResultSet {

	params := &helpers.FindAllParams{
		Db:               service.DB,
		Model:            models.TransferMoney{},
		OrderBy:          orderBy,
		Filters:          filters,
		Schema:           utils.GetSchema(int64(tenantId)),
		Page:             page,
		PerPage:          perPage,
		PreLoads:         &[]string{"ExtraAccountSource", "ExtraAccountDestination"},
		TenantId:         tenantId,
		IgnorePagination: ignorePagination,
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
