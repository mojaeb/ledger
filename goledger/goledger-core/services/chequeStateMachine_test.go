package services

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"goledger/goledger-core/models"
)

func TestChequeTransitions_ReceivableHappyPath(t *testing.T) {
	r := models.ReceivableCheque
	assert.True(t, ChequeTransitionAllowed(r, models.ChequeReceived, models.ChequeTransferedToBank))
	assert.True(t, ChequeTransitionAllowed(r, models.ChequeTransferedToBank, models.ChequePassed))
	assert.True(t, ChequeTransitionAllowed(r, models.ChequeReceived, models.ChequePassed))
	assert.True(t, ChequeTransitionAllowed(r, models.ChequeTransferedToBank, models.ChequeReturned))
}

func TestChequeTransitions_NoSkippingOrJumpingBetweenFinishedStates(t *testing.T) {
	r := models.ReceivableCheque
	// a passed cheque must first be reverted to received before anything else can happen
	assert.False(t, ChequeTransitionAllowed(r, models.ChequePassed, models.ChequeGivenBack))
	assert.False(t, ChequeTransitionAllowed(r, models.ChequePassed, models.ChequeTransferedToBank))
	assert.False(t, ChequeTransitionAllowed(r, models.ChequeReturned, models.ChequePassed))
	assert.False(t, ChequeTransitionAllowed(r, models.ChequeSpent, models.ChequeGivenBack))
	// the only way out of a finished state is back to received
	for _, from := range []models.ChequeStatus{models.ChequePassed, models.ChequeGivenBack, models.ChequeSpent, models.ChequeReturned} {
		assert.Equal(t, []models.ChequeStatus{models.ChequeReceived}, AllowedChequeTargets(r, from))
	}
}

func TestChequeTransitions_NoOpIsRejected(t *testing.T) {
	for _, chequeType := range []models.ChequeType{models.ReceivableCheque, models.PayableCheque} {
		for from := models.ChequeStatus(1); from <= 6; from++ {
			assert.False(t, ChequeTransitionAllowed(chequeType, from, from), "type %d status %d", chequeType, from)
		}
	}
}

func TestChequeTransitions_PayableRestrictions(t *testing.T) {
	p := models.PayableCheque
	assert.False(t, ChequeTransitionAllowed(p, models.ChequeReceived, models.ChequeReturned), "payable cheques cannot bounce")
	assert.False(t, ChequeTransitionAllowed(p, models.ChequeReceived, models.ChequeSpent), "payable cheques cannot be endorsed")
	assert.True(t, ChequeTransitionAllowed(p, models.ChequeReceived, models.ChequePassed))
	assert.True(t, ChequeTransitionAllowed(p, models.ChequePassed, models.ChequeReceived))
}

func TestChequeTransitions_UnknownTypeOrStatus(t *testing.T) {
	assert.False(t, ChequeTransitionAllowed(models.ChequeType(0), models.ChequeReceived, models.ChequePassed))
	assert.False(t, ChequeTransitionAllowed(models.ReceivableCheque, models.ChequeStatus(99), models.ChequePassed))
	assert.Empty(t, AllowedChequeTargets(models.ReceivableCheque, models.ChequeStatus(99)))
}

func TestAllowedChequeTargetsIsSortedAndDoesNotExposeInternalSlice(t *testing.T) {
	targets := AllowedChequeTargets(models.ReceivableCheque, models.ChequeReceived)
	assert.Equal(t, []models.ChequeStatus{
		models.ChequeTransferedToBank, models.ChequePassed, models.ChequeGivenBack, models.ChequeSpent, models.ChequeReturned,
	}, targets)
	targets[0] = 99 // mutating the copy must not corrupt the table
	assert.True(t, ChequeTransitionAllowed(models.ReceivableCheque, models.ChequeReceived, models.ChequeTransferedToBank))
}

func TestValidateTrustCheque(t *testing.T) {
	due := time.Date(2026, 5, 1, 0, 0, 0, 0, time.UTC)
	ok := &models.Cheque{PersonId: 1, ChequeNumber: " 123 ", Amount: 1000, ChequeDueDate: &due, ChequeType: models.ReceivableCheque, SayadId: "1234567890123456"}
	assert.NoError(t, validateTrustCheque(ok))
	assert.True(t, ok.IsTrust)
	assert.Equal(t, "123", ok.ChequeNumber)
	assert.Equal(t, models.ChequeStatus(models.ChequeReceived), ok.ChequeStatus)

	bad := []models.Cheque{
		{ChequeNumber: "1", Amount: 1, ChequeDueDate: &due, ChequeType: models.ReceivableCheque},                      // no person
		{PersonId: 1, Amount: 1, ChequeDueDate: &due, ChequeType: models.ReceivableCheque},                            // no number
		{PersonId: 1, ChequeNumber: "1", Amount: 0, ChequeDueDate: &due, ChequeType: models.ReceivableCheque},          // no amount
		{PersonId: 1, ChequeNumber: "1", Amount: 1, ChequeType: models.ReceivableCheque},                              // no due date
		{PersonId: 1, ChequeNumber: "1", Amount: 1, ChequeDueDate: &due},                                              // no type
		{PersonId: 1, ChequeNumber: "1", Amount: 1, ChequeDueDate: &due, ChequeType: models.PayableCheque, SayadId: "12"},  // short sayad
		{PersonId: 1, ChequeNumber: "1", Amount: 1, ChequeDueDate: &due, ChequeType: models.PayableCheque, SayadId: "12345678901234ab"},
	}
	for i := range bad {
		assert.ErrorIs(t, validateTrustCheque(&bad[i]), ErrInvalidTrustCheque, "case %d", i)
	}
}
