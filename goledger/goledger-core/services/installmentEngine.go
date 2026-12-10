package services

import (
	"errors"
	"math"
	"time"

	"github.com/shopspring/decimal"
	"goledger/goledger-core/models"
)

var (
	ErrInvalidInstallmentPlan   = errors.New("invalid installment plan: total, down payment, count, interval, interest and first due date must be valid")
	ErrInstallmentExceedsItem   = errors.New("payment exceeds the amount due of this installment")
	ErrInstallmentExceedsAll    = errors.New("payment exceeds everything still due on the contract")
	ErrInstallmentInvalidAmount = errors.New("payment amount must be positive")
)

// Interest methods
const (
	InterestTotal    = "total"    // interest_percent is applied once on the financed amount
	InterestAnnual   = "annual"   // interest_percent is a yearly simple rate for the whole term
	InterestReducing = "reducing" // interest_percent is a yearly rate on the declining balance (equal payments)
)

// ScheduleParams are the inputs of the installment calculation.
type ScheduleParams struct {
	Total           float64
	DownPayment     float64
	Count           int
	IntervalDays    int
	InterestPercent float64
	Method          string
	FirstDue        time.Time
}

// ScheduleItem is one planned installment.
type ScheduleItem struct {
	Seq       int       `json:"seq"`
	DueDate   time.Time `json:"due_date"`
	Amount    float64   `json:"amount"`
	Principal float64   `json:"principal"`
	Interest  float64   `json:"interest"`
}

// Schedule is the result: Financed + Interest = TotalPayable = sum of item amounts, exactly.
type Schedule struct {
	Financed     float64        `json:"financed"`
	Interest     float64        `json:"interest"`
	TotalPayable float64        `json:"total_payable"`
	Items        []ScheduleItem `json:"items"`
}

func round0(d decimal.Decimal) decimal.Decimal { return d.Round(0) }

// BuildInstallmentSchedule computes the installment table. All amounts are whole currency units and the
// last installment absorbs the rounding difference, so the items always add up to financed + interest.
func BuildInstallmentSchedule(p ScheduleParams) (*Schedule, error) {
	if p.Method == "" {
		p.Method = InterestTotal
	}
	if !validAmount(p.Total) || p.DownPayment < 0 || p.DownPayment >= p.Total || p.Count < 1 || p.Count > 360 ||
		p.IntervalDays < 1 || p.IntervalDays > 366 || p.InterestPercent < 0 || p.InterestPercent > 1000 ||
		math.IsNaN(p.InterestPercent) || p.FirstDue.IsZero() ||
		(p.Method != InterestTotal && p.Method != InterestAnnual && p.Method != InterestReducing) {
		return nil, ErrInvalidInstallmentPlan
	}
	financed := round0(decimal.NewFromFloat(p.Total).Sub(decimal.NewFromFloat(p.DownPayment)))
	if !financed.IsPositive() {
		return nil, ErrInvalidInstallmentPlan
	}
	pct := decimal.NewFromFloat(p.InterestPercent)
	n := int64(p.Count)

	type part struct{ amount, principal, interest decimal.Decimal }
	parts := make([]part, 0, p.Count)

	if p.Method == InterestReducing && pct.IsPositive() {
		// equal payments on a declining balance; the last payment clears the remaining balance
		r := p.InterestPercent / 100 * float64(p.IntervalDays) / 365
		fin, _ := financed.Float64()
		pmt := fin * r / (1 - math.Pow(1+r, -float64(p.Count)))
		payment := round0(decimal.NewFromFloat(pmt))
		balance := financed
		for i := 1; i <= p.Count; i++ {
			interest := round0(balance.Mul(decimal.NewFromFloat(r)))
			var principal decimal.Decimal
			if i == p.Count {
				principal = balance
			} else {
				principal = payment.Sub(interest)
				if principal.IsNegative() {
					principal = decimal.Zero
				}
				if principal.GreaterThan(balance) {
					principal = balance
				}
			}
			parts = append(parts, part{amount: principal.Add(interest), principal: principal, interest: interest})
			balance = balance.Sub(principal)
		}
	} else {
		var interest decimal.Decimal
		switch p.Method {
		case InterestAnnual:
			days := decimal.NewFromInt(int64(p.Count) * int64(p.IntervalDays))
			interest = round0(financed.Mul(pct).Div(decimal.NewFromInt(100)).Mul(days).Div(decimal.NewFromInt(365)))
		default: // total (also reducing with a zero rate)
			interest = round0(financed.Mul(pct).Div(decimal.NewFromInt(100)))
		}
		payable := financed.Add(interest)
		base := payable.Div(decimal.NewFromInt(n)).Floor()
		paidAmount, paidPrincipal := decimal.Zero, decimal.Zero
		for i := int64(1); i <= n; i++ {
			amount, principal := base, round0(financed.Mul(base).Div(payable))
			if i == n {
				amount = payable.Sub(paidAmount)
				principal = financed.Sub(paidPrincipal)
			}
			paidAmount, paidPrincipal = paidAmount.Add(amount), paidPrincipal.Add(principal)
			parts = append(parts, part{amount: amount, principal: principal, interest: amount.Sub(principal)})
		}
	}

	schedule := &Schedule{Financed: financed.InexactFloat64()}
	totalPayable, totalInterest := decimal.Zero, decimal.Zero
	for i, pt := range parts {
		totalPayable, totalInterest = totalPayable.Add(pt.amount), totalInterest.Add(pt.interest)
		schedule.Items = append(schedule.Items, ScheduleItem{
			Seq:       i + 1,
			DueDate:   p.FirstDue.AddDate(0, 0, i*p.IntervalDays),
			Amount:    pt.amount.InexactFloat64(),
			Principal: pt.principal.InexactFloat64(),
			Interest:  pt.interest.InexactFloat64(),
		})
	}
	schedule.TotalPayable, schedule.Interest = totalPayable.InexactFloat64(), totalInterest.InexactFloat64()
	return schedule, nil
}

// dateOnly drops the time of day so due dates compare by calendar day.
func dateOnly(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}

// DaysLate is how many full days the date asOf is after the due date (0 when not late).
func DaysLate(due, asOf time.Time) int {
	days := int(dateOnly(asOf).Sub(dateOnly(due)).Hours() / 24)
	if days < 0 {
		return 0
	}
	return days
}

// LatePenalty is the simple daily penalty on the unpaid amount: remaining * dailyPercent% * daysLate.
func LatePenalty(remaining, dailyPercent float64, due, asOf time.Time) float64 {
	days := DaysLate(due, asOf)
	if remaining <= 0 || dailyPercent <= 0 || days == 0 {
		return 0
	}
	return round0(decimal.NewFromFloat(remaining).Mul(decimal.NewFromFloat(dailyPercent)).
		Div(decimal.NewFromInt(100)).Mul(decimal.NewFromInt(int64(days)))).InexactFloat64()
}

// InstallmentItemStatus derives the display status of an installment.
func InstallmentItemStatus(amount, penalty, paid float64, due, today time.Time) string {
	total := decimal.NewFromFloat(amount).Add(decimal.NewFromFloat(penalty))
	if !decimal.NewFromFloat(paid).LessThan(total) {
		return models.InstallmentItemPaid
	}
	switch {
	case dateOnly(today).After(dateOnly(due)):
		return models.InstallmentItemOverdue
	case dateOnly(today).Equal(dateOnly(due)):
		return models.InstallmentItemDueNow
	case paid > 0:
		return models.InstallmentItemPartiallyPaid
	}
	return models.InstallmentItemNotDue
}

// ItemDue is the amount due and already paid of one installment, in installment order.
type ItemDue struct {
	Due  float64
	Paid float64
}

func (i ItemDue) remaining() decimal.Decimal {
	r := decimal.NewFromFloat(i.Due).Sub(decimal.NewFromFloat(i.Paid))
	if r.IsNegative() {
		return decimal.Zero
	}
	return r
}

// PlanInstallmentPayment spreads a payment over the installments, starting with items[start]. Without
// carry-over the payment must fit into that single installment; with carry-over the rest flows to the
// following installments. It returns the amount applied to each item.
func PlanInstallmentPayment(items []ItemDue, start int, amount float64, carryOver bool) ([]float64, error) {
	if !validAmount(amount) {
		return nil, ErrInstallmentInvalidAmount
	}
	if start < 0 || start >= len(items) {
		return nil, ErrInvalidInstallmentPlan
	}
	left := decimal.NewFromFloat(amount)
	applied := make([]float64, len(items))
	for i := start; i < len(items) && left.IsPositive(); i++ {
		rem := items[i].remaining()
		if !rem.IsPositive() {
			if !carryOver && i == start {
				return nil, ErrInstallmentExceedsItem
			}
			continue
		}
		take := decimal.Min(rem, left)
		applied[i] = take.InexactFloat64()
		left = left.Sub(take)
		if !carryOver {
			break
		}
	}
	if left.IsPositive() {
		if !carryOver {
			return nil, ErrInstallmentExceedsItem
		}
		return nil, ErrInstallmentExceedsAll
	}
	return applied, nil
}

func decimalOf(v float64) decimal.Decimal { return decimal.NewFromFloat(v) }
