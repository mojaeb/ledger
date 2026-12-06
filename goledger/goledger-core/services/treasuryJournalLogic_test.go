package services

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestBankFeeLines(t *testing.T) {
	lines, err := bankFeeLines(25000, 6401, 1101, 55)
	assert.NoError(t, err)
	assert.True(t, treasuryLinesBalanced(lines))
	assert.Equal(t, uint64(6401), lines[0].AccountCode)
	assert.Equal(t, 25000.0, lines[0].Debit)
	assert.Equal(t, uint64(1101), lines[1].AccountCode)
	assert.Equal(t, uint64(55), lines[1].ExtraAccountCode)
	assert.Equal(t, 25000.0, lines[1].Credit)
}

func TestBankFeeLines_Invalid(t *testing.T) {
	_, err := bankFeeLines(0, 1, 1, 1)
	assert.ErrorIs(t, err, ErrInvalidBankFee)
	_, err = bankFeeLines(-5, 1, 1, 1)
	assert.ErrorIs(t, err, ErrInvalidBankFee)
	_, err = bankFeeLines(10, 0, 1, 1)
	assert.ErrorIs(t, err, ErrMissingAccountSetup)
	_, err = bankFeeLines(10, 1, 0, 1)
	assert.ErrorIs(t, err, ErrMissingAccountSetup)
}

func TestPosSettlementLines_WithFee(t *testing.T) {
	lines, err := posSettlementLines(1000000, 7000, 1101, 55, 6401, 1105, 0)
	assert.NoError(t, err)
	assert.Len(t, lines, 3)
	assert.True(t, treasuryLinesBalanced(lines))
	assert.Equal(t, 993000.0, lines[0].Debit) // bank receives net
	assert.Equal(t, 7000.0, lines[1].Debit)   // fee expense
	assert.Equal(t, 1000000.0, lines[2].Credit)
}

func TestPosSettlementLines_NoFee(t *testing.T) {
	lines, err := posSettlementLines(500, 0, 1101, 55, 0, 1105, 0)
	assert.NoError(t, err)
	assert.Len(t, lines, 2)
	assert.True(t, treasuryLinesBalanced(lines))
}

func TestPosSettlementLines_FeeEqualToAmountSkipsBankLine(t *testing.T) {
	lines, err := posSettlementLines(500, 500, 1101, 55, 6401, 1105, 0)
	assert.NoError(t, err)
	assert.Len(t, lines, 2)
	assert.True(t, treasuryLinesBalanced(lines))
}

func TestPosSettlementLines_FloatingPointStaysBalanced(t *testing.T) {
	lines, err := posSettlementLines(0.3, 0.1, 1101, 55, 6401, 1105, 0)
	assert.NoError(t, err)
	assert.True(t, treasuryLinesBalanced(lines))
}

func TestPosSettlementLines_Invalid(t *testing.T) {
	_, err := posSettlementLines(0, 0, 1, 1, 1, 1, 0)
	assert.ErrorIs(t, err, ErrInvalidPosSettlement)
	_, err = posSettlementLines(100, -1, 1, 1, 1, 1, 0)
	assert.ErrorIs(t, err, ErrInvalidPosSettlement)
	_, err = posSettlementLines(100, 101, 1, 1, 1, 1, 0)
	assert.ErrorIs(t, err, ErrInvalidPosSettlement)
	_, err = posSettlementLines(100, 5, 1, 1, 0, 1, 0)
	assert.ErrorIs(t, err, ErrMissingAccountSetup)
	_, err = posSettlementLines(100, 0, 0, 1, 1, 1, 0)
	assert.ErrorIs(t, err, ErrMissingAccountSetup)
}

func TestTreasuryLinesBalanced_Empty(t *testing.T) {
	assert.False(t, treasuryLinesBalanced(nil))
	assert.False(t, treasuryLinesBalanced([]treasuryLine{{Debit: 5}, {Credit: 4}}))
}
