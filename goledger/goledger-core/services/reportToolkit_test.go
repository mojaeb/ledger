package services

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func utc(y int, m time.Month, d int) time.Time { return time.Date(y, m, d, 0, 0, 0, 0, time.UTC) }

func TestGregorianToJalali_KnownDates(t *testing.T) {
	cases := []struct {
		g       time.Time
		y, m, d int
	}{
		{utc(2026, 3, 21), 1405, 1, 1},
		{utc(2026, 3, 20), 1404, 12, 29}, // 1404 is not a leap year
		{utc(2025, 3, 21), 1404, 1, 1},
		{utc(2025, 3, 20), 1403, 12, 30}, // 1403 is a leap year
		{utc(2024, 3, 20), 1403, 1, 1},
		{utc(2026, 11, 22), 1405, 9, 1},
		{utc(2026, 11, 25), 1405, 9, 4},
		{utc(2026, 9, 23), 1405, 7, 1},  // Mehr 1
		{utc(2026, 9, 22), 1405, 6, 31}, // Shahrivar has 31 days
		{utc(2027, 3, 21), 1406, 1, 1},
		{time.Date(2026, 3, 21, 23, 59, 59, 0, time.UTC), 1405, 1, 1}, // time of day is ignored
	}
	for _, c := range cases {
		y, m, d := GregorianToJalali(c.g)
		assert.Equal(t, []int{c.y, c.m, c.d}, []int{y, m, d}, c.g.Format("2006-01-02"))
	}
}

func TestJalaliRoundTrip(t *testing.T) {
	for date := utc(2018, 1, 1); date.Before(utc(2032, 1, 1)); date = date.AddDate(0, 0, 1) {
		y, m, d := GregorianToJalali(date)
		assert.Equal(t, date, JalaliToGregorian(y, m, d), date.Format("2006-01-02"))
		assert.True(t, m >= 1 && m <= 12 && d >= 1 && d <= jalaliMonthLength(y, m), date.Format("2006-01-02"))
	}
}

func TestJalaliLeapYears(t *testing.T) {
	for _, y := range []int{1399, 1403, 1408} {
		assert.True(t, jalaliIsLeap(y), y)
		assert.Equal(t, 366, jalaliYearLength(y))
	}
	for _, y := range []int{1400, 1401, 1402, 1404, 1405, 1406, 1407} {
		assert.False(t, jalaliIsLeap(y), y)
	}
	assert.Equal(t, 30, jalaliMonthLength(1403, 12))
	assert.Equal(t, 29, jalaliMonthLength(1404, 12))
}

func TestJalaliMonthRange(t *testing.T) {
	from, to := JalaliMonthRange(utc(2026, 11, 25))
	assert.Equal(t, utc(2026, 11, 22), from)
	assert.Equal(t, utc(2026, 12, 21), to) // Azar has 30 days
	from, to = JalaliMonthRange(utc(2026, 3, 21))
	assert.Equal(t, utc(2026, 3, 21), from)
	assert.Equal(t, utc(2026, 4, 20), to) // Farvardin has 31 days
	from, to = JalaliMonthRange(utc(2026, 3, 20)) // Esfand 1404 (29 days)
	assert.Equal(t, utc(2026, 2, 20), from)
	assert.Equal(t, utc(2026, 3, 20), to)
}

func TestNormalizePaging(t *testing.T) {
	limit, offset, page, perPage := NormalizePaging(0, 0)
	assert.Equal(t, []int{50, 0, 1, 50}, []int{limit, offset, page, perPage})
	limit, offset, page, perPage = NormalizePaging(3, 20)
	assert.Equal(t, []int{20, 40, 3, 20}, []int{limit, offset, page, perPage})
	limit, _, _, perPage = NormalizePaging(1, 100000)
	assert.Equal(t, 500, limit)
	assert.Equal(t, 500, perPage)
}

func TestPageOf(t *testing.T) {
	items := []int{1, 2, 3, 4, 5}
	assert.Equal(t, []int{1, 2}, pageOf(items, 1, 2))
	assert.Equal(t, []int{5}, pageOf(items, 3, 2))
	assert.Equal(t, []int{}, pageOf(items, 9, 2))
}

func TestMergeProfit(t *testing.T) {
	sales := []KeyedAmount{{1, "الف", 1000}, {2, "ب", 500}, {3, "ج", 200}}
	costs := []KeyedAmount{{1, "", 600}, {2, "", 700}, {4, "د", 50}}
	rows := MergeProfit(sales, costs)
	assert.Len(t, rows, 4)
		byKey := map[uint64]ProfitRow{}
	for _, r := range rows {
		byKey[r.Key] = r
	}
	assert.Equal(t, 400.0, byKey[1].Profit)
	assert.Equal(t, 40.0, byKey[1].MarginPercent)
	assert.Equal(t, -200.0, byKey[2].Profit, "cost above sales is a loss")
	assert.Equal(t, 200.0, byKey[3].Profit, "sale without cost shows full amount")
	assert.Equal(t, -50.0, byKey[4].Profit, "cost without sales")
	assert.Equal(t, 0.0, byKey[4].MarginPercent, "no division by zero")
	assert.Equal(t, "د", byKey[4].Label)
	assert.Equal(t, uint64(1), rows[0].Key, "highest profit first")
	assert.Equal(t, uint64(2), rows[3].Key, "biggest loss last")
}

func TestMergeProfit_TotalsMatch(t *testing.T) {
	sales := []KeyedAmount{{1, "a", 0.1}, {2, "b", 0.2}, {1, "a", 0.3}}
	costs := []KeyedAmount{{2, "b", 0.1}}
	rows := MergeProfit(sales, costs)
	totalProfit := 0.0
	for _, r := range rows {
		totalProfit = AddPayed(totalProfit, r.Profit)
	}
	assert.Equal(t, 0.5, totalProfit, "(0.1+0.2+0.3) - 0.1")
}

func TestCommissionOf(t *testing.T) {
	assert.Equal(t, 50000.0, CommissionOf(1000000, 5))
	assert.Equal(t, 0.0, CommissionOf(1000000, 0))
	assert.Equal(t, 0.0, CommissionOf(1000000, -3))
	assert.Equal(t, 33.0, CommissionOf(1000, 3.3))
}

func TestAggregateByJalaliMonth(t *testing.T) {
	days := []DayAmount{
		{Date: utc(2026, 11, 25), Amount: 100, Quantity: 1, Count: 1}, // Azar
		{Date: utc(2026, 11, 22), Amount: 50, Quantity: 2, Count: 2},  // Azar
		{Date: utc(2026, 11, 21), Amount: 70, Quantity: 3, Count: 1},  // Aban 30
		{Date: utc(2026, 12, 22), Amount: 10, Quantity: 1, Count: 1},  // Dey 1
	}
	got := AggregateByJalaliMonth(days)
	assert.Equal(t, []PeriodAmount{
		{Period: "1405-08", Amount: 70, Quantity: 3, Count: 1},
		{Period: "1405-09", Amount: 150, Quantity: 3, Count: 3},
		{Period: "1405-10", Amount: 10, Quantity: 1, Count: 1},
	}, got)
	assert.Empty(t, AggregateByJalaliMonth(nil))
}
