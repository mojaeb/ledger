package services

import (
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/shopspring/decimal"
	"goledger/goledger-core/models"
)

// Pure payroll rules. NO legal value (rate, ceiling, exemption, bracket) is hard-coded: everything comes from
// the editable yearly parameters and tax brackets, because labour, insurance and tax rules change every year and
// must be confirmed by an HR/tax expert.

var (
	ErrPayrollParamMissing = errors.New("a required payroll parameter is missing for this year")
	ErrInvalidBrackets     = errors.New("invalid tax brackets: they must be ordered, not overlap, and only the last one may be open-ended")
	ErrNegativeNet         = errors.New("the deductions are larger than the earnings: the net pay would be negative")
	ErrNegativeAmount      = errors.New("a pay item produced a negative amount")
	ErrAttendanceInvalid   = errors.New("invalid attendance: unknown status, a date outside the month or a date recorded twice")
	ErrAttendanceIncomplete = errors.New("the attendance of some days of the month is not recorded")
	ErrInvalidPayslipInput = errors.New("invalid payslip input")
)

// Parameter keys (per year).
const (
	ParamWageDivisor          = "wage_divisor"            // days used for the daily wage; absent = days of the month
	ParamDailyHours           = "daily_hours"             // working hours per day (hourly wage = daily wage / this)
	ParamOvertimeRate         = "overtime_rate"           // multiplier of the hourly wage for overtime
	ParamInsuranceCeiling     = "insurance_ceiling"       // monthly insurable income ceiling (0 = none)
	ParamEmployeeInsuranceRate = "employee_insurance_rate" // percent
	ParamEmployerInsuranceRate = "employer_insurance_rate" // percent
	ParamTaxMonthlyExemption  = "tax_monthly_exemption"   // monthly tax-exempt amount (default 0)
)

// RequireParams returns ErrPayrollParamMissing naming the keys that are absent.
func RequireParams(params map[string]decimal.Decimal, keys ...string) error {
	var missing []string
	for _, k := range keys {
		if _, ok := params[k]; !ok {
			missing = append(missing, k)
		}
	}
	if len(missing) > 0 {
		return fmt.Errorf("%w: %s", ErrPayrollParamMissing, strings.Join(missing, ", "))
	}
	return nil
}

// ---- progressive tax ------------------------------------------------------------------------

// TaxBracket is one step of the progressive tax table (amounts of the same period as the income).
type TaxBracket struct {
	From        decimal.Decimal
	To          decimal.Decimal // zero = no upper limit (last bracket only)
	RatePercent decimal.Decimal
}

func validateBrackets(brackets []TaxBracket) error {
	for i, b := range brackets {
		if b.From.IsNegative() || b.RatePercent.IsNegative() || b.RatePercent.GreaterThan(decimal.NewFromInt(100)) {
			return ErrInvalidBrackets
		}
		last := i == len(brackets)-1
		if b.To.IsZero() && !last {
			return ErrInvalidBrackets
		}
		if !b.To.IsZero() && !b.To.GreaterThan(b.From) {
			return ErrInvalidBrackets
		}
		if i > 0 {
			prev := brackets[i-1]
			if b.From.LessThan(prev.To) || prev.To.IsZero() {
				return ErrInvalidBrackets
			}
		}
	}
	return nil
}

// ProgressiveTax computes the tax of an income: each bracket taxes only the part of the income inside it.
// The result is rounded to whole currency units.
func ProgressiveTax(income decimal.Decimal, brackets []TaxBracket) (decimal.Decimal, error) {
	sorted := append([]TaxBracket(nil), brackets...)
	sort.SliceStable(sorted, func(i, j int) bool { return sorted[i].From.LessThan(sorted[j].From) })
	if err := validateBrackets(sorted); err != nil {
		return decimal.Zero, err
	}
	if !income.IsPositive() {
		return decimal.Zero, nil
	}
	tax := decimal.Zero
	for _, b := range sorted {
		if !income.GreaterThan(b.From) {
			break
		}
		top := income
		if !b.To.IsZero() && b.To.LessThan(top) {
			top = b.To
		}
		tax = tax.Add(top.Sub(b.From).Mul(b.RatePercent).Div(decimal.NewFromInt(100)))
	}
	return tax.Round(0), nil
}

// ---- attendance -----------------------------------------------------------------------------

// Attendance statuses of one day.
const (
	DayPresent     = "present"
	DayAbsent      = "absent"
	DayLeavePaid   = "leave_paid"
	DayLeaveUnpaid = "leave_unpaid"
	DayMission     = "mission"
	DayHoliday     = "holiday"
)

// AttendanceDay is the record of one day of an employee.
type AttendanceDay struct {
	Date          time.Time
	Status        string
	OvertimeHours float64
}

// AttendanceSummary is the month of an employee in numbers.
type AttendanceSummary struct {
	WorkedDays      decimal.Decimal // paid days
	AbsentDays      decimal.Decimal
	UnpaidLeaveDays decimal.Decimal
	PaidLeaveDays   decimal.Decimal
	MissionDays     decimal.Decimal
	HolidayDays     decimal.Decimal
	OvertimeHours   decimal.Decimal
}

// SummarizeAttendance counts the days of one Jalali month. Present days, paid leave and missions are paid;
// holidays are paid when holidaysPaid is true; absence and unpaid leave are not. A day without a record is
// an error (ErrAttendanceIncomplete) unless unrecordedAsPresent is true, so a forgotten record can never silently
// cut or inflate a salary.
func SummarizeAttendance(days []AttendanceDay, month Period, holidaysPaid, unrecordedAsPresent bool) (*AttendanceSummary, error) {
	return SummarizeAttendanceBetween(days, month, month.Start, month.End, holidaysPaid, unrecordedAsPresent)
}

// SummarizeAttendanceBetween is SummarizeAttendance for an employee who joined or left during the month: only the
// days between employedFrom and employedTo (inclusive, clipped to the month) are counted and required; records of
// other days of the month are ignored.
func SummarizeAttendanceBetween(days []AttendanceDay, month Period, employedFrom, employedTo time.Time, holidaysPaid, unrecordedAsPresent bool) (*AttendanceSummary, error) {
	from, to := dateOnly(employedFrom), dateOnly(employedTo)
	if from.Before(month.Start) {
		from = month.Start
	}
	if to.After(month.End) {
		to = month.End
	}
	employedDays := 0
	if !to.Before(from) {
		employedDays = int(to.Sub(from).Hours()/24) + 1
	}
	seen := map[string]bool{}
	counted := 0
	s := &AttendanceSummary{}
	one := decimal.NewFromInt(1)
	for _, d := range days {
		date := dateOnly(d.Date)
		if date.Before(month.Start) || date.After(month.End) || seen[date.Format("2006-01-02")] || d.OvertimeHours < 0 {
			return nil, ErrAttendanceInvalid
		}
		seen[date.Format("2006-01-02")] = true
		if date.Before(from) || date.After(to) {
			continue // not employed on that day
		}
		counted++
		switch d.Status {
		case DayPresent:
			s.WorkedDays = s.WorkedDays.Add(one)
		case DayLeavePaid:
			s.PaidLeaveDays, s.WorkedDays = s.PaidLeaveDays.Add(one), s.WorkedDays.Add(one)
		case DayMission:
			s.MissionDays, s.WorkedDays = s.MissionDays.Add(one), s.WorkedDays.Add(one)
		case DayHoliday:
			s.HolidayDays = s.HolidayDays.Add(one)
			if holidaysPaid {
				s.WorkedDays = s.WorkedDays.Add(one)
			}
		case DayAbsent:
			s.AbsentDays = s.AbsentDays.Add(one)
		case DayLeaveUnpaid:
			s.UnpaidLeaveDays = s.UnpaidLeaveDays.Add(one)
		default:
			return nil, ErrAttendanceInvalid
		}
		s.OvertimeHours = s.OvertimeHours.Add(decimal.NewFromFloat(d.OvertimeHours))
	}
	if missing := employedDays - counted; missing > 0 {
		if !unrecordedAsPresent {
			return nil, fmt.Errorf("%w: %d day(s)", ErrAttendanceIncomplete, missing)
		}
		s.WorkedDays = s.WorkedDays.Add(decimal.NewFromInt(int64(missing)))
	}
	return s, nil
}

// ---- payslip --------------------------------------------------------------------------------

// Pay item kinds and payslip line kinds.
const (
	PayBenefit   = "benefit"
	PayDeduction = "deduction"

	LineEarnedBase = "earned_base"
	LineOvertime   = "overtime"
	LineBenefit    = "benefit"
	LineBonus      = "bonus"
	LinePenalty    = "penalty"
	LineDeduction  = "deduction"
	LineInsurance  = "insurance"
	LineTax        = "tax"
)

// PayItemDef is a configurable benefit or deduction. Formula is evaluated with the variables of the payslip
// (base, earned_base, daily, hourly, worked_days, month_days, overtime, extra variables and the codes of the
// items before it). Taxable/Insurable say whether a benefit enters the tax and insurance bases.
type PayItemDef struct {
	Code      string
	Title     string
	Kind      string
	Formula   string
	Taxable   bool
	Insurable bool
}

// ExtraLine is a bonus or a penalty of the month.
type ExtraLine struct {
	Title     string
	Kind      string // LineBonus | LinePenalty
	Amount    decimal.Decimal
	Taxable   bool
	Insurable bool
}

// PayslipInput is everything needed to compute one payslip.
type PayslipInput struct {
	BaseSalary    decimal.Decimal // monthly base salary of the contract
	MonthDays     int
	WorkedDays    decimal.Decimal
	OvertimeHours decimal.Decimal
	Items         []PayItemDef
	Extras        []ExtraLine
	Params        map[string]decimal.Decimal
	Brackets      []TaxBracket
	Variables     map[string]decimal.Decimal // extra variables for formulas (years_of_service, children, ...)
}

// PayslipLineOut is one line of the computed payslip.
type PayslipLineOut struct {
	Code   string  `json:"code"`
	Title  string  `json:"title"`
	Kind   string  `json:"kind"`
	Amount float64 `json:"amount"`
}

// PayslipResult is the computed payslip. Gross - EmployeeInsurance - Tax - OtherDeductions = Net, exactly.
type PayslipResult struct {
	Lines             []PayslipLineOut `json:"lines"`
	EarnedBase        float64          `json:"earned_base"`
	Overtime          float64          `json:"overtime"`
	Gross             float64          `json:"gross"`
	InsuranceBase     float64          `json:"insurance_base"`
	EmployeeInsurance float64          `json:"employee_insurance"`
	EmployerInsurance float64          `json:"employer_insurance"`
	TaxableIncome     float64          `json:"taxable_income"`
	Tax               float64          `json:"tax"`
	OtherDeductions   float64          `json:"other_deductions"`
	Net               float64          `json:"net"`
}

func f64(d decimal.Decimal) float64 { return d.InexactFloat64() }

// CalculatePayslip computes one payslip. Every amount is rounded to whole currency units when it is produced,
// and the totals are sums of the rounded lines, so the payslip always adds up.
func CalculatePayslip(in PayslipInput) (*PayslipResult, error) {
	if !in.BaseSalary.IsPositive() || in.MonthDays < 28 || in.MonthDays > 31 || in.WorkedDays.IsNegative() ||
		in.WorkedDays.GreaterThan(decimal.NewFromInt(int64(in.MonthDays))) || in.OvertimeHours.IsNegative() {
		return nil, ErrInvalidPayslipInput
	}
	if err := RequireParams(in.Params, ParamEmployeeInsuranceRate, ParamEmployerInsuranceRate); err != nil {
		return nil, err
	}
	monthDays := decimal.NewFromInt(int64(in.MonthDays))
	divisor := monthDays
	if v, ok := in.Params[ParamWageDivisor]; ok && v.IsPositive() {
		divisor = v
	}
	daily := in.BaseSalary.Div(divisor)
	earnedBase := in.BaseSalary.Mul(in.WorkedDays).Div(monthDays).Round(0)

	overtime := decimal.Zero
	hourly := decimal.Zero
	if in.OvertimeHours.IsPositive() {
		if err := RequireParams(in.Params, ParamDailyHours, ParamOvertimeRate); err != nil {
			return nil, err
		}
		if !in.Params[ParamDailyHours].IsPositive() {
			return nil, ErrPayrollParamMissing
		}
		hourly = daily.Div(in.Params[ParamDailyHours])
		overtime = hourly.Mul(in.Params[ParamOvertimeRate]).Mul(in.OvertimeHours).Round(0)
	}

	vars := map[string]decimal.Decimal{}
	for k, v := range in.Variables {
		vars[strings.ToLower(k)] = v
	}
	vars["base"], vars["earned_base"], vars["daily"], vars["hourly"] = in.BaseSalary, earnedBase, daily, hourly
	vars["worked_days"], vars["month_days"], vars["overtime"] = in.WorkedDays, monthDays, overtime

	res := &PayslipResult{}
	res.Lines = append(res.Lines, PayslipLineOut{Code: LineEarnedBase, Title: "حقوق مبنا", Kind: LineEarnedBase, Amount: f64(earnedBase)})
	if overtime.IsPositive() {
		res.Lines = append(res.Lines, PayslipLineOut{Code: LineOvertime, Title: "اضافه‌کار", Kind: LineOvertime, Amount: f64(overtime)})
	}
	gross, insurable, taxable := earnedBase.Add(overtime), earnedBase.Add(overtime), earnedBase.Add(overtime)
	otherDeductions := decimal.Zero

	for _, item := range in.Items {
		if item.Kind != PayBenefit && item.Kind != PayDeduction {
			return nil, ErrInvalidPayslipInput
		}
		value, err := EvalFormula(item.Formula, vars)
		if err != nil {
			return nil, fmt.Errorf("pay item %s: %w", item.Code, err)
		}
		value = value.Round(0)
		if value.IsNegative() {
			return nil, fmt.Errorf("pay item %s: %w", item.Code, ErrNegativeAmount)
		}
		if item.Code != "" {
			vars[strings.ToLower(item.Code)] = value
		}
		kind := LineBenefit
		if item.Kind == PayDeduction {
			kind = LineDeduction
			otherDeductions = otherDeductions.Add(value)
		} else {
			gross = gross.Add(value)
			if item.Insurable {
				insurable = insurable.Add(value)
			}
			if item.Taxable {
				taxable = taxable.Add(value)
			}
		}
		res.Lines = append(res.Lines, PayslipLineOut{Code: item.Code, Title: item.Title, Kind: kind, Amount: f64(value)})
	}
	for _, e := range in.Extras {
		amount := e.Amount.Round(0)
		if amount.IsNegative() || (e.Kind != LineBonus && e.Kind != LinePenalty) {
			return nil, ErrInvalidPayslipInput
		}
		if e.Kind == LinePenalty {
			otherDeductions = otherDeductions.Add(amount)
		} else {
			gross = gross.Add(amount)
			if e.Insurable {
				insurable = insurable.Add(amount)
			}
			if e.Taxable {
				taxable = taxable.Add(amount)
			}
		}
		res.Lines = append(res.Lines, PayslipLineOut{Title: e.Title, Kind: e.Kind, Amount: f64(amount)})
	}

	insuranceBase := insurable
	if ceiling, ok := in.Params[ParamInsuranceCeiling]; ok && ceiling.IsPositive() && ceiling.LessThan(insuranceBase) {
		insuranceBase = ceiling
	}
	hundred := decimal.NewFromInt(100)
	employeeInsurance := insuranceBase.Mul(in.Params[ParamEmployeeInsuranceRate]).Div(hundred).Round(0)
	employerInsurance := insuranceBase.Mul(in.Params[ParamEmployerInsuranceRate]).Div(hundred).Round(0)

	// the employee's insurance share and the exemption come off the taxable income before the brackets apply
	taxableIncome := taxable.Sub(employeeInsurance).Sub(in.Params[ParamTaxMonthlyExemption])
	if taxableIncome.IsNegative() {
		taxableIncome = decimal.Zero
	}
	tax, err := ProgressiveTax(taxableIncome, in.Brackets)
	if err != nil {
		return nil, err
	}
	net := gross.Sub(employeeInsurance).Sub(tax).Sub(otherDeductions)
	if net.IsNegative() {
		return nil, ErrNegativeNet
	}
	if employeeInsurance.IsPositive() {
		res.Lines = append(res.Lines, PayslipLineOut{Code: LineInsurance, Title: "بیمه‌ی سهم کارمند", Kind: LineInsurance, Amount: f64(employeeInsurance)})
	}
	if tax.IsPositive() {
		res.Lines = append(res.Lines, PayslipLineOut{Code: LineTax, Title: "مالیات حقوق", Kind: LineTax, Amount: f64(tax)})
	}
	res.EarnedBase, res.Overtime, res.Gross = f64(earnedBase), f64(overtime), f64(gross)
	res.InsuranceBase, res.EmployeeInsurance, res.EmployerInsurance = f64(insuranceBase), f64(employeeInsurance), f64(employerInsurance)
	res.TaxableIncome, res.Tax, res.OtherDeductions, res.Net = f64(taxableIncome), f64(tax), f64(otherDeductions), f64(net)
	return res, nil
}

// ---- journals -------------------------------------------------------------------------------

// PayrollJournalEmployee is the part of one payslip that reaches the books.
type PayrollJournalEmployee struct {
	Gross             float64
	EmployeeInsurance float64
	Tax               float64
	OtherDeductions   float64
	Net               float64
	EmployerInsurance float64
	PayableExtraCode  uint64 // the employee's person account (0 = none)
}

// PayrollAccounts are the accounts of the payroll journal.
type PayrollAccounts struct {
	Expense, Payable, InsurancePayable, TaxPayable, EmployerInsuranceExpense, OtherDeductions uint64
}

// payrollLines books a payroll run:
//
//	debit  salary expense (gross) and employer insurance expense
//	credit salary payable per employee (net), insurance payable (employee + employer share),
//	       tax payable and other deductions
//
// It refuses a payslip whose parts do not add up, so an inconsistent payslip can never produce an unbalanced journal.
func payrollLines(rows []PayrollJournalEmployee, a PayrollAccounts) ([]treasuryLine, error) {
	if len(rows) == 0 {
		return nil, ErrInvalidPayslipInput
	}
	gross, emp, tax, other, employer := decimal.Zero, decimal.Zero, decimal.Zero, decimal.Zero, decimal.Zero
	var payableLines []treasuryLine
	for _, r := range rows {
		g, e, t, o, n, er := decimal.NewFromFloat(r.Gross), decimal.NewFromFloat(r.EmployeeInsurance), decimal.NewFromFloat(r.Tax),
			decimal.NewFromFloat(r.OtherDeductions), decimal.NewFromFloat(r.Net), decimal.NewFromFloat(r.EmployerInsurance)
		if !g.Sub(e).Sub(t).Sub(o).Equal(n) || n.IsNegative() || er.IsNegative() {
			return nil, ErrInvalidPayslipInput
		}
		gross, emp, tax, other, employer = gross.Add(g), emp.Add(e), tax.Add(t), other.Add(o), employer.Add(er)
		if n.IsPositive() {
			payableLines = append(payableLines, treasuryLine{AccountCode: a.Payable, ExtraAccountCode: r.PayableExtraCode, Credit: f64(n), Memo: "حقوق پرداختنی"})
		}
	}
	if a.Expense == 0 || a.Payable == 0 || (emp.Add(employer).IsPositive() && a.InsurancePayable == 0) ||
		(tax.IsPositive() && a.TaxPayable == 0) || (other.IsPositive() && a.OtherDeductions == 0) || (employer.IsPositive() && a.EmployerInsuranceExpense == 0) {
		return nil, ErrMissingAccountSetup
	}
	lines := []treasuryLine{{AccountCode: a.Expense, Debit: f64(gross), Memo: "هزینه‌ی حقوق و مزایا"}}
	if employer.IsPositive() {
		lines = append(lines, treasuryLine{AccountCode: a.EmployerInsuranceExpense, Debit: f64(employer), Memo: "بیمه‌ی سهم کارفرما"})
	}
	lines = append(lines, payableLines...)
	if emp.Add(employer).IsPositive() {
		lines = append(lines, treasuryLine{AccountCode: a.InsurancePayable, Credit: f64(emp.Add(employer)), Memo: "بیمه‌ی پرداختنی"})
	}
	if tax.IsPositive() {
		lines = append(lines, treasuryLine{AccountCode: a.TaxPayable, Credit: f64(tax), Memo: "مالیات حقوق پرداختنی"})
	}
	if other.IsPositive() {
		lines = append(lines, treasuryLine{AccountCode: a.OtherDeductions, Credit: f64(other), Memo: "سایر کسورات"})
	}
	return lines, nil
}

// PayrollPayment is the net pay of one employee being paid.
type PayrollPayment struct {
	Net              float64
	PayableExtraCode uint64
}

// payrollPaymentLines books the payment of net salaries: debit the salary payable of each employee, credit the bank.
func payrollPaymentLines(payments []PayrollPayment, payableAcc, bankAcc, bankExtra uint64) ([]treasuryLine, error) {
	if len(payments) == 0 {
		return nil, ErrInvalidPayslipInput
	}
	if payableAcc == 0 || bankAcc == 0 {
		return nil, ErrMissingAccountSetup
	}
	total := decimal.Zero
	var lines []treasuryLine
	for _, p := range payments {
		n := decimal.NewFromFloat(p.Net)
		if !n.IsPositive() {
			continue
		}
		total = total.Add(n)
		lines = append(lines, treasuryLine{AccountCode: payableAcc, ExtraAccountCode: p.PayableExtraCode, Debit: f64(n), Memo: "پرداخت حقوق"})
	}
	if !total.IsPositive() {
		return nil, ErrInvalidPayslipInput
	}
	return append(lines, treasuryLine{AccountCode: bankAcc, ExtraAccountCode: bankExtra, Credit: f64(total), Memo: "پرداخت حقوق"}), nil
}

// YearsOfService is the number of completed years between the hire date and a date (0 when there is no hire date
// or it is in the future).
func YearsOfService(hire *time.Time, asOf time.Time) int {
	if hire == nil || hire.After(asOf) {
		return 0
	}
	years := asOf.Year() - hire.Year()
	if asOf.Month() < hire.Month() || (asOf.Month() == hire.Month() && asOf.Day() < hire.Day()) {
		years--
	}
	if years < 0 {
		return 0
	}
	return years
}

// bracketFromModel converts a stored tax bracket row into the engine type.
func bracketFromModel(r models.TaxBracket) TaxBracket {
	return TaxBracket{From: decimal.NewFromFloat(r.FromAmount), To: decimal.NewFromFloat(r.ToAmount), RatePercent: decimal.NewFromFloat(r.RatePercent)}
}
