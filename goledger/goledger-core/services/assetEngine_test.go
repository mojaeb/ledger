package services

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

// runAsset applies n consecutive monthly periods starting at `first`, exactly as the depreciation run does.
func runAsset(a AssetState, first Period, n int, units []float64) ([]float64, AssetState) {
	p := first
	var amounts []float64
	for i := 0; i < n; i++ {
		u := 0.0
		if i < len(units) {
			u = units[i]
		}
		amount, err := NextPeriodDepreciation(a, p, u)
		if err != nil {
			panic(err)
		}
		amounts = append(amounts, amount)
		if amount > 0 {
			a.Accumulated = AddPayed(a.Accumulated, amount)
			a.PeriodsDone++
		}
		p = NextPeriod(p)
	}
	return amounts, a
}

func total(values []float64) float64 {
	sum := 0.0
	for _, v := range values {
		sum = AddPayed(sum, v)
	}
	return sum
}

var farvardin1405 = utc(2026, 3, 21) // 1405-01-01

func TestPeriodHelpers(t *testing.T) {
	p := PeriodOf(1405, 9)
	assert.Equal(t, "1405-09", p.Key)
	assert.Equal(t, utc(2026, 11, 22), p.Start)
	assert.Equal(t, utc(2026, 12, 21), p.End)
	assert.Equal(t, p, PeriodOfDate(utc(2026, 11, 25)))
	assert.Equal(t, "1406-01", NextPeriod(PeriodOf(1405, 12)).Key)
	assert.Equal(t, utc(2027, 3, 20), PeriodOf(1405, 12).End, "Esfand 1405 has 29 days")
}

func TestStraightLine_ExactTotal(t *testing.T) {
	a := AssetState{Method: MethodStraightLine, Cost: 120000000, LifeMonths: 12, Start: farvardin1405}
	amounts, final := runAsset(a, PeriodOfDate(farvardin1405), 14, nil)
	for i := 0; i < 12; i++ {
		assert.Equal(t, 10000000.0, amounts[i], "month %d", i+1)
	}
	assert.Equal(t, 0.0, amounts[12], "nothing after the useful life")
	assert.Equal(t, 0.0, amounts[13])
	assert.Equal(t, 120000000.0, final.Accumulated)
}

func TestStraightLine_SalvageAndRoundingAbsorbedByLastMonth(t *testing.T) {
	a := AssetState{Method: MethodStraightLine, Cost: 1000000, Salvage: 100, LifeMonths: 7, Start: farvardin1405}
	amounts, final := runAsset(a, PeriodOfDate(farvardin1405), 7, nil)
	assert.Equal(t, 999900.0, total(amounts), "the total is exactly cost - salvage")
	assert.Equal(t, 999900.0, final.Accumulated)
	for _, v := range amounts {
		assert.Equal(t, float64(int64(v)), v, "whole currency units")
	}
}

func TestStraightLine_PartialFirstMonth(t *testing.T) {
	start := utc(2026, 4, 5) // 1405-01-16: in service 16 of the 31 days of Farvardin
	a := AssetState{Method: MethodStraightLine, Cost: 12400000, LifeMonths: 12, Start: start}
	amounts, final := runAsset(a, PeriodOfDate(start), 14, nil)
	assert.Equal(t, 533333.0, amounts[0], "12,400,000 / 12 x 16/31")
	assert.Greater(t, amounts[1], amounts[0])
	nonZero := 0
	for _, v := range amounts {
		if v > 0 {
			nonZero++
		}
	}
	assert.Equal(t, 12, nonZero, "a part-month counts as one period of the life")
	assert.Equal(t, 12400000.0, final.Accumulated)
}

func TestDeclining_DoubleRateAndFloorAtSalvage(t *testing.T) {
	a := AssetState{Method: MethodDeclining, Cost: 100000000, Salvage: 10000000, LifeMonths: 60, Start: farvardin1405}
	amounts, final := runAsset(a, PeriodOfDate(farvardin1405), 60, nil)
	assert.Equal(t, 3333333.0, amounts[0], "100,000,000 x 40% / 12")
	assert.Less(t, amounts[1], amounts[0], "the book value shrinks, so does the charge")
	assert.Equal(t, 90000000.0, total(amounts), "ends exactly at the salvage value")
	assert.Equal(t, 90000000.0, final.Accumulated)
	// explicit yearly rate
	b := AssetState{Method: MethodDeclining, Cost: 1200000, LifeMonths: 24, RatePercent: 30, Start: farvardin1405}
	first, _ := NextPeriodDepreciation(b, PeriodOfDate(farvardin1405), 0)
	assert.Equal(t, 30000.0, first, "1,200,000 x 30% / 12")
}

func TestSumOfYears(t *testing.T) {
	a := AssetState{Method: MethodSumOfYears, Cost: 150000000, LifeMonths: 60, Start: farvardin1405}
	amounts, final := runAsset(a, PeriodOfDate(farvardin1405), 60, nil)
	for i := 0; i < 12; i++ {
		assert.Equal(t, 4166667.0, amounts[i], "year 1: 150M x 5/15 / 12")
	}
	assert.Equal(t, 3333333.0, amounts[12], "year 2: 150M x 4/15 / 12")
	assert.Equal(t, 150000000.0, total(amounts))
	assert.Equal(t, 150000000.0, final.Accumulated)
}

func TestUnitsProduced(t *testing.T) {
	a := AssetState{Method: MethodUnitsProduced, Cost: 10000000, Salvage: 1000000, TotalUnits: 90000, Start: farvardin1405}
	amounts, final := runAsset(a, PeriodOfDate(farvardin1405), 3, []float64{9000, 100000, 50})
	assert.Equal(t, 900000.0, amounts[0], "9,000 of 90,000 units x 9,000,000")
	assert.Equal(t, 8100000.0, amounts[1], "capped at what is left")
	assert.Equal(t, 0.0, amounts[2], "fully depreciated")
	assert.Equal(t, 9000000.0, final.Accumulated)
	_, err := NextPeriodDepreciation(a, PeriodOfDate(farvardin1405), -1)
	assert.ErrorIs(t, err, ErrInvalidAsset)
}

func TestDepreciationStopsAtDisposalAndBeforeStart(t *testing.T) {
	disposal := utc(2026, 4, 5) // 1405-01-16
	a := AssetState{Method: MethodStraightLine, Cost: 12000000, LifeMonths: 12, Start: farvardin1405, Disposal: &disposal}
	first, _ := NextPeriodDepreciation(a, PeriodOf(1405, 1), 0)
	assert.Equal(t, 516129.0, first, "12M / 12 x 16/31 for the part of the month in service")
	second, _ := NextPeriodDepreciation(a, PeriodOf(1405, 2), 0)
	assert.Equal(t, 0.0, second, "a disposed asset is not depreciated")

	late := AssetState{Method: MethodStraightLine, Cost: 12000000, LifeMonths: 12, Start: utc(2026, 5, 22)} // 1405-03-01
	before, _ := NextPeriodDepreciation(late, PeriodOf(1405, 1), 0)
	assert.Equal(t, 0.0, before, "not in service yet")
	started, _ := NextPeriodDepreciation(late, PeriodOf(1405, 3), 0)
	assert.Equal(t, 1000000.0, started)
}

func TestAssetValidate(t *testing.T) {
	ok := AssetState{Method: MethodStraightLine, Cost: 1000, LifeMonths: 12, Start: farvardin1405}
	assert.NoError(t, ok.Validate())
	bad := map[string]AssetState{
		"zero cost":          {Method: MethodStraightLine, Cost: 0, LifeMonths: 12, Start: farvardin1405},
		"salvage >= cost":    {Method: MethodStraightLine, Cost: 1000, Salvage: 1000, LifeMonths: 12, Start: farvardin1405},
		"no life":            {Method: MethodStraightLine, Cost: 1000, Start: farvardin1405},
		"syd needs years":    {Method: MethodSumOfYears, Cost: 1000, LifeMonths: 18, Start: farvardin1405},
		"unknown method":     {Method: "magic", Cost: 1000, LifeMonths: 12, Start: farvardin1405},
		"units need a total": {Method: MethodUnitsProduced, Cost: 1000, Start: farvardin1405},
		"no start date":      {Method: MethodStraightLine, Cost: 1000, LifeMonths: 12},
		"rate above 100":     {Method: MethodDeclining, Cost: 1000, LifeMonths: 12, RatePercent: 150, Start: farvardin1405},
	}
	for name, a := range bad {
		assert.ErrorIs(t, a.Validate(), ErrInvalidAsset, name)
	}
}

func TestPeriodFraction(t *testing.T) {
	p := PeriodOf(1405, 1) // 31 days
	assert.True(t, PeriodFraction(p, utc(2026, 1, 1), nil).Equal(decimalOf(1)))
	half := utc(2026, 4, 5)
	assert.Equal(t, "0.5161290322580645", PeriodFraction(p, half, nil).String())
	assert.True(t, PeriodFraction(p, utc(2026, 6, 1), nil).IsZero(), "starts after the month")
	gone := utc(2026, 3, 20)
	assert.True(t, PeriodFraction(p, utc(2026, 1, 1), &gone).IsZero(), "disposed before the month")
}

func TestComputeDisposal(t *testing.T) {
	gain, _ := ComputeDisposal(100000000, 60000000, 50000000)
	assert.Equal(t, DisposalResult{BookValue: 40000000, GainLoss: 10000000}, *gain)
	loss, _ := ComputeDisposal(100000000, 60000000, 30000000)
	assert.Equal(t, -10000000.0, loss.GainLoss)
	scrap, _ := ComputeDisposal(100000000, 60000000, 0)
	assert.Equal(t, -40000000.0, scrap.GainLoss, "scrapping writes off the whole book value")
	full, _ := ComputeDisposal(100000000, 100000000, 0)
	assert.Equal(t, 0.0, full.GainLoss)
	_, err := ComputeDisposal(100, 200, 0)
	assert.ErrorIs(t, err, ErrInvalidDisposal)
	_, err = ComputeDisposal(100, 50, -1)
	assert.ErrorIs(t, err, ErrInvalidDisposal)
}

func TestDisposalLinesAlwaysBalance(t *testing.T) {
	const cash, asset, accum, gainAcc, lossAcc = 1101, 1501, 1599, 7101, 6101
	cases := []struct {
		name                         string
		cost, accumulated, proceeds float64
	}{
		{"gain", 100000000, 60000000, 50000000},
		{"loss", 100000000, 60000000, 30000000},
		{"scrap", 100000000, 60000000, 0},
		{"fully depreciated", 100000000, 100000000, 0},
		{"sold at book value", 100000000, 60000000, 40000000},
		{"never depreciated", 100000000, 0, 120000000},
	}
	for _, c := range cases {
		lines, err := disposalLines(c.cost, c.accumulated, c.proceeds, cash, 0, asset, accum, gainAcc, lossAcc)
		assert.NoError(t, err, c.name)
		assert.True(t, treasuryLinesBalanced(lines), c.name)
	}
	lines, _ := disposalLines(100000000, 60000000, 50000000, cash, 7, asset, accum, gainAcc, lossAcc)
	assert.Equal(t, 10000000.0, lines[len(lines)-1].Credit, "the gain is credited")
	assert.Equal(t, gainAcc, int(lines[len(lines)-1].AccountCode))

	_, err := disposalLines(100, 0, 150, cash, 0, asset, accum, 0, lossAcc)
	assert.ErrorIs(t, err, ErrMissingAccountSetup, "a gain needs the gain account")
	_, err = disposalLines(100, 0, 50, cash, 0, asset, accum, gainAcc, 0)
	assert.ErrorIs(t, err, ErrMissingAccountSetup, "a loss needs the loss account")
	_, err = disposalLines(100, 0, 100, 0, 0, asset, accum, gainAcc, lossAcc)
	assert.ErrorIs(t, err, ErrMissingAccountSetup, "proceeds need an account")
}

func TestDepreciationAndMaintenanceLines(t *testing.T) {
	lines, err := depreciationLines(5000, 6301, 1599, "x")
	assert.NoError(t, err)
	assert.True(t, treasuryLinesBalanced(lines))
	_, err = depreciationLines(0, 6301, 1599, "x")
	assert.ErrorIs(t, err, ErrInvalidAsset)
	_, err = depreciationLines(5, 0, 1599, "x")
	assert.ErrorIs(t, err, ErrMissingAccountSetup)

	capital, err := maintenanceLines(true, 800, 1501, 6302, 1101, 0)
	assert.NoError(t, err)
	assert.True(t, treasuryLinesBalanced(capital))
	assert.Equal(t, uint64(1501), capital[0].AccountCode, "a capital repair raises the asset account")
	expense, _ := maintenanceLines(false, 800, 1501, 6302, 1101, 9)
	assert.Equal(t, uint64(6302), expense[0].AccountCode)
	assert.Equal(t, uint64(9), expense[1].ExtraAccountCode)
	_, err = maintenanceLines(false, 800, 1501, 0, 1101, 0)
	assert.ErrorIs(t, err, ErrMissingAccountSetup)
	assert.Equal(t, "استهلاک دوره 1405-09", PeriodMemo(PeriodOf(1405, 9)))
}

var _ = time.Second
