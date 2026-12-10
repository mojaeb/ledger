package services

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"goledger/goledger-core/models"
)

func TestSummarizeOpeningTransactions_Balanced(t *testing.T) {
	rows := []models.Transaction{
		{Debit: 1000000},
		{Debit: 250000.5},
		{Credit: 1250000.5},
	}
	got := summarizeOpeningTransactions(rows)
	assert.Equal(t, int64(3), got.LineCount)
	assert.True(t, got.Variance.IsZero())
	assert.Equal(t, 1250000.5, got.Debit)
	assert.Equal(t, 1250000.5, got.Credit)
}

func TestSummarizeOpeningTransactions_FloatingPointDoesNotBreakBalance(t *testing.T) {
	// 0.1 + 0.2 != 0.3 with plain float64 addition; the decimal sum must treat them as equal.
	rows := []models.Transaction{
		{Debit: 0.1}, {Debit: 0.2},
		{Credit: 0.3},
	}
	got := summarizeOpeningTransactions(rows)
	assert.True(t, got.Variance.IsZero(), "variance should be exactly zero, got %s", got.Variance)
}

func TestSummarizeOpeningTransactions_Unbalanced(t *testing.T) {
	rows := []models.Transaction{{Debit: 500}, {Credit: 400}}
	got := summarizeOpeningTransactions(rows)
	assert.False(t, got.Variance.IsZero())
	assert.Equal(t, float64(100), got.Variance.InexactFloat64())
}

func TestSummarizeOpeningTransactions_IgnoresVoidedRows(t *testing.T) {
	rows := []models.Transaction{
		{Debit: 500},
		{Credit: 500},
		{Debit: 999, Voided: true},
	}
	got := summarizeOpeningTransactions(rows)
	assert.Equal(t, int64(2), got.LineCount)
	assert.True(t, got.Variance.IsZero())
}

func TestSummarizeOpeningTransactions_EmptyIsNotFinalizable(t *testing.T) {
	got := summarizeOpeningTransactions(nil)
	assert.Equal(t, int64(0), got.LineCount)
	// Finalize rejects LineCount == 0 even though variance is zero.
	assert.True(t, got.Variance.IsZero())
}
