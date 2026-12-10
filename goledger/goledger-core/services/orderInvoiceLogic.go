package services

import (
	"errors"
	"math"
	"sort"

	"github.com/shopspring/decimal"
	"goledger/goledger-core/models"
)

// Pure (database free) business rules of phase 2: landed-cost allocation, order conversion,
// credit/stock guards and optimistic locking. Keeping them pure makes the money math unit-testable.

var (
	ErrInvalidAllocation       = errors.New("cannot allocate cost: weights must be non-negative with a positive sum and the amount non-negative")
	ErrOrderNotConvertible     = errors.New("order is canceled or already completed")
	ErrOrderConversionMismatch = errors.New("requested quantities do not match the order lines")
	ErrOrderConversionExceeds  = errors.New("requested quantity exceeds the remaining quantity of the order line")
	ErrOrderNothingToConvert   = errors.New("no quantity was selected for conversion")
	ErrVersionConflict         = errors.New("the document was modified by someone else; reload it and try again")
)

// AllocateLandedCost splits an additional cost (freight, customs, ...) between lines in proportion
// to their weights (line amount or quantity). The result is in whole currency units and always sums
// to exactly the rounded total: the leftover units go to the lines with the largest fractional
// remainders (ties favour the earlier line), so no rial is lost or created by rounding.
func AllocateLandedCost(weights []float64, total float64) ([]float64, error) {
	if len(weights) == 0 || total < 0 || math.IsNaN(total) || math.IsInf(total, 0) {
		return nil, ErrInvalidAllocation
	}
	sumW := decimal.Zero
	w := make([]decimal.Decimal, len(weights))
	for i, weight := range weights {
		if weight < 0 || math.IsNaN(weight) || math.IsInf(weight, 0) {
			return nil, ErrInvalidAllocation
		}
		w[i] = decimal.NewFromFloat(weight)
		sumW = sumW.Add(w[i])
	}
	if sumW.IsZero() {
		return nil, ErrInvalidAllocation
	}
	totalD := decimal.NewFromFloat(total).Round(0)

	type part struct {
		index int
		floor decimal.Decimal
		rem   decimal.Decimal
	}
	parts := make([]part, len(w))
	allocated := decimal.Zero
	for i := range w {
		raw := totalD.Mul(w[i]).Div(sumW)
		fl := raw.Floor()
		parts[i] = part{index: i, floor: fl, rem: raw.Sub(fl)}
		allocated = allocated.Add(fl)
	}
	leftover := totalD.Sub(allocated).IntPart()

	order := make([]part, len(parts))
	copy(order, parts)
	sort.SliceStable(order, func(a, b int) bool { return order[a].rem.GreaterThan(order[b].rem) })
	result := make([]decimal.Decimal, len(parts))
	for i := range parts {
		result[i] = parts[i].floor
	}
	for k := int64(0); k < leftover && k < int64(len(order)); k++ {
		result[order[k].index] = result[order[k].index].Add(decimal.NewFromInt(1))
	}
	out := make([]float64, len(result))
	for i, r := range result {
		out[i] = r.InexactFloat64()
	}
	return out, nil
}

// OrderLineQty is the ordered/converted quantity pair of an order line.
type OrderLineQty struct {
	Ordered   float64
	Converted float64
}

// RemainingQuantity is what can still be invoiced for the line (never negative).
func RemainingQuantity(l OrderLineQty) float64 {
	rem := decimal.NewFromFloat(l.Ordered).Sub(decimal.NewFromFloat(l.Converted))
	if rem.IsNegative() {
		return 0
	}
	return rem.InexactFloat64()
}

// CanConvertOrder tells whether an order in the given status may still produce invoices.
func CanConvertOrder(status string) bool {
	return status != models.OrderStatusCanceled && status != models.OrderStatusCompleted
}

// OrderStatusFromLines derives the order status from its lines.
// canceled stays canceled; everything delivered -> completed; something delivered -> partially_delivered;
// nothing delivered keeps in_progress (set manually) and otherwise is new.
func OrderStatusFromLines(current string, lines []OrderLineQty) string {
	if current == models.OrderStatusCanceled {
		return models.OrderStatusCanceled
	}
	if len(lines) == 0 {
		return models.OrderStatusNew
	}
	anyConverted, allDone := false, true
	for _, l := range lines {
		if l.Converted > 0 {
			anyConverted = true
		}
		if RemainingQuantity(l) > 0 {
			allDone = false
		}
	}
	switch {
	case allDone:
		return models.OrderStatusCompleted
	case anyConverted:
		return models.OrderStatusPartiallyDelivered
	case current == models.OrderStatusInProgress:
		return models.OrderStatusInProgress
	default:
		return models.OrderStatusNew
	}
}

// PlanOrderConversion validates the requested quantities (one per line, in line order) against the
// remaining quantities and returns the new converted quantity of every line. The remainder of a
// partially converted line is preserved for a later conversion.
func PlanOrderConversion(status string, lines []OrderLineQty, requested []float64) ([]float64, error) {
	if !CanConvertOrder(status) {
		return nil, ErrOrderNotConvertible
	}
	if len(lines) != len(requested) {
		return nil, ErrOrderConversionMismatch
	}
	updated := make([]float64, len(lines))
	any := false
	for i, l := range lines {
		req := decimal.NewFromFloat(requested[i])
		if req.IsNegative() {
			return nil, ErrOrderConversionMismatch
		}
		if req.GreaterThan(decimal.NewFromFloat(RemainingQuantity(l))) {
			return nil, ErrOrderConversionExceeds
		}
		if req.IsPositive() {
			any = true
		}
		updated[i] = decimal.NewFromFloat(l.Converted).Add(req).InexactFloat64()
	}
	if !any {
		return nil, ErrOrderNothingToConvert
	}
	return updated, nil
}

// Guard modes for credit limit and stock checks.
const (
	GuardAllow = "allow"
	GuardWarn  = "warn"
	GuardBlock = "block"
)

// GuardDecision is the outcome of a credit or stock check.
type GuardDecision struct {
	Allowed  bool    `json:"allowed"`
	Warning  bool    `json:"warning"`
	Exceeded float64 `json:"exceeded"`
}

// EvaluateCredit checks the person's receivable balance after the invoice against the credit limit.
// A limit <= 0 means unlimited. mode decides what happens when the limit is exceeded.
func EvaluateCredit(balance, limit, invoiceAmount float64, mode string) GuardDecision {
	if limit <= 0 {
		return GuardDecision{Allowed: true}
	}
	exceeded := decimal.NewFromFloat(balance).Add(decimal.NewFromFloat(invoiceAmount)).Sub(decimal.NewFromFloat(limit))
	return guardByMode(exceeded, mode)
}

// EvaluateStock checks the requested quantity against the available stock.
func EvaluateStock(available, requested float64, mode string) GuardDecision {
	exceeded := decimal.NewFromFloat(requested).Sub(decimal.NewFromFloat(available))
	return guardByMode(exceeded, mode)
}

func guardByMode(exceeded decimal.Decimal, mode string) GuardDecision {
	if !exceeded.IsPositive() {
		return GuardDecision{Allowed: true}
	}
	d := GuardDecision{Exceeded: exceeded.InexactFloat64()}
	switch mode {
	case GuardBlock:
		d.Allowed = false
	case GuardWarn:
		d.Allowed, d.Warning = true, true
	default:
		d.Allowed = true
	}
	return d
}

// CheckVersion implements the optimistic lock: an update must carry the version it was based on.
// When allowLegacy is true a missing version (0) is accepted for older clients.
func CheckVersion(current, provided int, allowLegacy bool) error {
	if provided == 0 && allowLegacy {
		return nil
	}
	if provided != current {
		return ErrVersionConflict
	}
	return nil
}
