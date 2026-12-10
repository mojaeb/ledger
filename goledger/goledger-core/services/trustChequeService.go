package services

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"goledger/goledger-core/commons"
	"goledger/goledger-core/enums"
	"goledger/goledger-core/models"
	"goledger/goledger-core/schemaHelper"
	"gorm.io/gorm/clause"
)

var (
	ErrInvalidTrustCheque     = errors.New("invalid trust cheque: person, number, positive amount and due date are required")
	ErrNotTrustCheque         = errors.New("the cheque is not a trust cheque")
	ErrInvalidTrustConversion = errors.New("trust cheque conversion requires a date")
)

// validateTrustCheque normalizes and validates a trust (amanati) cheque. Trust cheques are only kept:
// they never create a journal and never change any balance.
func validateTrustCheque(cheque *models.Cheque) error {
	cheque.ChequeNumber = strings.TrimSpace(cheque.ChequeNumber)
	cheque.SayadId = strings.TrimSpace(cheque.SayadId)
	if cheque.PersonId == 0 || cheque.ChequeNumber == "" || !validAmount(cheque.Amount) || cheque.ChequeDueDate == nil {
		return ErrInvalidTrustCheque
	}
	if cheque.ChequeType != models.ReceivableCheque && cheque.ChequeType != models.PayableCheque {
		return ErrInvalidTrustCheque
	}
	// the Sayad id, when given, is a 16 digit number
	if cheque.SayadId != "" {
		if len(cheque.SayadId) != 16 {
			return ErrInvalidTrustCheque
		}
		for _, r := range cheque.SayadId {
			if r < '0' || r > '9' {
				return ErrInvalidTrustCheque
			}
		}
	}
	cheque.IsTrust = true
	cheque.ChequeStatus = models.ChequeReceived
	return nil
}

// CreateTrust stores a trust cheque without any accounting effect.
func (service *ChequeService) CreateTrust(tenantId int64, bookId uint64, cheque *models.Cheque) error {
	if err := validateTrustCheque(cheque); err != nil {
		return err
	}
	cheque.ID = 0
	cheque.BookId = bookId
	cheque.History = nil
	cheque.ProcessingBankAccountCode = 0
	tx := schemaHelper.Start(service.DB, tenantId)
	if err := tx.Omit("Person").Create(cheque).Error; err != nil {
		schemaHelper.Rollback(tx)
		return err
	}
	return schemaHelper.Commit(tx).Error
}

// DeleteTrust removes a trust cheque. Only trust cheques can be deleted this way, because deleting a
// normal cheque would leave its journals behind.
func (service *ChequeService) DeleteTrust(tenantId int64, bookId, id uint64) error {
	tx := schemaHelper.Start(service.DB, tenantId)
	var cheque models.Cheque
	if err := tx.Where("book_id = ?", bookId).First(&cheque, id).Error; err != nil {
		schemaHelper.Rollback(tx)
		return err
	}
	if !cheque.IsTrust {
		schemaHelper.Rollback(tx)
		return ErrNotTrustCheque
	}
	if err := tx.Delete(&cheque).Error; err != nil {
		schemaHelper.Rollback(tx)
		return err
	}
	return schemaHelper.Commit(tx).Error
}

// ConvertTrust turns a held cheque into a normal receivable/payable cheque. The
// opening accounting entry, cheque flag and history row are committed together.
func (service *ChequeService) ConvertTrust(tenantID int64, bookID, chequeID uint64, date *time.Time) (uint64, error) {
	if date == nil || date.IsZero() {
		return 0, ErrInvalidTrustConversion
	}
	tx := schemaHelper.Start(service.DB, tenantID)
	var cheque models.Cheque
	if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("book_id = ?", bookID).Preload("Person").First(&cheque, chequeID).Error; err != nil {
		schemaHelper.Rollback(tx)
		return 0, err
	}
	if !cheque.IsTrust {
		schemaHelper.Rollback(tx)
		return 0, ErrNotTrustCheque
	}
	if cheque.ChequeStatus != models.ChequeReceived || cheque.Person.ID == 0 {
		schemaHelper.Rollback(tx)
		return 0, ErrInvalidTrustCheque
	}

	setting, err := NewSettingService(tx).FindByTenantId(uint(tenantID))
	if err != nil {
		schemaHelper.Rollback(tx)
		return 0, err
	}
	var debitCode, creditCode int
	if cheque.ChequeType == models.ReceivableCheque {
		debitCode, creditCode = setting.ReceivableDocsAccountCode, setting.ReceivableAccountCode
	} else if cheque.ChequeType == models.PayableCheque {
		debitCode, creditCode = setting.PayableDocsAccountCode, setting.PayableAccountCode
	} else {
		schemaHelper.Rollback(tx)
		return 0, ErrInvalidTrustCheque
	}
	if debitCode <= 0 || creditCode <= 0 {
		schemaHelper.Rollback(tx)
		return 0, errors.New("trust cheque accounting accounts are not configured")
	}

	personCode := uint64(cheque.Person.Code)
	memo := fmt.Sprintf("تبدیل چک امانی شماره %s - %s", cheque.ChequeNumber, cheque.Person.Name)
	meta := &commons.JSONB{"cheque_id": cheque.ID}
	journal := models.Journal{
		TenantId:    tenantID,
		BookID:      bookID,
		Datetime:    date,
		Memo:        memo,
		Type:        enums.JournalTypes().NormalJournal,
		IsAutomatic: true,
		Transactions: []*models.Transaction{
			{TenantId: tenantID, BookID: bookID, Datetime: date, DefaultAccountID: uint64(debitCode), ExtraAccountID: personCode, Debit: cheque.Amount, Memo: memo, Meta: meta},
			{TenantId: tenantID, BookID: bookID, Datetime: date, DefaultAccountID: uint64(creditCode), ExtraAccountID: personCode, Credit: cheque.Amount, Memo: memo, Meta: meta},
		},
	}
	saved, err := NewJournalService(tx).CreateByExternalCode(journal, tx)
	if err != nil {
		schemaHelper.Rollback(tx)
		return 0, err
	}
	result := tx.Model(&models.Cheque{}).Where("id = ? AND book_id = ? AND is_trust = ?", chequeID, bookID, true).Update("is_trust", false)
	if result.Error != nil {
		schemaHelper.Rollback(tx)
		return 0, result.Error
	}
	if result.RowsAffected != 1 {
		schemaHelper.Rollback(tx)
		return 0, ErrNotTrustCheque
	}
	history := models.ChequeHistory{ChequeId: chequeID, ChequeStatus: models.ChequeReceived, DateTime: date, JournalId: saved.ID, Description: "تبدیل چک امانی به چک عادی"}
	if err := tx.Create(&history).Error; err != nil {
		schemaHelper.Rollback(tx)
		return 0, err
	}
	if err := schemaHelper.Commit(tx).Error; err != nil {
		return 0, err
	}
	return saved.ID, nil
}
