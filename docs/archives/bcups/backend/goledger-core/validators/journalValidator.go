package validators

import (
	"github.com/pkg/errors"
	"goledger/goledger-core/error_messages"
	"goledger/goledger-core/models"
)

type JournalValidator struct {
}

func (validator *JournalValidator) Validate(journal *models.Journal) error {

	if journal == nil {
		return errors.New(error_messages.JournalEmptyError)
	} else if journal.Transactions == nil || len(journal.Transactions) == 0 {
		return errors.New(error_messages.JournalTransactionsEmptyError)
	} else if journal.BookID == 0 {
		return errors.New("Journal's book id has not set correctly")
	}

	sumDebit := 0.0
	sumCredit := 0.0

	for idx, txn := range journal.Transactions {
		if txn.Debit <= 0 && txn.Credit <= 0 {
			return errors.New(error_messages.JournalTotalDebitCreditBalanceError)
			break
		}
		sumDebit += txn.Debit
		sumCredit += txn.Credit
		journal.Transactions[idx].TenantId = journal.TenantId
		journal.Transactions[idx].BookID = journal.BookID
		journal.Transactions[idx].Datetime = journal.Datetime
		journal.Transactions[idx].JournalID = journal.ID
		if journal.Transactions[idx].Memo == "" {
			journal.Transactions[idx].Memo = journal.Memo
		}
	}

	if sumCredit != sumDebit || (sumCredit == 0 && sumDebit == 0) {
		return errors.New(error_messages.JournalTotalDebitCreditBalanceError)
	}

	return nil
}
