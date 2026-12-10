package services

import (
	"errors"
	"fmt"
	"sort"

	"github.com/shopspring/decimal"
)

// Pure production rules: formula scaling, alternatives, multi-level expansion, estimate, cost and variance.
// Nothing here touches the database, so every figure is unit-testable.

var (
	ErrFormulaCycle     = errors.New("the formula refers to itself through its materials (circular formula)")
	ErrFormulaTooDeep   = errors.New("the formula has too many nested levels")
	ErrInvalidFormula   = errors.New("invalid formula: a product, a positive output quantity and materials with positive quantities (not the product itself) are required")
	ErrInvalidProduction = errors.New("invalid production: the produced quantity must be positive")
)

const maxFormulaDepth = 10

// FormulaItem is one material line of a formula. Qty is per OutputQty of the formula (one batch).
// Items sharing a non-empty AltGroup are alternatives: exactly one of them is consumed.
type FormulaItem struct {
	MaterialProductID uint64
	Qty               float64
	AltGroup          string
	WastePercent      float64 // allowed material waste: the consumption is Qty * (1 + waste/100)
	Priority          int     // smaller first among alternatives
}

// Formula is the recipe of one product. Labor and overhead are per OutputQty (one batch).
type Formula struct {
	ID           uint64
	ProductID    uint64
	OutputQty    float64
	LaborCost    float64
	OverheadCost float64
	Items        []FormulaItem
}

// Validate checks the structure of a single formula.
func (f Formula) Validate() error {
	if f.ProductID == 0 || f.OutputQty <= 0 || len(f.Items) == 0 || f.LaborCost < 0 || f.OverheadCost < 0 {
		return ErrInvalidFormula
	}
	for _, it := range f.Items {
		if it.MaterialProductID == 0 || it.MaterialProductID == f.ProductID || it.Qty <= 0 || it.WastePercent < 0 || it.WastePercent > 1000 {
			return ErrInvalidFormula
		}
	}
	return nil
}

// ScaleFactor is how many batches are needed for a produced quantity.
func ScaleFactor(outputQty, qty float64) decimal.Decimal {
	return decimal.NewFromFloat(qty).Div(decimal.NewFromFloat(outputQty))
}

func requiredQty(it FormulaItem, factor decimal.Decimal) decimal.Decimal {
	waste := decimal.NewFromInt(1).Add(decimal.NewFromFloat(it.WastePercent).Div(decimal.NewFromInt(100)))
	return decimal.NewFromFloat(it.Qty).Mul(factor).Mul(waste)
}

// MaterialQty is a material with a quantity (needed, consumed, ...).
type MaterialQty struct {
	ProductID uint64
	Qty       float64
}

// ResolveItems turns the formula lines into the materials to consume for the given factor. For each group of
// alternatives the first (by priority) whose full quantity is in stock is chosen; when none is fully available the
// highest-priority one is taken so the estimate shows the shortage. The result keeps the formula order.
func ResolveItems(items []FormulaItem, available map[uint64]float64, factor decimal.Decimal) []MaterialQty {
	type group struct {
		first int
		items []FormulaItem
	}
	groups := map[string]*group{}
	var order []string
	for i, it := range items {
		key := it.AltGroup
		if key == "" {
			key = fmt.Sprintf("\x00single-%d", i)
		}
		g, ok := groups[key]
		if !ok {
			g = &group{first: i}
			groups[key] = g
			order = append(order, key)
		}
		g.items = append(g.items, it)
	}
	out := make([]MaterialQty, 0, len(order))
	for _, key := range order {
		g := groups[key]
		sort.SliceStable(g.items, func(a, b int) bool { return g.items[a].Priority < g.items[b].Priority })
		chosen := g.items[0]
		for _, it := range g.items {
			if decimal.NewFromFloat(available[it.MaterialProductID]).GreaterThanOrEqual(requiredQty(it, factor)) {
				chosen = it
				break
			}
		}
		out = append(out, MaterialQty{ProductID: chosen.MaterialProductID, Qty: requiredQty(chosen, factor).InexactFloat64()})
	}
	return out
}

// Expansion is the result of expanding a formula: the raw materials to consume plus the labor and overhead of the
// formula and of every semi-finished formula that was expanded.
type Expansion struct {
	Materials []MaterialQty
	Labor     float64
	Overhead  float64
}

// ExpandFormula resolves the materials of producing qty units of root. When expandSemis is true, a material that has
// its own formula (a semi-finished product) is not taken from stock: it is produced, so its own materials, labor and
// overhead are added instead. formulas maps a product to its active formula. Cycles and very deep nesting are errors.
func ExpandFormula(root Formula, qty float64, formulas map[uint64]Formula, available map[uint64]float64, expandSemis bool) (*Expansion, error) {
	if err := root.Validate(); err != nil {
		return nil, err
	}
	if qty <= 0 {
		return nil, ErrInvalidProduction
	}
	totals := map[uint64]decimal.Decimal{}
	var order []uint64
	labor, overhead := decimal.Zero, decimal.Zero
	var walk func(f Formula, q decimal.Decimal, path map[uint64]bool, depth int) error
	walk = func(f Formula, q decimal.Decimal, path map[uint64]bool, depth int) error {
		if depth > maxFormulaDepth {
			return ErrFormulaTooDeep
		}
		if path[f.ProductID] {
			return ErrFormulaCycle
		}
		path[f.ProductID] = true
		defer delete(path, f.ProductID)
		factor := q.Div(decimal.NewFromFloat(f.OutputQty))
		labor = labor.Add(decimal.NewFromFloat(f.LaborCost).Mul(factor))
		overhead = overhead.Add(decimal.NewFromFloat(f.OverheadCost).Mul(factor))
		for _, m := range ResolveItems(f.Items, available, factor) {
			need := decimal.NewFromFloat(m.Qty)
			if sub, ok := formulas[m.ProductID]; ok && expandSemis {
				if err := sub.Validate(); err != nil {
					return err
				}
				if err := walk(sub, need, path, depth+1); err != nil {
					return err
				}
				continue
			}
			if _, seen := totals[m.ProductID]; !seen {
				order = append(order, m.ProductID)
			}
			totals[m.ProductID] = totals[m.ProductID].Add(need)
		}
		return nil
	}
	if err := walk(root, decimal.NewFromFloat(qty), map[uint64]bool{}, 0); err != nil {
		return nil, err
	}
	exp := &Expansion{Labor: labor.Round(0).InexactFloat64(), Overhead: overhead.Round(0).InexactFloat64()}
	for _, id := range order {
		exp.Materials = append(exp.Materials, MaterialQty{ProductID: id, Qty: totals[id].InexactFloat64()})
	}
	return exp, nil
}

// DetectFormulaCycle checks whether saving the candidate formula would create a loop: following the materials of
// the candidate (and of the stored formulas) must never lead back to the candidate's own product.
func DetectFormulaCycle(candidate Formula, formulas map[uint64]Formula) error {
	if err := candidate.Validate(); err != nil {
		return err
	}
	visited := map[uint64]bool{}
	var visit func(productID uint64, depth int) error
	visit = func(productID uint64, depth int) error {
		if depth > maxFormulaDepth {
			return ErrFormulaTooDeep
		}
		if productID == candidate.ProductID && depth > 0 {
			return ErrFormulaCycle
		}
		if visited[productID] {
			return nil
		}
		visited[productID] = true
		f := candidate
		if productID != candidate.ProductID {
			stored, ok := formulas[productID]
			if !ok {
				return nil
			}
			f = stored
		}
		for _, it := range f.Items {
			if err := visit(it.MaterialProductID, depth+1); err != nil {
				return err
			}
		}
		return nil
	}
	return visit(candidate.ProductID, 0)
}

// ---- estimate -------------------------------------------------------------------------------

// EstimateRow is one material of a production estimate.
type EstimateRow struct {
	ProductID uint64  `json:"product_id"`
	Required  float64 `json:"required"`
	Available float64 `json:"available"`
	Shortage  float64 `json:"shortage"`
	UnitCost  float64 `json:"unit_cost"`
	Cost      float64 `json:"cost"`
}

// Estimate is the material requirement and cost of producing a quantity.
type Estimate struct {
	Rows         []EstimateRow `json:"rows"`
	MaterialCost float64       `json:"material_cost"`
	LaborCost    float64       `json:"labor_cost"`
	OverheadCost float64       `json:"overhead_cost"`
	TotalCost    float64       `json:"total_cost"`
	UnitCost     float64       `json:"unit_cost"`
	CanProduce   bool          `json:"can_produce"`
}

// BuildEstimate prices an expansion against the stock. Material cost lines are rounded to whole currency units and
// the total is the sum of the rounded lines, so the figures on screen add up.
func BuildEstimate(exp *Expansion, qty float64, available, unitCost map[uint64]float64) (*Estimate, error) {
	if qty <= 0 {
		return nil, ErrInvalidProduction
	}
	est := &Estimate{CanProduce: true, LaborCost: exp.Labor, OverheadCost: exp.Overhead}
	material := decimal.Zero
	for _, m := range exp.Materials {
		avail := available[m.ProductID]
		shortage := decimal.NewFromFloat(m.Qty).Sub(decimal.NewFromFloat(avail))
		if shortage.IsNegative() {
			shortage = decimal.Zero
		}
		if shortage.IsPositive() {
			est.CanProduce = false
		}
		cost := decimal.NewFromFloat(m.Qty).Mul(decimal.NewFromFloat(unitCost[m.ProductID])).Round(0)
		material = material.Add(cost)
		est.Rows = append(est.Rows, EstimateRow{ProductID: m.ProductID, Required: m.Qty, Available: avail,
			Shortage: shortage.InexactFloat64(), UnitCost: unitCost[m.ProductID], Cost: cost.InexactFloat64()})
	}
	total := material.Add(decimal.NewFromFloat(exp.Labor)).Add(decimal.NewFromFloat(exp.Overhead))
	est.MaterialCost, est.TotalCost = material.InexactFloat64(), total.InexactFloat64()
	est.UnitCost = total.Div(decimal.NewFromFloat(qty)).Round(4).InexactFloat64()
	return est, nil
}

// ---- cost and variance ----------------------------------------------------------------------

// MaterialUse is a consumed material with its unit cost.
type MaterialUse struct {
	ProductID uint64
	Qty       float64
	UnitCost  float64
}

// CostResult is the cost of a finished production.
type CostResult struct {
	MaterialCost float64 `json:"material_cost"`
	LaborCost    float64 `json:"labor_cost"`
	OverheadCost float64 `json:"overhead_cost"`
	TotalCost    float64 `json:"total_cost"`
	UnitCost     float64 `json:"unit_cost"`
}

// ProductionCost computes the cost of what was really consumed: material lines rounded to whole units, plus labor
// and overhead. Unit cost = total / produced quantity (net of waste), kept to 4 decimals.
func ProductionCost(materials []MaterialUse, labor, overhead, producedQty float64) (*CostResult, error) {
	if producedQty <= 0 || labor < 0 || overhead < 0 {
		return nil, ErrInvalidProduction
	}
	material := decimal.Zero
	for _, m := range materials {
		if m.Qty < 0 || m.UnitCost < 0 {
			return nil, ErrInvalidProduction
		}
		material = material.Add(decimal.NewFromFloat(m.Qty).Mul(decimal.NewFromFloat(m.UnitCost)).Round(0))
	}
	l, o := decimal.NewFromFloat(labor).Round(0), decimal.NewFromFloat(overhead).Round(0)
	total := material.Add(l).Add(o)
	return &CostResult{
		MaterialCost: material.InexactFloat64(), LaborCost: l.InexactFloat64(), OverheadCost: o.InexactFloat64(),
		TotalCost: total.InexactFloat64(),
		UnitCost:  total.Div(decimal.NewFromFloat(producedQty)).Round(4).InexactFloat64(),
	}, nil
}

// VarianceRow compares the planned (fixed analysis) and the actual (variable analysis) use of a material.
type VarianceRow struct {
	ProductID    uint64  `json:"product_id"`
	Planned      float64 `json:"planned"`
	Actual       float64 `json:"actual"`
	QtyVariance  float64 `json:"qty_variance"`  // actual - planned; positive = over-consumption
	CostVariance float64 `json:"cost_variance"` // qty variance * unit cost
}

// VarianceRows compares planned and actual quantities per material (union of both sides, sorted by product).
func VarianceRows(planned, actual map[uint64]float64, unitCost map[uint64]float64) []VarianceRow {
	ids := map[uint64]bool{}
	for id := range planned {
		ids[id] = true
	}
	for id := range actual {
		ids[id] = true
	}
	sorted := make([]uint64, 0, len(ids))
	for id := range ids {
		sorted = append(sorted, id)
	}
	sort.Slice(sorted, func(a, b int) bool { return sorted[a] < sorted[b] })
	rows := make([]VarianceRow, 0, len(sorted))
	for _, id := range sorted {
		diff := decimal.NewFromFloat(actual[id]).Sub(decimal.NewFromFloat(planned[id]))
		rows = append(rows, VarianceRow{ProductID: id, Planned: planned[id], Actual: actual[id], QtyVariance: diff.InexactFloat64(),
			CostVariance: diff.Mul(decimal.NewFromFloat(unitCost[id])).Round(0).InexactFloat64()})
	}
	return rows
}

// productionLaborLines: debit work-in-process / credit the labor and overhead accounts. Without labor and
// overhead there is nothing to post (nil lines, nil error).
func productionLaborLines(labor, overhead float64, wip, laborAccount, overheadAccount uint64) ([]treasuryLine, error) {
	l, o := decimal.NewFromFloat(labor).Round(0), decimal.NewFromFloat(overhead).Round(0)
	if l.IsNegative() || o.IsNegative() {
		return nil, ErrInvalidProduction
	}
	if !l.IsPositive() && !o.IsPositive() {
		return nil, nil
	}
	if wip == 0 || (l.IsPositive() && laborAccount == 0) || (o.IsPositive() && overheadAccount == 0) {
		return nil, ErrMissingAccountSetup
	}
	lines := []treasuryLine{{AccountCode: wip, Debit: l.Add(o).InexactFloat64(), Memo: "دستمزد و سربار تولید"}}
	if l.IsPositive() {
		lines = append(lines, treasuryLine{AccountCode: laborAccount, Credit: l.InexactFloat64(), Memo: "دستمزد تولید"})
	}
	if o.IsPositive() {
		lines = append(lines, treasuryLine{AccountCode: overheadAccount, Credit: o.InexactFloat64(), Memo: "سربار تولید"})
	}
	return lines, nil
}
