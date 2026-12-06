package services

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"goledger/goledger-core/models"
)

func firstDue() time.Time { return time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC) }

func sumItems(items []ScheduleItem) (amount, principal, interest float64) {
	for _, it := range items {
		amount = AddPayed(amount, it.Amount)
		principal = AddPayed(principal, it.Principal)
		interest = AddPayed(interest, it.Interest)
	}
	return
}

func TestInstallmentSchedule_SumsAreExactForEveryMethod(t *testing.T) {
	for _, method := range []string{InterestTotal, InterestAnnual, InterestReducing} {
		for _, count := range []int{1, 3, 7, 12, 24, 36} {
			s, err := BuildInstallmentSchedule(ScheduleParams{Total: 100000001, DownPayment: 12345678, Count: count,
				IntervalDays: 30, InterestPercent: 18, Method: method, FirstDue: firstDue()})
			assert.NoError(t, err, "%s/%d", method, count)
			amount, principal, interest := sumItems(s.Items)
			assert.Len(t, s.Items, count)
			assert.Equal(t, s.TotalPayable, amount, "%s/%d items add up to total payable", method, count)
			assert.Equal(t, s.Financed, principal, "%s/%d principal parts add up to financed", method, count)
			assert.Equal(t, s.Interest, interest, "%s/%d", method, count)
			assert.Equal(t, AddPayed(s.Financed, s.Interest), s.TotalPayable, "%s/%d financed + interest", method, count)
			assert.Equal(t, 87654323.0, s.Financed)
		}
	}
}

func TestInstallmentSchedule_NoInterestSplitsEvenlyWithRemainderOnLast(t *testing.T) {
	s, err := BuildInstallmentSchedule(ScheduleParams{Total: 1000, DownPayment: 0, Count: 3, IntervalDays: 30, FirstDue: firstDue()})
	assert.NoError(t, err)
	assert.Equal(t, 0.0, s.Interest)
	assert.Equal(t, []float64{333, 333, 334}, []float64{s.Items[0].Amount, s.Items[1].Amount, s.Items[2].Amount})
}

func TestInstallmentSchedule_TotalAndAnnualInterest(t *testing.T) {
	total, err := BuildInstallmentSchedule(ScheduleParams{Total: 1200, DownPayment: 200, Count: 4, IntervalDays: 30, InterestPercent: 10, Method: InterestTotal, FirstDue: firstDue()})
	assert.NoError(t, err)
	assert.Equal(t, 100.0, total.Interest) // 10% of 1000
	assert.Equal(t, 1100.0, total.TotalPayable)

	annual, err := BuildInstallmentSchedule(ScheduleParams{Total: 1200, DownPayment: 200, Count: 12, IntervalDays: 30, InterestPercent: 18, Method: InterestAnnual, FirstDue: firstDue()})
	assert.NoError(t, err)
	// 1000 * 18% * 360/365 = 177.53 -> 178
	assert.Equal(t, 178.0, annual.Interest)
}

func TestInstallmentSchedule_ReducingIsFrontLoadedWithInterest(t *testing.T) {
	s, err := BuildInstallmentSchedule(ScheduleParams{Total: 12000000, Count: 12, IntervalDays: 30, InterestPercent: 24, Method: InterestReducing, FirstDue: firstDue()})
	assert.NoError(t, err)
	assert.Greater(t, s.Interest, 0.0)
	assert.Greater(t, s.Items[0].Interest, s.Items[11].Interest, "interest part shrinks as the balance declines")
	assert.Less(t, s.Items[0].Principal, s.Items[11].Principal)
	// reducing balance costs less than the same rate applied flat on the whole principal
	annual, _ := BuildInstallmentSchedule(ScheduleParams{Total: 12000000, Count: 12, IntervalDays: 30, InterestPercent: 24, Method: InterestAnnual, FirstDue: firstDue()})
	assert.Less(t, s.Interest, annual.Interest)
}

func TestInstallmentSchedule_DueDates(t *testing.T) {
	s, _ := BuildInstallmentSchedule(ScheduleParams{Total: 900, Count: 3, IntervalDays: 15, FirstDue: firstDue()})
	assert.Equal(t, firstDue(), s.Items[0].DueDate)
	assert.Equal(t, firstDue().AddDate(0, 0, 15), s.Items[1].DueDate)
	assert.Equal(t, firstDue().AddDate(0, 0, 30), s.Items[2].DueDate)
	assert.Equal(t, 1, s.Items[0].Seq)
}

func TestInstallmentSchedule_Invalid(t *testing.T) {
	ok := ScheduleParams{Total: 1000, DownPayment: 100, Count: 3, IntervalDays: 30, InterestPercent: 5, FirstDue: firstDue()}
	mutate := map[string]func(p *ScheduleParams){
		"zero total":        func(p *ScheduleParams) { p.Total = 0 },
		"down >= total":     func(p *ScheduleParams) { p.DownPayment = 1000 },
		"negative down":     func(p *ScheduleParams) { p.DownPayment = -1 },
		"zero count":        func(p *ScheduleParams) { p.Count = 0 },
		"too many":          func(p *ScheduleParams) { p.Count = 361 },
		"zero interval":     func(p *ScheduleParams) { p.IntervalDays = 0 },
		"negative interest": func(p *ScheduleParams) { p.InterestPercent = -1 },
		"no first due":      func(p *ScheduleParams) { p.FirstDue = time.Time{} },
		"unknown method":    func(p *ScheduleParams) { p.Method = "magic" },
	}
	for name, f := range mutate {
		p := ok
		f(&p)
		_, err := BuildInstallmentSchedule(p)
		assert.ErrorIs(t, err, ErrInvalidInstallmentPlan, name)
	}
	_, err := BuildInstallmentSchedule(ok)
	assert.NoError(t, err)
}

func TestDaysLateAndPenalty(t *testing.T) {
	due := time.Date(2026, 3, 1, 10, 30, 0, 0, time.UTC)
	assert.Equal(t, 0, DaysLate(due, time.Date(2026, 3, 1, 23, 59, 0, 0, time.UTC)), "same day is not late")
	assert.Equal(t, 0, DaysLate(due, time.Date(2026, 2, 20, 0, 0, 0, 0, time.UTC)))
	assert.Equal(t, 10, DaysLate(due, time.Date(2026, 3, 11, 0, 0, 0, 0, time.UTC)))
	// 1,000,000 * 0.1% * 10 days
	assert.Equal(t, 10000.0, LatePenalty(1000000, 0.1, due, time.Date(2026, 3, 11, 0, 0, 0, 0, time.UTC)))
	assert.Equal(t, 0.0, LatePenalty(1000000, 0, due, time.Date(2026, 3, 11, 0, 0, 0, 0, time.UTC)))
	assert.Equal(t, 0.0, LatePenalty(0, 0.1, due, time.Date(2026, 3, 11, 0, 0, 0, 0, time.UTC)))
	assert.Equal(t, 0.0, LatePenalty(1000, 0.1, due, due))
}

func TestInstallmentItemStatus(t *testing.T) {
	due := time.Date(2026, 3, 10, 0, 0, 0, 0, time.UTC)
	before, same, after := due.AddDate(0, 0, -5), due, due.AddDate(0, 0, 5)
	assert.Equal(t, models.InstallmentItemNotDue, InstallmentItemStatus(100, 0, 0, due, before))
	assert.Equal(t, models.InstallmentItemPartiallyPaid, InstallmentItemStatus(100, 0, 40, due, before))
	assert.Equal(t, models.InstallmentItemDueNow, InstallmentItemStatus(100, 0, 0, due, same))
	assert.Equal(t, models.InstallmentItemOverdue, InstallmentItemStatus(100, 0, 40, due, after))
	assert.Equal(t, models.InstallmentItemPaid, InstallmentItemStatus(100, 0, 100, due, after))
	assert.Equal(t, models.InstallmentItemOverdue, InstallmentItemStatus(100, 5, 100, due, after), "unpaid penalty keeps it open")
	assert.Equal(t, models.InstallmentItemPaid, InstallmentItemStatus(100, 5, 105, due, after))
}

func TestPlanInstallmentPayment_WithCarryOver(t *testing.T) {
	items := []ItemDue{{Due: 100, Paid: 100}, {Due: 100, Paid: 30}, {Due: 100}, {Due: 100}}
	applied, err := PlanInstallmentPayment(items, 1, 200, true)
	assert.NoError(t, err)
	assert.Equal(t, []float64{0, 70, 100, 30}, applied)
}

func TestPlanInstallmentPayment_ExactAndPartial(t *testing.T) {
	items := []ItemDue{{Due: 100}, {Due: 100}}
	applied, err := PlanInstallmentPayment(items, 0, 40, false)
	assert.NoError(t, err)
	assert.Equal(t, []float64{40, 0}, applied)
	applied, err = PlanInstallmentPayment(items, 0, 100, false)
	assert.NoError(t, err)
	assert.Equal(t, []float64{100, 0}, applied)
}

func TestPlanInstallmentPayment_Rejections(t *testing.T) {
	items := []ItemDue{{Due: 100}, {Due: 100}}
	_, err := PlanInstallmentPayment(items, 0, 150, false)
	assert.ErrorIs(t, err, ErrInstallmentExceedsItem, "no carry-over: must fit the installment")
	_, err = PlanInstallmentPayment(items, 0, 250, true)
	assert.ErrorIs(t, err, ErrInstallmentExceedsAll)
	_, err = PlanInstallmentPayment(items, 0, 0, true)
	assert.ErrorIs(t, err, ErrInstallmentInvalidAmount)
	_, err = PlanInstallmentPayment(items, 5, 10, true)
	assert.ErrorIs(t, err, ErrInvalidInstallmentPlan)
	_, err = PlanInstallmentPayment([]ItemDue{{Due: 100, Paid: 100}}, 0, 10, false)
	assert.ErrorIs(t, err, ErrInstallmentExceedsItem, "paying an already settled installment")
}

func TestPlanInstallmentPayment_FullSettlementIsExact(t *testing.T) {
	s, _ := BuildInstallmentSchedule(ScheduleParams{Total: 100000001, DownPayment: 1, Count: 7, IntervalDays: 30, InterestPercent: 20, FirstDue: firstDue()})
	items := make([]ItemDue, len(s.Items))
	for i, it := range s.Items {
		items[i] = ItemDue{Due: it.Amount}
	}
	applied, err := PlanInstallmentPayment(items, 0, s.TotalPayable, true)
	assert.NoError(t, err)
	for i, a := range applied {
		assert.Equal(t, s.Items[i].Amount, a)
	}
}

func TestInstallmentInterestLines(t *testing.T) {
	// receivable: debit the person, credit interest income
	lines, err := installmentInterestLines(models.InstallmentReceivable, 5000, 1201, 3101, 7101, 6101, 55)
	assert.NoError(t, err)
	assert.True(t, treasuryLinesBalanced(lines))
	assert.Equal(t, uint64(1201), lines[0].AccountCode)
	assert.Equal(t, uint64(55), lines[0].ExtraAccountCode)
	assert.Equal(t, 5000.0, lines[0].Debit)
	assert.Equal(t, uint64(7101), lines[1].AccountCode)

	// payable: debit interest expense, credit the person
	lines, err = installmentInterestLines(models.InstallmentPayable, 5000, 1201, 3101, 7101, 6101, 55)
	assert.NoError(t, err)
	assert.True(t, treasuryLinesBalanced(lines))
	assert.Equal(t, uint64(6101), lines[0].AccountCode)
	assert.Equal(t, uint64(3101), lines[1].AccountCode)
	assert.Equal(t, uint64(55), lines[1].ExtraAccountCode)

	_, err = installmentInterestLines(models.InstallmentReceivable, 5000, 1201, 3101, 0, 6101, 55)
	assert.ErrorIs(t, err, ErrMissingAccountSetup)
	_, err = installmentInterestLines(models.InstallmentPayable, 5000, 1201, 3101, 7101, 0, 55)
	assert.ErrorIs(t, err, ErrMissingAccountSetup)
	_, err = installmentInterestLines(models.InstallmentPayable, 0, 1201, 3101, 7101, 6101, 55)
	assert.ErrorIs(t, err, ErrInvalidInstallmentPlan)
}

func TestInstallmentItemFullyPaid(t *testing.T) {
	assert.True(t, InstallmentItemFullyPaid(100, 0, 100))
	assert.False(t, InstallmentItemFullyPaid(100, 5, 100), "penalty must be paid too")
	assert.True(t, InstallmentItemFullyPaid(100, 5, 105))
	assert.False(t, InstallmentItemFullyPaid(0.3, 0, 0.1+0.2-0.0000001))
}
