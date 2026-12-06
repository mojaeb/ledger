package services

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"goledger/goledger-core/models"
)

func sum(values []float64) float64 {
	total := 0.0
	for _, v := range values {
		total += v
	}
	return total
}

func TestAllocateLandedCost_SumsExactly(t *testing.T) {
	cases := []struct {
		name    string
		weights []float64
		total   float64
	}{
		{"even split with remainder", []float64{1, 1, 1}, 100},
		{"proportional to amount", []float64{1000000, 2500000, 500000}, 333333},
		{"single line gets everything", []float64{42}, 987654},
		{"zero weight line gets nothing", []float64{0, 5, 5}, 11},
		{"many lines", []float64{3, 7, 11, 13, 17, 19, 23}, 1000001},
	}
	for _, c := range cases {
		got, err := AllocateLandedCost(c.weights, c.total)
		assert.NoError(t, err, c.name)
		assert.Equal(t, c.total, sum(got), c.name)
		for i, v := range got {
			assert.GreaterOrEqual(t, v, 0.0, c.name)
			if c.weights[i] == 0 {
				assert.Equal(t, 0.0, v, c.name)
			}
		}
	}
}

func TestAllocateLandedCost_Proportional(t *testing.T) {
	got, err := AllocateLandedCost([]float64{100, 300}, 1000)
	assert.NoError(t, err)
	assert.Equal(t, []float64{250, 750}, got)
}

func TestAllocateLandedCost_LeftoverGoesToLargestRemainder(t *testing.T) {
	// 10 split 1:1:1 -> 3,3,3 with one leftover unit; ties favour the earlier line
	got, err := AllocateLandedCost([]float64{1, 1, 1}, 10)
	assert.NoError(t, err)
	assert.Equal(t, []float64{4, 3, 3}, got)
}

func TestAllocateLandedCost_Invalid(t *testing.T) {
	_, err := AllocateLandedCost(nil, 10)
	assert.ErrorIs(t, err, ErrInvalidAllocation)
	_, err = AllocateLandedCost([]float64{0, 0}, 10)
	assert.ErrorIs(t, err, ErrInvalidAllocation)
	_, err = AllocateLandedCost([]float64{1, -1}, 10)
	assert.ErrorIs(t, err, ErrInvalidAllocation)
	_, err = AllocateLandedCost([]float64{1}, -5)
	assert.ErrorIs(t, err, ErrInvalidAllocation)
	got, err := AllocateLandedCost([]float64{1, 2}, 0)
	assert.NoError(t, err)
	assert.Equal(t, []float64{0, 0}, got)
}

func TestPlanOrderConversion_PartialKeepsRemainder(t *testing.T) {
	lines := []OrderLineQty{{Ordered: 10}, {Ordered: 5}}
	updated, err := PlanOrderConversion(models.OrderStatusNew, lines, []float64{4, 0})
	assert.NoError(t, err)
	assert.Equal(t, []float64{4, 0}, updated)

	// second conversion of the same line only has the remainder available
	lines = []OrderLineQty{{Ordered: 10, Converted: 4}, {Ordered: 5}}
	assert.Equal(t, 6.0, RemainingQuantity(lines[0]))
	_, err = PlanOrderConversion(models.OrderStatusPartiallyDelivered, lines, []float64{7, 0})
	assert.ErrorIs(t, err, ErrOrderConversionExceeds)
	updated, err = PlanOrderConversion(models.OrderStatusPartiallyDelivered, lines, []float64{6, 5})
	assert.NoError(t, err)
	assert.Equal(t, []float64{10, 5}, updated)
}

func TestPlanOrderConversion_Rejections(t *testing.T) {
	lines := []OrderLineQty{{Ordered: 3}}
	_, err := PlanOrderConversion(models.OrderStatusCanceled, lines, []float64{1})
	assert.ErrorIs(t, err, ErrOrderNotConvertible)
	_, err = PlanOrderConversion(models.OrderStatusCompleted, lines, []float64{1})
	assert.ErrorIs(t, err, ErrOrderNotConvertible)
	_, err = PlanOrderConversion(models.OrderStatusNew, lines, []float64{1, 1})
	assert.ErrorIs(t, err, ErrOrderConversionMismatch)
	_, err = PlanOrderConversion(models.OrderStatusNew, lines, []float64{-1})
	assert.ErrorIs(t, err, ErrOrderConversionMismatch)
	_, err = PlanOrderConversion(models.OrderStatusNew, lines, []float64{0})
	assert.ErrorIs(t, err, ErrOrderNothingToConvert)
}

func TestOrderStatusFromLines(t *testing.T) {
	assert.Equal(t, models.OrderStatusNew, OrderStatusFromLines(models.OrderStatusNew, []OrderLineQty{{Ordered: 5}}))
	assert.Equal(t, models.OrderStatusInProgress, OrderStatusFromLines(models.OrderStatusInProgress, []OrderLineQty{{Ordered: 5}}))
	assert.Equal(t, models.OrderStatusPartiallyDelivered, OrderStatusFromLines(models.OrderStatusNew, []OrderLineQty{{Ordered: 5, Converted: 2}}))
	assert.Equal(t, models.OrderStatusCompleted, OrderStatusFromLines(models.OrderStatusPartiallyDelivered, []OrderLineQty{{Ordered: 5, Converted: 5}, {Ordered: 1, Converted: 1}}))
	assert.Equal(t, models.OrderStatusCanceled, OrderStatusFromLines(models.OrderStatusCanceled, []OrderLineQty{{Ordered: 5, Converted: 5}}))
	assert.Equal(t, models.OrderStatusNew, OrderStatusFromLines(models.OrderStatusNew, nil))
}

func TestEvaluateCredit(t *testing.T) {
	// unlimited
	assert.Equal(t, GuardDecision{Allowed: true}, EvaluateCredit(1e9, 0, 1e9, GuardBlock))
	// within limit
	assert.True(t, EvaluateCredit(500, 1000, 400, GuardBlock).Allowed)
	// exactly at the limit is fine
	assert.True(t, EvaluateCredit(500, 1000, 500, GuardBlock).Allowed)
	// exceeded: block / warn / allow
	block := EvaluateCredit(500, 1000, 600, GuardBlock)
	assert.False(t, block.Allowed)
	assert.Equal(t, 100.0, block.Exceeded)
	warn := EvaluateCredit(500, 1000, 600, GuardWarn)
	assert.True(t, warn.Allowed)
	assert.True(t, warn.Warning)
	allow := EvaluateCredit(500, 1000, 600, GuardAllow)
	assert.True(t, allow.Allowed)
	assert.False(t, allow.Warning)
}

func TestEvaluateStock(t *testing.T) {
	assert.True(t, EvaluateStock(10, 10, GuardBlock).Allowed)
	d := EvaluateStock(10, 12.5, GuardBlock)
	assert.False(t, d.Allowed)
	assert.Equal(t, 2.5, d.Exceeded)
	assert.True(t, EvaluateStock(10, 12, GuardWarn).Warning)
}

func TestCheckVersion(t *testing.T) {
	assert.NoError(t, CheckVersion(3, 3, false))
	assert.ErrorIs(t, CheckVersion(3, 2, false), ErrVersionConflict)
	assert.ErrorIs(t, CheckVersion(3, 0, false), ErrVersionConflict)
	assert.NoError(t, CheckVersion(3, 0, true), "legacy clients without a version are tolerated when enabled")
	assert.ErrorIs(t, CheckVersion(3, 2, true), ErrVersionConflict, "an explicit stale version is always rejected")
}

func TestAggregateGuardLines(t *testing.T) {
	lines := []GuardLine{
		{ProductID: 1, WarehouseID: 1, Quantity: 2},
		{ProductID: 2, WarehouseID: 1, Quantity: 1},
		{ProductID: 1, WarehouseID: 1, Quantity: 3},
		{ProductID: 1, WarehouseID: 2, Quantity: 4},
		{ProductID: 0, WarehouseID: 1, Quantity: 9},
		{ProductID: 3, WarehouseID: 1, Quantity: 0},
	}
	got := aggregateGuardLines(lines)
	assert.Equal(t, []GuardLine{
		{ProductID: 1, WarehouseID: 1, Quantity: 5},
		{ProductID: 2, WarehouseID: 1, Quantity: 1},
		{ProductID: 1, WarehouseID: 2, Quantity: 4},
	}, got)
}

func TestGuardModeFallsBackToWarn(t *testing.T) {
	assert.Equal(t, GuardWarn, guardMode(""))
	assert.Equal(t, GuardWarn, guardMode("whatever"))
	assert.Equal(t, GuardBlock, guardMode(GuardBlock))
	assert.Equal(t, GuardAllow, guardMode(GuardAllow))
}

func TestInvoiceGuardApplicability(t *testing.T) {
	assert.True(t, invoiceConsumesCredit(models.InvoiceTypeSale))
	assert.False(t, invoiceConsumesCredit(models.InvoiceTypePurchase))
	assert.True(t, invoiceConsumesStock(models.InvoiceTypeSale))
	assert.True(t, invoiceConsumesStock(models.InvoiceTypeReturnPurchase))
	assert.False(t, invoiceConsumesStock(models.InvoiceTypePurchase))
}
