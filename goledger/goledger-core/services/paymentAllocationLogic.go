package services

import (
	"errors"
	"sort"
	"time"

	"github.com/shopspring/decimal"
)

var (
	ErrAllocationExceedsPayment = errors.New("allocated amount exceeds the unallocated amount of the payment")
	ErrAllocationExceedsInvoice = errors.New("allocated amount exceeds the open amount of the invoice")
	ErrAllocationInvalid        = errors.New("allocation amounts must be positive and invoices must be distinct")
	ErrAllocationPersonMismatch = errors.New("payment and invoice belong to different persons")
)

// OpenInvoice is an invoice that still has an unpaid amount.
type OpenInvoice struct {
	ID       uint64
	DateTime *time.Time
	Amount   float64 // invoice total
	Payed    float64 // already settled
}

// Open is the unpaid amount of the invoice (never negative).
func (i OpenInvoice) Open() float64 {
	open := decimal.NewFromFloat(i.Amount).Sub(decimal.NewFromFloat(i.Payed))
	if open.IsNegative() {
		return 0
	}
	return open.InexactFloat64()
}

// AllocationLine is one invoice receiving (part of) a payment.
type AllocationLine struct {
	InvoiceID uint64  `json:"invoice_id"`
	Amount    float64 `json:"amount"`
}

// AutoAllocatePayment settles the oldest invoices first (by date, then id) until the amount is used up.
// It returns the allocations and the part of the payment that stays unallocated (advance payment).
func AutoAllocatePayment(amount float64, invoices []OpenInvoice) ([]AllocationLine, float64) {
	remaining := decimal.NewFromFloat(amount)
	sorted := append([]OpenInvoice(nil), invoices...)
	sort.SliceStable(sorted, func(a, b int) bool {
		da, db := sorted[a].DateTime, sorted[b].DateTime
		switch {
		case da == nil && db == nil:
			return sorted[a].ID < sorted[b].ID
		case da == nil:
			return false
		case db == nil:
			return true
		case da.Equal(*db):
			return sorted[a].ID < sorted[b].ID
		}
		return da.Before(*db)
	})
	var out []AllocationLine
	for _, inv := range sorted {
		if !remaining.IsPositive() {
			break
		}
		open := decimal.NewFromFloat(inv.Open())
		if !open.IsPositive() {
			continue
		}
		take := decimal.Min(open, remaining)
		out = append(out, AllocationLine{InvoiceID: inv.ID, Amount: take.InexactFloat64()})
		remaining = remaining.Sub(take)
	}
	return out, remaining.InexactFloat64()
}

// ValidateAllocations checks manual allocations: positive amounts, every invoice only once, no invoice
// over-settled, and the total not above what is still unallocated on the payment.
func ValidateAllocations(unallocated float64, lines []AllocationLine, invoices map[uint64]OpenInvoice) error {
	seen := map[uint64]bool{}
	total := decimal.Zero
	for _, line := range lines {
		if line.InvoiceID == 0 || line.Amount <= 0 || seen[line.InvoiceID] {
			return ErrAllocationInvalid
		}
		seen[line.InvoiceID] = true
		inv, ok := invoices[line.InvoiceID]
		if !ok {
			return ErrAllocationInvalid
		}
		amount := decimal.NewFromFloat(line.Amount)
		if amount.GreaterThan(decimal.NewFromFloat(inv.Open())) {
			return ErrAllocationExceedsInvoice
		}
		total = total.Add(amount)
	}
	if len(lines) == 0 {
		return ErrAllocationInvalid
	}
	if total.GreaterThan(decimal.NewFromFloat(unallocated)) {
		return ErrAllocationExceedsPayment
	}
	return nil
}

// InvoiceIsCleared is true when the settled amount covers the invoice total.
func InvoiceIsCleared(amount, payed float64) bool {
	return !decimal.NewFromFloat(payed).LessThan(decimal.NewFromFloat(amount))
}

// AddPayed returns the new settled amount (exact decimal arithmetic).
func AddPayed(payed, delta float64) float64 {
	return decimal.NewFromFloat(payed).Add(decimal.NewFromFloat(delta)).InexactFloat64()
}
