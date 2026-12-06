package services

import (
	"errors"
	"fmt"
	"time"

	commons2 "goledger/goledger-core/commons"
	"goledger/goledger-core/enums"
	"goledger/goledger-core/models"
	"goledger/goledger-core/schemaHelper"
	"gorm.io/gorm"
)

// TreasuryService handles standalone bank fees and POS (card reader) settlement.
// Every operation creates one balanced journal in the same transaction as its own record.
type TreasuryService struct {
	DB *gorm.DB
}

func NewTreasuryService(db *gorm.DB) *TreasuryService {
	return &TreasuryService{DB: db}
}

// postTreasuryJournal turns balanced treasury lines into a saved automatic journal.
func postTreasuryJournal(tx *gorm.DB, tenantID int64, bookID uint64, datetime *time.Time, memo string, lines []treasuryLine, meta map[string]interface{}) (*models.Journal, error) {
	if !treasuryLinesBalanced(lines) {
		return nil, errors.New("treasury journal is not balanced") // programming error guard: never save an unbalanced journal
	}
	journal := &models.Journal{
		Datetime:    datetime,
		BookID:      bookID,
		Memo:        memo,
		IsAutomatic: true,
		Type:        enums.JournalTypes().NormalJournal,
	}
	journal.TenantId = tenantID
	for _, l := range lines {
		journal.Transactions = append(journal.Transactions, &models.Transaction{
			Datetime:         datetime,
			BookID:           bookID,
			Memo:             fmt.Sprintf("%s - %s", memo, l.Memo),
			Debit:            l.Debit,
			Credit:           l.Credit,
			ExtraAccountID:   l.ExtraAccountCode,
			DefaultAccountID: l.AccountCode,
			Meta:             (*commons2.JSONB)(&meta),
		})
	}
	return NewJournalService(tx).CreateByExternalCode(*journal, tx)
}

func nowIfNil(t *time.Time) *time.Time {
	if t != nil {
		return t
	}
	now := time.Now()
	return &now
}

// ---- bank fees ------------------------------------------------------------------------------

func (s *TreasuryService) CreateBankFee(tenantID int64, bookID uint64, fee *models.BankFee) error {
	if fee == nil || fee.BankExtraAccountId == 0 || !validAmount(fee.Amount) {
		return ErrInvalidBankFee
	}
	tx := schemaHelper.Start(s.DB, tenantID)
	setting, err := NewSettingService(tx).FindByTenantId(uint(tenantID))
	if err != nil || setting == nil {
		schemaHelper.Rollback(tx)
		if err == nil {
			err = ErrMissingAccountSetup
		}
		return err
	}
	var bank models.ExtraAccount
	if err := tx.First(&bank, fee.BankExtraAccountId).Error; err != nil {
		schemaHelper.Rollback(tx)
		return err
	}
	lines, err := bankFeeLines(fee.Amount, uint64(setting.BankFeeAccountCode), uint64(setting.BankAccountCode), uint64(bank.Code))
	if err != nil {
		schemaHelper.Rollback(tx)
		return err
	}
	fee.ID = 0
	fee.BookId = bookID
	fee.DateTime = nowIfNil(fee.DateTime)
	memo := fmt.Sprintf("کارمزد بانک %s", bank.Name)
	if fee.Description != "" {
		memo = fmt.Sprintf("%s - %s", memo, fee.Description)
	}
	journal, err := postTreasuryJournal(tx, tenantID, bookID, fee.DateTime, memo, lines, map[string]interface{}{"bank_fee": true})
	if err != nil {
		schemaHelper.Rollback(tx)
		return err
	}
	fee.JournalId = journal.ID
	if err := tx.Create(fee).Error; err != nil {
		schemaHelper.Rollback(tx)
		return err
	}
	return schemaHelper.Commit(tx).Error
}

func (s *TreasuryService) ListBankFees(tenantID int64, bookID uint64, bankID uint64) ([]models.BankFee, error) {
	tx := schemaHelper.Start(s.DB, tenantID)
	query := tx.Where("book_id = ?", bookID)
	if bankID != 0 {
		query = query.Where("bank_extra_account_id = ?", bankID)
	}
	var fees []models.BankFee
	if err := query.Order("date_time desc, id desc").Limit(500).Find(&fees).Error; err != nil {
		schemaHelper.Rollback(tx)
		return nil, err
	}
	schemaHelper.Commit(tx)
	return fees, nil
}

// DeleteBankFee removes the fee and its journal. The journal is deleted first (it has its own
// transaction): if the second step fails the fee row stays and can be deleted again.
func (s *TreasuryService) DeleteBankFee(tenantID int64, bookID, id uint64) error {
	tx := schemaHelper.Start(s.DB, tenantID)
	var fee models.BankFee
	if err := tx.Where("book_id = ?", bookID).First(&fee, id).Error; err != nil {
		schemaHelper.Rollback(tx)
		return err
	}
	schemaHelper.Commit(tx)
	if fee.JournalId > 0 {
		if _, err := NewJournalService(s.DB).DeleteById(fee.JournalId, int(tenantID)); err != nil {
			return err
		}
	}
	tx = schemaHelper.Start(s.DB, tenantID)
	if err := tx.Unscoped().Delete(&fee).Error; err != nil {
		schemaHelper.Rollback(tx)
		return err
	}
	return schemaHelper.Commit(tx).Error
}

// ---- POS ------------------------------------------------------------------------------------

func (s *TreasuryService) CreatePosDevice(tenantID int64, bookID uint64, device *models.PosDevice) error {
	if device == nil || device.Title == "" || device.BankExtraAccountId == 0 || device.ClearingAccountCode == 0 {
		return ErrInvalidPosSettlement
	}
	device.ID = 0
	device.BookId = bookID
	tx := schemaHelper.Start(s.DB, tenantID)
	if err := tx.Create(device).Error; err != nil {
		schemaHelper.Rollback(tx)
		return err
	}
	return schemaHelper.Commit(tx).Error
}

func (s *TreasuryService) ListPosDevices(tenantID int64, bookID uint64) ([]models.PosDevice, error) {
	tx := schemaHelper.Start(s.DB, tenantID)
	var devices []models.PosDevice
	if err := tx.Where("book_id = ?", bookID).Order("id asc").Find(&devices).Error; err != nil {
		schemaHelper.Rollback(tx)
		return nil, err
	}
	schemaHelper.Commit(tx)
	return devices, nil
}

// SettlePos records the PSP deposit: the clearing balance moves to the bank (minus the fee).
func (s *TreasuryService) SettlePos(tenantID int64, bookID uint64, settlement *models.PosSettlement) error {
	if settlement == nil || settlement.PosDeviceId == 0 || !validAmount(settlement.Amount) || settlement.Fee < 0 || settlement.Fee > settlement.Amount {
		return ErrInvalidPosSettlement
	}
	tx := schemaHelper.Start(s.DB, tenantID)
	var device models.PosDevice
	if err := tx.Where("book_id = ?", bookID).First(&device, settlement.PosDeviceId).Error; err != nil {
		schemaHelper.Rollback(tx)
		return err
	}
	var bank models.ExtraAccount
	if err := tx.First(&bank, device.BankExtraAccountId).Error; err != nil {
		schemaHelper.Rollback(tx)
		return err
	}
	setting, err := NewSettingService(tx).FindByTenantId(uint(tenantID))
	if err != nil || setting == nil {
		schemaHelper.Rollback(tx)
		if err == nil {
			err = ErrMissingAccountSetup
		}
		return err
	}
	lines, err := posSettlementLines(settlement.Amount, settlement.Fee,
		uint64(setting.BankAccountCode), uint64(bank.Code), uint64(setting.BankFeeAccountCode), device.ClearingAccountCode, 0)
	if err != nil {
		schemaHelper.Rollback(tx)
		return err
	}
	settlement.ID = 0
	settlement.BookId = bookID
	settlement.DateTime = nowIfNil(settlement.DateTime)
	journal, err := postTreasuryJournal(tx, tenantID, bookID, settlement.DateTime,
		fmt.Sprintf("تسویه‌ی کارت‌خوان %s", device.Title), lines, map[string]interface{}{"pos_device_id": device.ID})
	if err != nil {
		schemaHelper.Rollback(tx)
		return err
	}
	settlement.JournalId = journal.ID
	if err := tx.Create(settlement).Error; err != nil {
		schemaHelper.Rollback(tx)
		return err
	}
	return schemaHelper.Commit(tx).Error
}
