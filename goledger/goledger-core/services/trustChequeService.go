package services

import (
	"errors"
	"strings"

	"goledger/goledger-core/models"
	"goledger/goledger-core/schemaHelper"
)

var (
	ErrInvalidTrustCheque = errors.New("invalid trust cheque: person, number, positive amount and due date are required")
	ErrNotTrustCheque     = errors.New("the cheque is not a trust cheque")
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
