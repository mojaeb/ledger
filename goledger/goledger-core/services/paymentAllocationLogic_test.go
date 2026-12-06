package services

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func day(d int) *time.Time {
	t := time.Date(2026, 1, d, 0, 0, 0, 0, time.UTC)
	return &t
}

func TestAutoAllocatePayment_OldestFirstAndPartial(t *testing.T) {
	invoices := []OpenInvoice{
		{ID: 3, DateTime: day(20), Amount: 500},
		{ID: 1, DateTime: day(5), Amount: 300, Payed: 100}, // open 200
		{ID: 2, DateTime: day(10), Amount: 400},
	}
	lines, rest := AutoAllocatePayment(700, invoices)
	assert.Equal(t, []AllocationLine{{InvoiceID: 1, Amount: 200}, {InvoiceID: 2, Amount: 400}, {InvoiceID: 3, Amount: 100}}, lines)
	assert.Equal(t, 0.0, rest)
}

func TestAutoAllocatePayment_AdvanceStaysUnallocated(t *testing.T) {
	lines, rest := AutoAllocatePayment(1000, []OpenInvoice{{ID: 1, DateTime: day(1), Amount: 300}})
	assert.Equal(t, []AllocationLine{{InvoiceID: 1, Amount: 300}}, lines)
	assert.Equal(t, 700.0, rest)
}

func TestAutoAllocatePayment_SkipsClearedAndIsDeterministicOnTies(t *testing.T) {
	invoices := []OpenInvoice{
		{ID: 9, DateTime: day(1), Amount: 100},
		{ID: 4, DateTime: day(1), Amount: 100},
		{ID: 5, DateTime: day(2), Amount: 100, Payed: 100}, // already cleared
	}
	lines, _ := AutoAllocatePayment(150, invoices)
	assert.Equal(t, []AllocationLine{{InvoiceID: 4, Amount: 100}, {InvoiceID: 9, Amount: 50}}, lines)
}

func TestAutoAllocatePayment_TotalNeverExceedsPayment(t *testing.T) {
	invoices := []OpenInvoice{{ID: 1, DateTime: day(1), Amount: 0.1}, {ID: 2, DateTime: day(2), Amount: 0.2}}
	lines, rest := AutoAllocatePayment(0.3, invoices)
	total := AddPayed(AddPayed(0, lines[0].Amount), lines[1].Amount)
	assert.Equal(t, 0.3, total)
	assert.Equal(t, 0.0, rest)
}

func TestValidateAllocations(t *testing.T) {
	invoices := map[uint64]OpenInvoice{
		1: {ID: 1, Amount: 300, Payed: 100},
		2: {ID: 2, Amount: 400},
	}
	assert.NoError(t, ValidateAllocations(600, []AllocationLine{{1, 200}, {2, 400}}, invoices))
	assert.ErrorIs(t, ValidateAllocations(600, []AllocationLine{{1, 250}}, invoices), ErrAllocationExceedsInvoice)
	assert.ErrorIs(t, ValidateAllocations(500, []AllocationLine{{1, 200}, {2, 400}}, invoices), ErrAllocationExceedsPayment)
	assert.ErrorIs(t, ValidateAllocations(600, []AllocationLine{{1, 100}, {1, 50}}, invoices), ErrAllocationInvalid, "same invoice twice")
	assert.ErrorIs(t, ValidateAllocations(600, []AllocationLine{{1, 0}}, invoices), ErrAllocationInvalid)
	assert.ErrorIs(t, ValidateAllocations(600, []AllocationLine{{7, 10}}, invoices), ErrAllocationInvalid, "unknown invoice")
	assert.ErrorIs(t, ValidateAllocations(600, nil, invoices), ErrAllocationInvalid)
}

func TestInvoiceIsClearedAndAddPayed(t *testing.T) {
	assert.False(t, InvoiceIsCleared(1000, 999.99))
	assert.True(t, InvoiceIsCleared(1000, 1000))
	assert.True(t, InvoiceIsCleared(1000, 1200), "over-settled invoices count as cleared")
	assert.Equal(t, 0.3, AddPayed(0.1, 0.2))
}
