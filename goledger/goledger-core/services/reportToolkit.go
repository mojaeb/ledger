package services

import (
	"sort"
	"time"

	"github.com/shopspring/decimal"
)

// ---- Jalali calendar -------------------------------------------------------------------------
// Anchor: 1 Farvardin 1405 = 2026-03-21. Leap years follow the 33-year rule, which matches the official
// calendar for the current era (1403 is leap, 1404 and 1405 are not).

var jalaliAnchor = time.Date(2026, 3, 21, 0, 0, 0, 0, time.UTC)

const jalaliAnchorYear = 1405

func jalaliIsLeap(y int) bool {
	switch ((y % 33) + 33) % 33 {
	case 1, 5, 9, 13, 17, 22, 26, 30:
		return true
	}
	return false
}

func jalaliYearLength(y int) int {
	if jalaliIsLeap(y) {
		return 366
	}
	return 365
}

func jalaliMonthLength(y, m int) int {
	switch {
	case m <= 6:
		return 31
	case m <= 11:
		return 30
	case jalaliIsLeap(y):
		return 30
	}
	return 29
}

// GregorianToJalali converts a date (time of day ignored) to a Jalali year, month and day.
func GregorianToJalali(t time.Time) (int, int, int) {
	n := int(dateOnly(t).Sub(jalaliAnchor).Hours() / 24)
	year := jalaliAnchorYear
	for n >= jalaliYearLength(year) {
		n -= jalaliYearLength(year)
		year++
	}
	for n < 0 {
		year--
		n += jalaliYearLength(year)
	}
	month := 1
	for n >= jalaliMonthLength(year, month) {
		n -= jalaliMonthLength(year, month)
		month++
	}
	return year, month, n + 1
}

// JalaliToGregorian converts a Jalali date to a UTC date.
func JalaliToGregorian(y, m, d int) time.Time {
	days := 0
	if y >= jalaliAnchorYear {
		for yy := jalaliAnchorYear; yy < y; yy++ {
			days += jalaliYearLength(yy)
		}
	} else {
		for yy := y; yy < jalaliAnchorYear; yy++ {
			days -= jalaliYearLength(yy)
		}
	}
	for mm := 1; mm < m; mm++ {
		days += jalaliMonthLength(y, mm)
	}
	days += d - 1
	return jalaliAnchor.AddDate(0, 0, days)
}

// JalaliMonthRange returns the first and the last day of the Jalali month that contains `now`
// (the default range of every report).
func JalaliMonthRange(now time.Time) (time.Time, time.Time) {
	y, m, _ := GregorianToJalali(now)
	return JalaliToGregorian(y, m, 1), JalaliToGregorian(y, m, jalaliMonthLength(y, m))
}

// ---- paging ---------------------------------------------------------------------------------

// NormalizePaging keeps page >= 1 and 1 <= perPage <= 500 (default 50) and returns SQL limit/offset.
func NormalizePaging(page, perPage int) (limit, offset, normPage, normPerPage int) {
	if page < 1 {
		page = 1
	}
	if perPage < 1 {
		perPage = 50
	}
	if perPage > 500 {
		perPage = 500
	}
	return perPage, (page - 1) * perPage, page, perPage
}

// pageOf slices an in-memory list the same way the SQL paging does.
func pageOf[T any](items []T, page, perPage int) []T {
	limit, offset, _, _ := NormalizePaging(page, perPage)
	if offset >= len(items) {
		return []T{}
	}
	end := offset + limit
	if end > len(items) {
		end = len(items)
	}
	return items[offset:end]
}

// ---- profit and commission ------------------------------------------------------------------

// KeyedAmount is a grouped amount (sales or cost) of one key (invoice, product, customer, ...).
type KeyedAmount struct {
	Key    uint64  `json:"key"`
	Label  string  `json:"label"`
	Amount float64 `json:"amount"`
}

// ProfitRow is the profit of one key: net sales minus the cost of the goods sold.
type ProfitRow struct {
	Key           uint64  `json:"key"`
	Label         string  `json:"label"`
	Sales         float64 `json:"sales"`
	Cost          float64 `json:"cost"`
	Profit        float64 `json:"profit"`
	MarginPercent float64 `json:"margin_percent"`
}

// MergeProfit combines sales and cost per key. Keys that appear on only one side are kept (a sale
// without cost shows its full amount as profit; a cost without sales shows a loss). Rows are sorted by
// profit (highest first), then by key, so the output is deterministic.
func MergeProfit(sales, costs []KeyedAmount) []ProfitRow {
	rows := map[uint64]*ProfitRow{}
	order := []uint64{}
	touch := func(k KeyedAmount) *ProfitRow {
		r, ok := rows[k.Key]
		if !ok {
			r = &ProfitRow{Key: k.Key}
			rows[k.Key] = r
			order = append(order, k.Key)
		}
		if r.Label == "" {
			r.Label = k.Label
		}
		return r
	}
	for _, s := range sales {
		r := touch(s)
		r.Sales = AddPayed(r.Sales, s.Amount)
	}
	for _, c := range costs {
		r := touch(c)
		r.Cost = AddPayed(r.Cost, c.Amount)
	}
	out := make([]ProfitRow, 0, len(order))
	for _, k := range order {
		r := rows[k]
		profit := decimal.NewFromFloat(r.Sales).Sub(decimal.NewFromFloat(r.Cost))
		r.Profit = profit.InexactFloat64()
		if r.Sales != 0 {
			r.MarginPercent = profit.Div(decimal.NewFromFloat(r.Sales)).Mul(decimal.NewFromInt(100)).Round(2).InexactFloat64()
		}
		out = append(out, *r)
	}
	sort.SliceStable(out, func(a, b int) bool {
		if out[a].Profit != out[b].Profit {
			return out[a].Profit > out[b].Profit
		}
		return out[a].Key < out[b].Key
	})
	return out
}

// CommissionOf is the visitor's commission: net sales * percent / 100, in whole currency units.
func CommissionOf(net, percent float64) float64 {
	if percent <= 0 {
		return 0
	}
	return decimal.NewFromFloat(net).Mul(decimal.NewFromFloat(percent)).Div(decimal.NewFromInt(100)).Round(0).InexactFloat64()
}

// ---- periods --------------------------------------------------------------------------------

// DayAmount is a sales figure of one calendar day.
type DayAmount struct {
	Date     time.Time
	Amount   float64
	Quantity float64
	Count    int
}

// PeriodAmount is a sales figure of one Jalali month ("1405-09").
type PeriodAmount struct {
	Period   string  `json:"period"`
	Amount   float64 `json:"amount"`
	Quantity float64 `json:"quantity"`
	Count    int     `json:"count"`
}

// AggregateByJalaliMonth sums daily figures into Jalali months, ordered by month.
func AggregateByJalaliMonth(days []DayAmount) []PeriodAmount {
	index := map[string]*PeriodAmount{}
	var keys []string
	for _, d := range days {
		y, m, _ := GregorianToJalali(d.Date)
		key := jalaliPeriodKey(y, m)
		p, ok := index[key]
		if !ok {
			p = &PeriodAmount{Period: key}
			index[key] = p
			keys = append(keys, key)
		}
		p.Amount = AddPayed(p.Amount, d.Amount)
		p.Quantity = AddPayed(p.Quantity, d.Quantity)
		p.Count += d.Count
	}
	sort.Strings(keys)
	out := make([]PeriodAmount, 0, len(keys))
	for _, k := range keys {
		out = append(out, *index[k])
	}
	return out
}

func jalaliPeriodKey(y, m int) string {
	month := []byte{byte('0' + m/10), byte('0' + m%10)}
	return itoa4(y) + "-" + string(month)
}

func itoa4(y int) string {
	b := []byte{byte('0' + y/1000%10), byte('0' + y/100%10), byte('0' + y/10%10), byte('0' + y%10)}
	return string(b)
}
