package services

import (
	"errors"
	"math"

	"github.com/shopspring/decimal"
)

var (
	ErrInvalidBankFee       = errors.New("invalid bank fee: bank account and a positive amount are required")
	ErrInvalidPosSettlement = errors.New("invalid POS settlement: amount must be positive and the fee between zero and the amount")
	ErrMissingAccountSetup  = errors.New("a required account code is not configured in the settings")
)

// treasuryLine is one side of a journal produced by the treasury operations (fee, POS settlement, transfers).
type treasuryLine struct {
	AccountCode      uint64
	ExtraAccountCode uint64
	Debit            float64
	Credit           float64
	Memo             string
}

func validAmount(v float64) bool {
	return v > 0 && !math.IsNaN(v) && !math.IsInf(v, 0)
}

// bankFeeLines: debit fee expense / credit the bank account.
func bankFeeLines(amount float64, feeAccount, bankAccount, bankExtraCode uint64) ([]treasuryLine, error) {
	if !validAmount(amount) {
		return nil, ErrInvalidBankFee
	}
	if feeAccount == 0 || bankAccount == 0 {
		return nil, ErrMissingAccountSetup
	}
	return []treasuryLine{
		{AccountCode: feeAccount, Debit: amount, Memo: "کارمزد بانک"},
		{AccountCode: bankAccount, ExtraAccountCode: bankExtraCode, Credit: amount, Memo: "کارمزد بانک"},
	}, nil
}

// posSettlementLines: debit bank (amount - fee) and fee expense (fee, when > 0) / credit the POS clearing account (amount).
// Debits and credits are computed from the same decimal values, so the journal always balances.
func posSettlementLines(amount, fee float64, bankAccount, bankExtraCode, feeAccount, clearingAccount, clearingExtraCode uint64) ([]treasuryLine, error) {
	if !validAmount(amount) || fee < 0 || math.IsNaN(fee) || fee > amount {
		return nil, ErrInvalidPosSettlement
	}
	if bankAccount == 0 || clearingAccount == 0 || (fee > 0 && feeAccount == 0) {
		return nil, ErrMissingAccountSetup
	}
	amountD, feeD := decimal.NewFromFloat(amount), decimal.NewFromFloat(fee)
	net := amountD.Sub(feeD)
	lines := []treasuryLine{}
	if net.IsPositive() {
		lines = append(lines, treasuryLine{AccountCode: bankAccount, ExtraAccountCode: bankExtraCode, Debit: net.InexactFloat64(), Memo: "تسویه‌ی کارت‌خوان"})
	}
	if feeD.IsPositive() {
		lines = append(lines, treasuryLine{AccountCode: feeAccount, Debit: feeD.InexactFloat64(), Memo: "کارمزد کارت‌خوان"})
	}
	lines = append(lines, treasuryLine{AccountCode: clearingAccount, ExtraAccountCode: clearingExtraCode, Credit: amountD.InexactFloat64(), Memo: "تسویه‌ی کارت‌خوان"})
	return lines, nil
}

// treasuryLinesBalanced reports whether the debit and credit totals are exactly equal.
func treasuryLinesBalanced(lines []treasuryLine) bool {
	debit, credit := decimal.Zero, decimal.Zero
	for _, l := range lines {
		debit = debit.Add(decimal.NewFromFloat(l.Debit))
		credit = credit.Add(decimal.NewFromFloat(l.Credit))
	}
	return len(lines) > 0 && debit.Equal(credit)
}
