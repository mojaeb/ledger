package services

import (
	"testing"

	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
)

func f(id, product uint64, out, labor, overhead float64, items ...FormulaItem) Formula {
	return Formula{ID: id, ProductID: product, OutputQty: out, LaborCost: labor, OverheadCost: overhead, Items: items}
}

func TestFormulaValidate(t *testing.T) {
	ok := f(1, 10, 1, 0, 0, FormulaItem{MaterialProductID: 1, Qty: 2})
	assert.NoError(t, ok.Validate())
	bad := []Formula{
		f(1, 0, 1, 0, 0, FormulaItem{MaterialProductID: 1, Qty: 2}),
		f(1, 10, 0, 0, 0, FormulaItem{MaterialProductID: 1, Qty: 2}),
		f(1, 10, 1, 0, 0),
		f(1, 10, 1, -1, 0, FormulaItem{MaterialProductID: 1, Qty: 2}),
		f(1, 10, 1, 0, 0, FormulaItem{MaterialProductID: 10, Qty: 2}),
		f(1, 10, 1, 0, 0, FormulaItem{MaterialProductID: 1, Qty: 0}),
		f(1, 10, 1, 0, 0, FormulaItem{MaterialProductID: 1, Qty: 1, WastePercent: -5}),
	}
	for i := range bad {
		assert.ErrorIs(t, bad[i].Validate(), ErrInvalidFormula, "case %d", i)
	}
}

func TestResolveItems_ScalesAndAddsWaste(t *testing.T) {
	items := []FormulaItem{{MaterialProductID: 1, Qty: 4, WastePercent: 10}, {MaterialProductID: 2, Qty: 1}}
	got := ResolveItems(items, nil, ScaleFactor(10, 20)) // 2 batches
	assert.Equal(t, []MaterialQty{{1, 8.8}, {2, 2}}, got)
}

func TestResolveItems_AlternativesPickFirstAvailable(t *testing.T) {
	items := []FormulaItem{
		{MaterialProductID: 5, Qty: 1},
		{MaterialProductID: 1, Qty: 3, AltGroup: "x", Priority: 1},
		{MaterialProductID: 2, Qty: 3, AltGroup: "x", Priority: 2},
	}
	one := decimal.NewFromInt(1)
	assert.Equal(t, []MaterialQty{{5, 1}, {1, 3}}, ResolveItems(items, map[uint64]float64{1: 10, 2: 10}, one), "priority 1 is available")
	assert.Equal(t, []MaterialQty{{5, 1}, {2, 3}}, ResolveItems(items, map[uint64]float64{1: 1, 2: 10}, one), "falls back to the alternative")
	assert.Equal(t, []MaterialQty{{5, 1}, {1, 3}}, ResolveItems(items, map[uint64]float64{1: 1, 2: 1}, one), "nothing available: highest priority, so the shortage shows")
}

func TestExpandFormula_MultiLevel(t *testing.T) {
	const chair, seat, wood, foam, cloth = 100, 200, 1, 2, 3
	chairF := f(1, chair, 1, 100, 0, FormulaItem{MaterialProductID: wood, Qty: 2}, FormulaItem{MaterialProductID: seat, Qty: 1})
	seatF := f(2, seat, 1, 50, 10, FormulaItem{MaterialProductID: foam, Qty: 3}, FormulaItem{MaterialProductID: cloth, Qty: 1})
	formulas := map[uint64]Formula{chair: chairF, seat: seatF}

	exp, err := ExpandFormula(chairF, 10, formulas, nil, true)
	assert.NoError(t, err)
	assert.Equal(t, []MaterialQty{{wood, 20}, {foam, 30}, {cloth, 10}}, exp.Materials)
	assert.Equal(t, 1500.0, exp.Labor, "10 chairs x 100 + 10 seats x 50")
	assert.Equal(t, 100.0, exp.Overhead)

	flat, err := ExpandFormula(chairF, 10, formulas, nil, false)
	assert.NoError(t, err)
	assert.Equal(t, []MaterialQty{{wood, 20}, {seat, 10}}, flat.Materials, "the semi-finished product is taken from stock")
	assert.Equal(t, 1000.0, flat.Labor)
}

func TestExpandFormula_SharedMaterialsAreSummed(t *testing.T) {
	a := f(1, 100, 1, 0, 0, FormulaItem{MaterialProductID: 1, Qty: 2}, FormulaItem{MaterialProductID: 200, Qty: 1})
	semi := f(2, 200, 1, 0, 0, FormulaItem{MaterialProductID: 1, Qty: 3})
	exp, err := ExpandFormula(a, 5, map[uint64]Formula{100: a, 200: semi}, nil, true)
	assert.NoError(t, err)
	assert.Equal(t, []MaterialQty{{1, 25}}, exp.Materials, "5x2 + 5x3 of the same material in one line")
}

func TestExpandFormula_CycleAndDepth(t *testing.T) {
	a := f(1, 1, 1, 0, 0, FormulaItem{MaterialProductID: 2, Qty: 1})
	b := f(2, 2, 1, 0, 0, FormulaItem{MaterialProductID: 1, Qty: 1})
	_, err := ExpandFormula(a, 1, map[uint64]Formula{1: a, 2: b}, nil, true)
	assert.ErrorIs(t, err, ErrFormulaCycle)

	formulas := map[uint64]Formula{}
	for i := uint64(1); i <= 14; i++ {
		formulas[i] = f(i, i, 1, 0, 0, FormulaItem{MaterialProductID: i + 1, Qty: 1})
	}
	_, err = ExpandFormula(formulas[1], 1, formulas, nil, true)
	assert.ErrorIs(t, err, ErrFormulaTooDeep)

	_, err = ExpandFormula(a, 0, nil, nil, true)
	assert.ErrorIs(t, err, ErrInvalidProduction)
}

func TestDetectFormulaCycle(t *testing.T) {
	stored := map[uint64]Formula{
		2: f(2, 2, 1, 0, 0, FormulaItem{MaterialProductID: 3, Qty: 1}),
		3: f(3, 3, 1, 0, 0, FormulaItem{MaterialProductID: 1, Qty: 1}),
	}
	// product 1 using product 2 would close the loop 1 -> 2 -> 3 -> 1
	assert.ErrorIs(t, DetectFormulaCycle(f(0, 1, 1, 0, 0, FormulaItem{MaterialProductID: 2, Qty: 1}), stored), ErrFormulaCycle)
	// a candidate that only uses raw materials is fine
	assert.NoError(t, DetectFormulaCycle(f(0, 1, 1, 0, 0, FormulaItem{MaterialProductID: 9, Qty: 1}), stored))
	// a candidate whose semi-finished product does not lead back is fine
	assert.NoError(t, DetectFormulaCycle(f(0, 4, 1, 0, 0, FormulaItem{MaterialProductID: 2, Qty: 1}), stored))
	// a diamond (two paths to the same material) is not a cycle
	diamond := map[uint64]Formula{
		2: f(2, 2, 1, 0, 0, FormulaItem{MaterialProductID: 9, Qty: 1}),
		3: f(3, 3, 1, 0, 0, FormulaItem{MaterialProductID: 9, Qty: 1}),
	}
	assert.NoError(t, DetectFormulaCycle(f(0, 1, 1, 0, 0, FormulaItem{MaterialProductID: 2, Qty: 1}, FormulaItem{MaterialProductID: 3, Qty: 1}), diamond))
}

func TestBuildEstimate(t *testing.T) {
	exp := &Expansion{Materials: []MaterialQty{{1, 20}, {2, 30}}, Labor: 1500, Overhead: 100}
	est, err := BuildEstimate(exp, 10, map[uint64]float64{1: 15, 2: 30}, map[uint64]float64{1: 1000, 2: 200.5})
	assert.NoError(t, err)
	assert.False(t, est.CanProduce)
	assert.Equal(t, 5.0, est.Rows[0].Shortage)
	assert.Equal(t, 0.0, est.Rows[1].Shortage)
	assert.Equal(t, 20000.0, est.Rows[0].Cost)
	assert.Equal(t, 6015.0, est.Rows[1].Cost)
	assert.Equal(t, 26015.0, est.MaterialCost)
	assert.Equal(t, 27615.0, est.TotalCost)
	assert.Equal(t, 2761.5, est.UnitCost)

	enough, _ := BuildEstimate(exp, 10, map[uint64]float64{1: 20, 2: 30}, nil)
	assert.True(t, enough.CanProduce, "exactly the required stock is enough")
	_, err = BuildEstimate(exp, 0, nil, nil)
	assert.ErrorIs(t, err, ErrInvalidProduction)
}

func TestProductionCost(t *testing.T) {
	mats := []MaterialUse{{1, 20, 1000}, {2, 30, 200.5}}
	c, err := ProductionCost(mats, 1500, 100, 10)
	assert.NoError(t, err)
	assert.Equal(t, 26015.0, c.MaterialCost)
	assert.Equal(t, 27615.0, c.TotalCost)
	assert.Equal(t, 2761.5, c.UnitCost)
	// waste: 1 of 10 units spoiled -> the same cost is spread over 9 good units
	c, _ = ProductionCost(mats, 1500, 100, 9)
	assert.Equal(t, 27615.0, c.TotalCost)
	assert.Equal(t, 3068.3333, c.UnitCost)

	_, err = ProductionCost(mats, 0, 0, 0)
	assert.ErrorIs(t, err, ErrInvalidProduction)
	_, err = ProductionCost([]MaterialUse{{1, -1, 5}}, 0, 0, 1)
	assert.ErrorIs(t, err, ErrInvalidProduction)
	c, _ = ProductionCost(nil, 500, 0, 5)
	assert.Equal(t, 100.0, c.UnitCost, "service-only production")
}

func TestProductionCost_FloatingPointRoundingKeepsTotalExact(t *testing.T) {
	// 3 lines of 33.3 each round to 33 each; the total is the sum of the rounded lines, never a re-rounded sum
	c, _ := ProductionCost([]MaterialUse{{1, 1, 33.3}, {2, 1, 33.3}, {3, 1, 33.3}}, 0.4, 0.4, 1)
	assert.Equal(t, 99.0, c.MaterialCost)
	assert.Equal(t, 99.0, c.TotalCost, "0.4 rounds to 0 for labor and overhead")
}

func TestVarianceRows(t *testing.T) {
	rows := VarianceRows(map[uint64]float64{1: 20, 2: 30}, map[uint64]float64{1: 22, 2: 30, 3: 1}, map[uint64]float64{1: 1000, 3: 50})
	assert.Equal(t, []VarianceRow{
		{ProductID: 1, Planned: 20, Actual: 22, QtyVariance: 2, CostVariance: 2000},
		{ProductID: 2, Planned: 30, Actual: 30},
		{ProductID: 3, Planned: 0, Actual: 1, QtyVariance: 1, CostVariance: 50},
	}, rows)
	under := VarianceRows(map[uint64]float64{1: 10}, map[uint64]float64{1: 8}, map[uint64]float64{1: 100})
	assert.Equal(t, -2.0, under[0].QtyVariance)
	assert.Equal(t, -200.0, under[0].CostVariance)
}

func TestProductionLaborLines(t *testing.T) {
	lines, err := productionLaborLines(1500, 100, 500, 600, 700)
	assert.NoError(t, err)
	assert.Len(t, lines, 3)
	assert.True(t, treasuryLinesBalanced(lines))
	assert.Equal(t, 1600.0, lines[0].Debit)

	lines, err = productionLaborLines(1500, 0, 500, 600, 0)
	assert.NoError(t, err)
	assert.Len(t, lines, 2)
	assert.True(t, treasuryLinesBalanced(lines))

	lines, err = productionLaborLines(0, 0, 0, 0, 0)
	assert.NoError(t, err)
	assert.Nil(t, lines, "nothing to post")

	_, err = productionLaborLines(100, 0, 0, 600, 0)
	assert.ErrorIs(t, err, ErrMissingAccountSetup)
	_, err = productionLaborLines(100, 0, 500, 0, 0)
	assert.ErrorIs(t, err, ErrMissingAccountSetup)
	_, err = productionLaborLines(-1, 0, 500, 600, 700)
	assert.ErrorIs(t, err, ErrInvalidProduction)
}
