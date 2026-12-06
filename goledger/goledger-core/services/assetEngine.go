package services

import (
	"errors"
	"fmt"
	"math"
	"time"

	"github.com/shopspring/decimal"
)

// Pure fixed-asset rules: depreciation methods, monthly periods on the Jalali calendar, disposal and the
// journals they produce. No database access.

var (
	ErrInvalidAsset         = errors.New("invalid asset: cost, salvage value below cost, useful life, method and a start date are required")
	ErrInvalidDisposal      = errors.New("invalid disposal: the date must not be before the asset start and proceeds cannot be negative")
	ErrCapitalNotSupported  = errors.New("capital improvements are not supported for the sum-of-years-digits method")
)

// Depreciation methods
const (
	MethodStraightLine   = "straight"
	MethodDeclining      = "declining"
	MethodSumOfYears     = "sum_of_years"
	MethodUnitsProduced  = "units"
)

// Period is one Jalali month.
type Period struct {
	Key   string    // "1405-09"
	Start time.Time // first day
	End   time.Time // last day
}

// PeriodOf returns the Jalali month (1-12) of a Jalali year.
func PeriodOf(year, month int) Period {
	return Period{Key: jalaliPeriodKey(year, month), Start: JalaliToGregorian(year, month, 1),
		End: JalaliToGregorian(year, month, jalaliMonthLength(year, month))}
}

// PeriodOfDate returns the Jalali month that contains the date.
func PeriodOfDate(t time.Time) Period {
	y, m, _ := GregorianToJalali(t)
	return PeriodOf(y, m)
}

// NextPeriod is the month after p.
func NextPeriod(p Period) Period { return PeriodOfDate(p.End.AddDate(0, 0, 1)) }

// AssetState is everything the engine needs to know about an asset at the start of a period.
type AssetState struct {
	Method      string
	Cost        float64
	Salvage     float64
	LifeMonths  int
	RatePercent float64 // yearly rate of the declining method; 0 = double the straight-line rate
	TotalUnits  float64 // lifetime production units (units method)
	Accumulated float64 // depreciation booked so far
	PeriodsDone int     // number of periods already depreciated
	Start       time.Time
	Disposal    *time.Time // asset leaves service on this date (inclusive)
}

// Validate checks the asset parameters.
func (a AssetState) Validate() error {
	if !validAmount(a.Cost) || a.Salvage < 0 || a.Salvage >= a.Cost || a.Start.IsZero() || a.Accumulated < 0 || a.PeriodsDone < 0 || math.IsNaN(a.RatePercent) || a.RatePercent < 0 || a.RatePercent > 100 {
		return ErrInvalidAsset
	}
	switch a.Method {
	case MethodStraightLine, MethodDeclining:
		if a.LifeMonths < 1 {
			return ErrInvalidAsset
		}
	case MethodSumOfYears:
		if a.LifeMonths < 12 || a.LifeMonths%12 != 0 {
			return ErrInvalidAsset
		}
	case MethodUnitsProduced:
		if a.TotalUnits <= 0 {
			return ErrInvalidAsset
		}
	default:
		return ErrInvalidAsset
	}
	return nil
}

// PeriodFraction is the share of the month the asset was in service: days in service / days of the month. It is
// below 1 in the month of purchase and in the month of disposal, and 0 before the start and after the disposal.
func PeriodFraction(p Period, start time.Time, disposal *time.Time) decimal.Decimal {
	from := dateOnly(start)
	if p.Start.After(from) {
		from = p.Start
	}
	to := p.End
	if disposal != nil && dateOnly(*disposal).Before(to) {
		to = dateOnly(*disposal)
	}
	if to.Before(from) {
		return decimal.Zero
	}
	days := int64(to.Sub(from).Hours()/24) + 1
	total := int64(p.End.Sub(p.Start).Hours()/24) + 1
	return decimal.NewFromInt(days).Div(decimal.NewFromInt(total))
}

// NextPeriodDepreciation computes the depreciation of one period. The result is in whole currency units, never
// exceeds what is left to depreciate (cost - salvage - accumulated), and the last month of the useful life takes
// whatever remains, so the total over the life is exactly cost - salvage. units is only used by the units method.
func NextPeriodDepreciation(a AssetState, p Period, units float64) (float64, error) {
	if err := a.Validate(); err != nil {
		return 0, err
	}
	fraction := PeriodFraction(p, a.Start, a.Disposal)
	if !fraction.IsPositive() {
		return 0, nil
	}
	remaining := decimal.NewFromFloat(a.Cost).Sub(decimal.NewFromFloat(a.Salvage)).Sub(decimal.NewFromFloat(a.Accumulated))
	if !remaining.IsPositive() {
		return 0, nil
	}
	cost, salvage := decimal.NewFromFloat(a.Cost), decimal.NewFromFloat(a.Salvage)
	var amount decimal.Decimal
	monthsLeft := a.LifeMonths - a.PeriodsDone
	lastMonth := a.Method != MethodUnitsProduced && monthsLeft <= 1 && fraction.Equal(decimal.NewFromInt(1))

	switch a.Method {
	case MethodStraightLine:
		months := decimal.NewFromInt(int64(maxInt(monthsLeft, 1)))
		amount = remaining.Div(months).Mul(fraction)
	case MethodDeclining:
		rate := decimal.NewFromFloat(a.RatePercent)
		if !rate.IsPositive() {
			rate = decimal.NewFromInt(2).Mul(decimal.NewFromInt(100)).Mul(decimal.NewFromInt(12)).Div(decimal.NewFromInt(int64(a.LifeMonths)))
			if rate.GreaterThan(decimal.NewFromInt(100)) {
				rate = decimal.NewFromInt(100)
			}
		}
		bookValue := cost.Sub(decimal.NewFromFloat(a.Accumulated))
		amount = bookValue.Mul(rate).Div(decimal.NewFromInt(100)).Div(decimal.NewFromInt(12)).Mul(fraction)
	case MethodSumOfYears:
		years := int64(a.LifeMonths / 12)
		year := int64(a.PeriodsDone/12) + 1
		if year > years {
			year = years
		}
		sum := years * (years + 1) / 2
		annual := cost.Sub(salvage).Mul(decimal.NewFromInt(years - year + 1)).Div(decimal.NewFromInt(sum))
		amount = annual.Div(decimal.NewFromInt(12)).Mul(fraction)
	case MethodUnitsProduced:
		if units < 0 || math.IsNaN(units) {
			return 0, ErrInvalidAsset
		}
		amount = cost.Sub(salvage).Mul(decimal.NewFromFloat(units)).Div(decimal.NewFromFloat(a.TotalUnits))
	}
	amount = amount.Round(0)
	if lastMonth || amount.GreaterThan(remaining) {
		amount = remaining
	}
	if amount.IsNegative() {
		amount = decimal.Zero
	}
	return amount.InexactFloat64(), nil
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

// ---- disposal -------------------------------------------------------------------------------

// DisposalResult is the book value at disposal and the gain (positive) or loss (negative).
type DisposalResult struct {
	BookValue float64 `json:"book_value"`
	GainLoss  float64 `json:"gain_loss"`
}

// ComputeDisposal: book value = cost - accumulated depreciation; gain/loss = proceeds - book value.
func ComputeDisposal(cost, accumulated, proceeds float64) (*DisposalResult, error) {
	if !validAmount(cost) || accumulated < 0 || accumulated > cost || proceeds < 0 {
		return nil, ErrInvalidDisposal
	}
	book := decimal.NewFromFloat(cost).Sub(decimal.NewFromFloat(accumulated))
	return &DisposalResult{BookValue: book.InexactFloat64(), GainLoss: decimal.NewFromFloat(proceeds).Sub(book).InexactFloat64()}, nil
}

// depreciationLines: debit depreciation expense / credit accumulated depreciation.
func depreciationLines(amount float64, expense, accumulated uint64, memo string) ([]treasuryLine, error) {
	if !validAmount(amount) {
		return nil, ErrInvalidAsset
	}
	if expense == 0 || accumulated == 0 {
		return nil, ErrMissingAccountSetup
	}
	return []treasuryLine{
		{AccountCode: expense, Debit: amount, Memo: memo},
		{AccountCode: accumulated, Credit: amount, Memo: memo},
	}, nil
}

// disposalLines books the removal of an asset: the proceeds and the accumulated depreciation are debited, the
// asset cost is credited, and the difference goes to a gain (credit) or loss (debit) account. The journal always
// balances because the gain/loss is exactly proceeds + accumulated - cost.
func disposalLines(cost, accumulated, proceeds float64, proceedsAccount, proceedsExtra, assetAcc, accumAcc, gainAcc, lossAcc uint64) ([]treasuryLine, error) {
	result, err := ComputeDisposal(cost, accumulated, proceeds)
	if err != nil {
		return nil, err
	}
	if assetAcc == 0 || (accumulated > 0 && accumAcc == 0) || (proceeds > 0 && proceedsAccount == 0) {
		return nil, ErrMissingAccountSetup
	}
	var lines []treasuryLine
	if proceeds > 0 {
		lines = append(lines, treasuryLine{AccountCode: proceedsAccount, ExtraAccountCode: proceedsExtra, Debit: proceeds, Memo: "وصول بهای فروش دارایی"})
	}
	if accumulated > 0 {
		lines = append(lines, treasuryLine{AccountCode: accumAcc, Debit: accumulated, Memo: "برگشت استهلاک انباشته"})
	}
	lines = append(lines, treasuryLine{AccountCode: assetAcc, Credit: cost, Memo: "خروج دارایی"})
	switch {
	case result.GainLoss > 0:
		if gainAcc == 0 {
			return nil, ErrMissingAccountSetup
		}
		lines = append(lines, treasuryLine{AccountCode: gainAcc, Credit: result.GainLoss, Memo: "سود خروج دارایی"})
	case result.GainLoss < 0:
		if lossAcc == 0 {
			return nil, ErrMissingAccountSetup
		}
		lines = append(lines, treasuryLine{AccountCode: lossAcc, Debit: -result.GainLoss, Memo: "زیان خروج دارایی"})
	}
	return lines, nil
}

// maintenanceLines: a capital repair raises the asset cost, an ordinary one is an expense; the other side is the
// account the money came from (cash, bank, or a person's payable).
func maintenanceLines(isCapital bool, cost float64, assetAcc, expenseAcc, counterAcc, counterExtra uint64) ([]treasuryLine, error) {
	if !validAmount(cost) {
		return nil, ErrInvalidAsset
	}
	target := expenseAcc
	memo := "هزینه‌ی تعمیر و نگهداری دارایی"
	if isCapital {
		target, memo = assetAcc, "تعمیر سرمایه‌ای دارایی"
	}
	if target == 0 || counterAcc == 0 {
		return nil, ErrMissingAccountSetup
	}
	return []treasuryLine{
		{AccountCode: target, Debit: cost, Memo: memo},
		{AccountCode: counterAcc, ExtraAccountCode: counterExtra, Credit: cost, Memo: memo},
	}, nil
}

// PeriodMemo is the text used in depreciation journals.
func PeriodMemo(p Period) string { return fmt.Sprintf("استهلاک دوره %s", p.Key) }
