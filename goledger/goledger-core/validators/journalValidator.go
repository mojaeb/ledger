package validators

import (
	"github.com/pkg/errors"
	"github.com/shopspring/decimal"
	"goledger/goledger-core/error_messages"
	"goledger/goledger-core/models"
	"math"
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

	sumDebit := decimal.Zero
	sumCredit := decimal.Zero

	for idx, txn := range journal.Transactions {
		if txn == nil ||
			math.IsNaN(txn.Debit) || math.IsInf(txn.Debit, 0) ||
			math.IsNaN(txn.Credit) || math.IsInf(txn.Credit, 0) ||
			txn.Debit < 0 || txn.Credit < 0 ||
			(txn.Debit == 0 && txn.Credit == 0) ||
			(txn.Debit > 0 && txn.Credit > 0) {
			return errors.New(error_messages.JournalTotalDebitCreditBalanceError)
		}
		sumDebit = sumDebit.Add(decimal.NewFromFloat(txn.Debit))
		sumCredit = sumCredit.Add(decimal.NewFromFloat(txn.Credit))
		journal.Transactions[idx].TenantId = journal.TenantId
		journal.Transactions[idx].BookID = journal.BookID
		journal.Transactions[idx].Datetime = journal.Datetime
		journal.Transactions[idx].JournalID = journal.ID
		if journal.Transactions[idx].Memo == "" {
			journal.Transactions[idx].Memo = journal.Memo
		}
	}

	if !sumCredit.Equal(sumDebit) || sumCredit.IsZero() {
		return errors.New(error_messages.JournalTotalDebitCreditBalanceError)
	}

	return nil
}
