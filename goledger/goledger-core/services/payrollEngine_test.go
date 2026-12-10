package services

import (
	"testing"

	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
)

// All numbers below are INVENTED test values, not legal rates.

func testBrackets() []TaxBracket {
	return []TaxBracket{
		{From: dec("0"), To: dec("10000000"), RatePercent: dec("0")},
		{From: dec("10000000"), To: dec("20000000"), RatePercent: dec("10")},
		{From: dec("20000000"), To: dec("0"), RatePercent: dec("20")},
	}
}

func TestProgressiveTax(t *testing.T) {
	cases := map[string]string{"25000000": "2000000", "10000000": "0", "15000000": "500000", "20000000": "1000000", "0": "0", "-5": "0"}
	for income, want := range cases {
		tax, err := ProgressiveTax(dec(income), testBrackets())
		assert.NoError(t, err, income)
		assert.Equal(t, want, tax.String(), income)
	}
	// the order the brackets are given in does not matter
	b := testBrackets()
	b[0], b[2] = b[2], b[0]
	tax, err := ProgressiveTax(dec("25000000"), b)
	assert.NoError(t, err)
	assert.Equal(t, "2000000", tax.String())
	// no brackets: no tax
	tax, err = ProgressiveTax(dec("5000000"), nil)
	assert.NoError(t, err)
	assert.True(t, tax.IsZero())
}

func TestProgressiveTax_InvalidBrackets(t *testing.T) {
	bad := map[string][]TaxBracket{
		"overlap":          {{From: dec("0"), To: dec("10"), RatePercent: dec("1")}, {From: dec("5"), To: dec("20"), RatePercent: dec("2")}},
		"open not last":    {{From: dec("0"), To: dec("0"), RatePercent: dec("1")}, {From: dec("10"), To: dec("20"), RatePercent: dec("2")}},
		"to <= from":       {{From: dec("10"), To: dec("10"), RatePercent: dec("1")}},
		"negative rate":    {{From: dec("0"), To: dec("10"), RatePercent: dec("-1")}},
		"rate above 100":   {{From: dec("0"), To: dec("10"), RatePercent: dec("101")}},
		"negative from":    {{From: dec("-1"), To: dec("10"), RatePercent: dec("1")}},
	}
	for name, b := range bad {
		_, err := ProgressiveTax(dec("5"), b)
		assert.ErrorIs(t, err, ErrInvalidBrackets, name)
	}
}

func days(month Period, statuses map[int]string, overtime map[int]float64, total int) []AttendanceDay {
	var out []AttendanceDay
	for n := 1; n <= total; n++ {
		status, ok := statuses[n]
		if !ok {
			continue
		}
		out = append(out, AttendanceDay{Date: month.Start.AddDate(0, 0, n-1), Status: status, OvertimeHours: overtime[n]})
	}
	return out
}

func allDays(month Period, status string) []AttendanceDay {
	m := map[int]string{}
	for n := 1; n <= 30; n++ {
		m[n] = status
	}
	return days(month, m, nil, 30)
}

func TestSummarizeAttendance(t *testing.T) {
	azar := PeriodOf(1405, 9) // 30 days
	full, err := SummarizeAttendance(allDays(azar, DayPresent), azar, true, false)
	assert.NoError(t, err)
	assert.Equal(t, "30", full.WorkedDays.String())

	m := map[int]string{}
	for n := 1; n <= 20; n++ {
		m[n] = DayPresent
	}
	m[21], m[22], m[23] = DayAbsent, DayAbsent, DayAbsent
	m[24], m[25] = DayLeavePaid, DayLeavePaid
	m[26] = DayLeaveUnpaid
	m[27], m[28] = DayMission, DayMission
	m[29], m[30] = DayHoliday, DayHoliday
	ot := map[int]float64{3: 2.5, 4: 1}
	s, err := SummarizeAttendance(days(azar, m, ot, 30), azar, true, false)
	assert.NoError(t, err)
	assert.Equal(t, "26", s.WorkedDays.String(), "20 present + 2 paid leave + 2 missions + 2 paid holidays")
	assert.Equal(t, "3", s.AbsentDays.String())
	assert.Equal(t, "1", s.UnpaidLeaveDays.String())
	assert.Equal(t, "2", s.PaidLeaveDays.String())
	assert.Equal(t, "2", s.MissionDays.String())
	assert.Equal(t, "2", s.HolidayDays.String())
	assert.Equal(t, "3.5", s.OvertimeHours.String())
	unpaidHolidays, _ := SummarizeAttendance(days(azar, m, ot, 30), azar, false, false)
	assert.Equal(t, "24", unpaidHolidays.WorkedDays.String())
}

func TestSummarizeAttendance_MissingAndInvalid(t *testing.T) {
	azar := PeriodOf(1405, 9)
	only20 := map[int]string{}
	for n := 1; n <= 20; n++ {
		only20[n] = DayPresent
	}
	_, err := SummarizeAttendance(days(azar, only20, nil, 20), azar, true, false)
	assert.ErrorIs(t, err, ErrAttendanceIncomplete)
	s, err := SummarizeAttendance(days(azar, only20, nil, 20), azar, true, true)
	assert.NoError(t, err)
	assert.Equal(t, "30", s.WorkedDays.String(), "unrecorded days count as present only when asked")

	dup := append(allDays(azar, DayPresent), AttendanceDay{Date: azar.Start, Status: DayPresent})
	_, err = SummarizeAttendance(dup, azar, true, false)
	assert.ErrorIs(t, err, ErrAttendanceInvalid, "a date recorded twice")
	outside := []AttendanceDay{{Date: azar.End.AddDate(0, 0, 1), Status: DayPresent}}
	_, err = SummarizeAttendance(outside, azar, true, true)
	assert.ErrorIs(t, err, ErrAttendanceInvalid)
	_, err = SummarizeAttendance([]AttendanceDay{{Date: azar.Start, Status: "napping"}}, azar, true, true)
	assert.ErrorIs(t, err, ErrAttendanceInvalid)
	_, err = SummarizeAttendance([]AttendanceDay{{Date: azar.Start, Status: DayPresent, OvertimeHours: -1}}, azar, true, true)
	assert.ErrorIs(t, err, ErrAttendanceInvalid)
}

func baseParams() map[string]decimal.Decimal {
	return map[string]decimal.Decimal{
		ParamDailyHours: dec("8"), ParamOvertimeRate: dec("1.4"),
		ParamEmployeeInsuranceRate: dec("7"), ParamEmployerInsuranceRate: dec("20"),
	}
}

func scenarioItems() []PayItemDef {
	return []PayItemDef{
		{Code: "housing", Title: "کمک مسکن", Kind: PayBenefit, Formula: "1000000", Taxable: true, Insurable: true},
		{Code: "allowance", Title: "حق جذب", Kind: PayBenefit, Formula: "base * 0.1", Taxable: true},
		{Code: "loan", Title: "قسط وام", Kind: PayDeduction, Formula: "500000"},
	}
}

func TestCalculatePayslip_HandComputedScenario(t *testing.T) {
	r, err := CalculatePayslip(PayslipInput{BaseSalary: dec("30000000"), MonthDays: 30, WorkedDays: dec("30"), OvertimeHours: dec("10"),
		Items: scenarioItems(), Params: baseParams(), Brackets: testBrackets()})
	assert.NoError(t, err)
	assert.Equal(t, 30000000.0, r.EarnedBase)
	assert.Equal(t, 1750000.0, r.Overtime, "daily 1,000,000 / 8 h x 1.4 x 10 h")
	assert.Equal(t, 35750000.0, r.Gross)
	assert.Equal(t, 32750000.0, r.InsuranceBase, "the 3,000,000 allowance is not insurable")
	assert.Equal(t, 2292500.0, r.EmployeeInsurance)
	assert.Equal(t, 6550000.0, r.EmployerInsurance)
	assert.Equal(t, 33457500.0, r.TaxableIncome, "taxable gross minus the employee insurance share")
	assert.Equal(t, 3691500.0, r.Tax, "1,000,000 on the 2nd step + 20% of 13,457,500")
	assert.Equal(t, 500000.0, r.OtherDeductions)
	assert.Equal(t, 29266000.0, r.Net)
	// the payslip always adds up
	assert.Equal(t, r.Net, AddPayed(AddPayed(AddPayed(r.Gross, -r.EmployeeInsurance), -r.Tax), -r.OtherDeductions))
}

func TestCalculatePayslip_PartialMonthCeilingAndExemption(t *testing.T) {
	p := baseParams()
	p[ParamInsuranceCeiling] = dec("20000000")
	r, err := CalculatePayslip(PayslipInput{BaseSalary: dec("30000000"), MonthDays: 30, WorkedDays: dec("15"), Items: scenarioItems(), Params: p, Brackets: testBrackets()})
	assert.NoError(t, err)
	assert.Equal(t, 15000000.0, r.EarnedBase, "half the month")
	assert.Equal(t, 0.0, r.Overtime)
	assert.Equal(t, 16000000.0, r.InsuranceBase, "15M + housing 1M is below the 20M ceiling")

	p[ParamInsuranceCeiling] = dec("10000000")
	capped, _ := CalculatePayslip(PayslipInput{BaseSalary: dec("30000000"), MonthDays: 30, WorkedDays: dec("30"), Items: scenarioItems(), Params: p, Brackets: testBrackets()})
	assert.Equal(t, 10000000.0, capped.InsuranceBase)
	assert.Equal(t, 700000.0, capped.EmployeeInsurance)

	p[ParamTaxMonthlyExemption] = dec("100000000")
	exempt, _ := CalculatePayslip(PayslipInput{BaseSalary: dec("30000000"), MonthDays: 30, WorkedDays: dec("30"), Params: p, Brackets: testBrackets()})
	assert.Equal(t, 0.0, exempt.TaxableIncome, "an exemption larger than the income never makes it negative")
	assert.Equal(t, 0.0, exempt.Tax)
}

func TestCalculatePayslip_BonusAndPenalty(t *testing.T) {
	r, err := CalculatePayslip(PayslipInput{BaseSalary: dec("10000000"), MonthDays: 30, WorkedDays: dec("30"), Params: baseParams(),
		Brackets: []TaxBracket{{From: dec("0"), To: dec("0"), RatePercent: dec("0")}},
		Extras: []ExtraLine{
			{Title: "پاداش", Kind: LineBonus, Amount: dec("1000000"), Taxable: true, Insurable: true},
			{Title: "جریمه", Kind: LinePenalty, Amount: dec("200000")},
		}})
	assert.NoError(t, err)
	assert.Equal(t, 11000000.0, r.Gross)
	assert.Equal(t, 770000.0, r.EmployeeInsurance)
	assert.Equal(t, 200000.0, r.OtherDeductions)
	assert.Equal(t, 10030000.0, r.Net)
}

func TestCalculatePayslip_ItemsCanUseEarlierItemsAndVariables(t *testing.T) {
	items := []PayItemDef{
		{Code: "housing", Kind: PayBenefit, Formula: "1000000", Taxable: true},
		{Code: "half", Kind: PayBenefit, Formula: "housing * 0.5 + children * 100000", Taxable: true},
	}
	r, err := CalculatePayslip(PayslipInput{BaseSalary: dec("10000000"), MonthDays: 30, WorkedDays: dec("30"), Items: items, Params: baseParams(),
		Variables: map[string]decimal.Decimal{"Children": dec("2")}})
	assert.NoError(t, err)
	assert.Equal(t, 11700000.0, r.Gross, "10,000,000 + 1,000,000 + (500,000 + 200,000)")
}

func TestCalculatePayslip_Errors(t *testing.T) {
	ok := PayslipInput{BaseSalary: dec("10000000"), MonthDays: 30, WorkedDays: dec("30"), Params: baseParams()}
	_, err := CalculatePayslip(ok)
	assert.NoError(t, err)

	noParams := ok
	noParams.Params = map[string]decimal.Decimal{}
	_, err = CalculatePayslip(noParams)
	assert.ErrorIs(t, err, ErrPayrollParamMissing)

	overtimeNoHours := ok
	overtimeNoHours.OvertimeHours = dec("5")
	overtimeNoHours.Params = map[string]decimal.Decimal{ParamEmployeeInsuranceRate: dec("7"), ParamEmployerInsuranceRate: dec("20")}
	_, err = CalculatePayslip(overtimeNoHours)
	assert.ErrorIs(t, err, ErrPayrollParamMissing)

	tooManyDays := ok
	tooManyDays.WorkedDays = dec("31")
	_, err = CalculatePayslip(tooManyDays)
	assert.ErrorIs(t, err, ErrInvalidPayslipInput)

	negativeNet := ok
	negativeNet.Items = []PayItemDef{{Code: "x", Kind: PayDeduction, Formula: "50000000"}}
	_, err = CalculatePayslip(negativeNet)
	assert.ErrorIs(t, err, ErrNegativeNet)

	negativeItem := ok
	negativeItem.Items = []PayItemDef{{Code: "x", Kind: PayBenefit, Formula: "0-5"}}
	_, err = CalculatePayslip(negativeItem)
	assert.ErrorIs(t, err, ErrNegativeAmount)

	unknownVar := ok
	unknownVar.Items = []PayItemDef{{Code: "x", Kind: PayBenefit, Formula: "nothing_like_this * 2"}}
	_, err = CalculatePayslip(unknownVar)
	assert.ErrorIs(t, err, ErrFormulaVariable)

	badKind := ok
	badKind.Items = []PayItemDef{{Code: "x", Kind: "gift", Formula: "1"}}
	_, err = CalculatePayslip(badKind)
	assert.ErrorIs(t, err, ErrInvalidPayslipInput)

	badBrackets := ok
	badBrackets.Brackets = []TaxBracket{{From: dec("0"), To: dec("10"), RatePercent: dec("1")}, {From: dec("5"), To: dec("20"), RatePercent: dec("1")}}
	_, err = CalculatePayslip(badBrackets)
	assert.ErrorIs(t, err, ErrInvalidBrackets)
}

func twoEmployees() []PayrollJournalEmployee {
	return []PayrollJournalEmployee{
		{Gross: 35750000, EmployeeInsurance: 2292500, Tax: 3691500, OtherDeductions: 500000, Net: 29266000, EmployerInsurance: 6550000, PayableExtraCode: 11},
		{Gross: 10000000, EmployeeInsurance: 700000, Net: 9300000, EmployerInsurance: 2000000, PayableExtraCode: 12},
	}
}

func payrollAccounts() PayrollAccounts {
	return PayrollAccounts{Expense: 6501, Payable: 3201, InsurancePayable: 3202, TaxPayable: 3203, EmployerInsuranceExpense: 6502, OtherDeductions: 3204}
}

func TestPayrollLines_BalancedAndPerEmployeePayable(t *testing.T) {
	lines, err := payrollLines(twoEmployees(), payrollAccounts())
	assert.NoError(t, err)
	assert.True(t, treasuryLinesBalanced(lines))
	byAccount := map[uint64]float64{}
	var payableCodes []uint64
	for _, l := range lines {
		byAccount[l.AccountCode] = AddPayed(byAccount[l.AccountCode], l.Debit+l.Credit)
		if l.AccountCode == 3201 {
			payableCodes = append(payableCodes, l.ExtraAccountCode)
		}
	}
	assert.Equal(t, 45750000.0, byAccount[6501], "gross of both employees")
	assert.Equal(t, 8550000.0, byAccount[6502], "employer insurance")
	assert.Equal(t, 38566000.0, byAccount[3201], "net pay")
	assert.Equal(t, 11542500.0, byAccount[3202], "employee + employer insurance")
	assert.Equal(t, 3691500.0, byAccount[3203])
	assert.Equal(t, 500000.0, byAccount[3204])
	assert.Equal(t, []uint64{11, 12}, payableCodes, "each employee's payable carries his own account")
}

func TestPayrollLines_RejectsInconsistentOrIncompleteInput(t *testing.T) {
	broken := twoEmployees()
	broken[0].Net += 1
	_, err := payrollLines(broken, payrollAccounts())
	assert.ErrorIs(t, err, ErrInvalidPayslipInput, "a payslip whose parts do not add up never reaches the books")
	_, err = payrollLines(nil, payrollAccounts())
	assert.ErrorIs(t, err, ErrInvalidPayslipInput)
	noTax := payrollAccounts()
	noTax.TaxPayable = 0
	_, err = payrollLines(twoEmployees(), noTax)
	assert.ErrorIs(t, err, ErrMissingAccountSetup)
	noExpense := payrollAccounts()
	noExpense.Expense = 0
	_, err = payrollLines(twoEmployees(), noExpense)
	assert.ErrorIs(t, err, ErrMissingAccountSetup)
}

func TestPayrollPaymentLines(t *testing.T) {
	lines, err := payrollPaymentLines([]PayrollPayment{{29266000, 11}, {9300000, 12}, {0, 13}}, 3201, 1101, 55)
	assert.NoError(t, err)
	assert.Len(t, lines, 3, "a zero net pay creates no line")
	assert.True(t, treasuryLinesBalanced(lines))
	assert.Equal(t, 38566000.0, lines[2].Credit)
	assert.Equal(t, uint64(55), lines[2].ExtraAccountCode)
	_, err = payrollPaymentLines(nil, 3201, 1101, 0)
	assert.ErrorIs(t, err, ErrInvalidPayslipInput)
	_, err = payrollPaymentLines([]PayrollPayment{{0, 1}}, 3201, 1101, 0)
	assert.ErrorIs(t, err, ErrInvalidPayslipInput)
	_, err = payrollPaymentLines([]PayrollPayment{{5, 1}}, 0, 1101, 0)
	assert.ErrorIs(t, err, ErrMissingAccountSetup)
}

func TestSummarizeAttendanceBetween_EmployeeJoinedMidMonth(t *testing.T) {
	azar := PeriodOf(1405, 9)
	hire := azar.Start.AddDate(0, 0, 10) // first working day is the 11th
	m := map[int]string{}
	for n := 11; n <= 30; n++ {
		m[n] = DayPresent
	}
	s, err := SummarizeAttendanceBetween(days(azar, m, nil, 30), azar, hire, azar.End, true, false)
	assert.NoError(t, err)
	assert.Equal(t, "20", s.WorkedDays.String(), "only the 20 employed days exist for him")
	// days before the hire date are not required, and records there are ignored
	m[3] = DayAbsent
	s, err = SummarizeAttendanceBetween(days(azar, m, nil, 30), azar, hire, azar.End, true, false)
	assert.NoError(t, err)
	assert.Equal(t, "0", s.AbsentDays.String())
	// but the employed days must all be recorded
	delete(m, 15)
	_, err = SummarizeAttendanceBetween(days(azar, m, nil, 30), azar, hire, azar.End, true, false)
	assert.ErrorIs(t, err, ErrAttendanceIncomplete)
	// leaving before the month ends
	left := azar.Start.AddDate(0, 0, 4)
	only5 := map[int]string{1: DayPresent, 2: DayPresent, 3: DayPresent, 4: DayPresent, 5: DayPresent}
	s, err = SummarizeAttendanceBetween(days(azar, only5, nil, 30), azar, azar.Start, left, true, false)
	assert.NoError(t, err)
	assert.Equal(t, "5", s.WorkedDays.String())
}

func TestYearsOfService(t *testing.T) {
	hire := utc(2020, 6, 15)
	assert.Equal(t, 5, YearsOfService(&hire, utc(2025, 6, 15)), "on the anniversary")
	assert.Equal(t, 4, YearsOfService(&hire, utc(2025, 6, 14)), "the day before")
	assert.Equal(t, 0, YearsOfService(&hire, utc(2020, 12, 1)))
	assert.Equal(t, 0, YearsOfService(&hire, utc(2019, 1, 1)), "hired in the future")
	assert.Equal(t, 0, YearsOfService(nil, utc(2025, 1, 1)))
}
