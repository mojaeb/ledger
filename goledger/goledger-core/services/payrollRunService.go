package services

import (
	"fmt"
	"strings"
	"time"

	"github.com/shopspring/decimal"
	"goledger/goledger-core/models"
	"goledger/goledger-core/schemaHelper"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// Boolean-like yearly parameters of the attendance policy (1 = yes).
const (
	ParamHolidaysPaid         = "holidays_paid"          // default yes: holidays are paid days
	ParamUnrecordedAsPresent  = "unrecorded_as_present"  // default no: an unrecorded day is an error
)

func paramFlag(params map[string]decimal.Decimal, key string, def bool) bool {
	v, ok := params[key]
	if !ok {
		return def
	}
	return !v.IsZero()
}

// loadParams reads the yearly parameters as exact decimals.
func loadParams(tx *gorm.DB, bookID uint64, year int) (map[string]decimal.Decimal, error) {
	var rows []models.PayrollParam
	if err := tx.Where("book_id = ? AND year = ?", bookID, year).Find(&rows).Error; err != nil {
		return nil, err
	}
	out := make(map[string]decimal.Decimal, len(rows))
	for _, r := range rows {
		out[r.Key] = decimal.NewFromFloat(r.Value)
	}
	return out, nil
}

// Calculate computes the payslips of a month. With preview=true nothing is saved. Otherwise the draft run of the
// month is (re)created; a locked or paid run is never touched.
func (s *PayrollService) Calculate(tenantID int64, bookID uint64, year, month int, preview bool) (*models.PayrollRun, error) {
	if !validYearMonth(year, month) {
		return nil, ErrInvalidPeriod
	}
	period := PeriodOf(year, month)
	monthDays := int(period.End.Sub(period.Start).Hours()/24) + 1

	tx := schemaHelper.Start(s.DB, tenantID)
	if err := ensureMonthOpen(tx, bookID, year, month); err != nil {
		schemaHelper.Rollback(tx)
		return nil, err
	}
	params, err := loadParams(tx, bookID, year)
	if err != nil {
		schemaHelper.Rollback(tx)
		return nil, err
	}
	var bracketRows []models.TaxBracket
	if err := tx.Where("book_id = ? AND year = ?", bookID, year).Find(&bracketRows).Error; err != nil {
		schemaHelper.Rollback(tx)
		return nil, err
	}
	brackets := make([]TaxBracket, 0, len(bracketRows))
	for _, r := range bracketRows {
		brackets = append(brackets, bracketFromModel(r))
	}
	var itemRows []models.PayItem
	if err := tx.Where("book_id = ? AND is_active = ?", bookID, true).Order("sort_order asc, id asc").Find(&itemRows).Error; err != nil {
		schemaHelper.Rollback(tx)
		return nil, err
	}
	items := make([]PayItemDef, 0, len(itemRows))
	for _, it := range itemRows {
		items = append(items, PayItemDef{Code: it.Code, Title: it.Title, Kind: it.Kind, Formula: it.Formula, Taxable: it.Taxable, Insurable: it.Insurable})
	}
	holidaysPaid, unrecorded := paramFlag(params, ParamHolidaysPaid, true), paramFlag(params, ParamUnrecordedAsPresent, false)

	var employees []models.Employee
	if err := tx.Where("book_id = ? AND (hire_date IS NULL OR hire_date <= ?) AND (termination_date IS NULL OR termination_date >= ?)",
		bookID, period.End, period.Start).Order("code asc").Find(&employees).Error; err != nil {
		schemaHelper.Rollback(tx)
		return nil, err
	}

	run := &models.PayrollRun{Year: year, Month: month, Status: models.PayrollDraft, BookId: bookID, Version: 1}
	for i := range employees {
		e := &employees[i]
		if e.Status == "terminated" && e.TerminationDate == nil {
			continue
		}
		var contracts []models.EmploymentContract
		if err := tx.Where("book_id = ? AND employee_id = ? AND valid_from <= ? AND (valid_to IS NULL OR valid_to >= ?)",
			bookID, e.ID, period.End, period.Start).Order("valid_from desc").Limit(1).Find(&contracts).Error; err != nil {
			schemaHelper.Rollback(tx)
			return nil, err
		}
		if len(contracts) == 0 {
			schemaHelper.Rollback(tx)
			return nil, fmt.Errorf("employee %s: %w", e.Code, ErrNoContract)
		}
		var records []models.AttendanceRecord
		if err := tx.Where("book_id = ? AND employee_id = ? AND date >= ? AND date < ?", bookID, e.ID, period.Start, period.End.AddDate(0, 0, 1)).Find(&records).Error; err != nil {
			schemaHelper.Rollback(tx)
			return nil, err
		}
		attendance := make([]AttendanceDay, 0, len(records))
		for _, r := range records {
			attendance = append(attendance, AttendanceDay{Date: r.Date, Status: r.Status, OvertimeHours: r.OvertimeHours})
		}
		from, to := period.Start, period.End
		if e.HireDate != nil && e.HireDate.After(from) {
			from = dateOnly(*e.HireDate)
		}
		if e.TerminationDate != nil && e.TerminationDate.Before(to) {
			to = dateOnly(*e.TerminationDate)
		}
		summary, err := SummarizeAttendanceBetween(attendance, period, from, to, holidaysPaid, unrecorded)
		if err != nil {
			schemaHelper.Rollback(tx)
			return nil, fmt.Errorf("employee %s: %w", e.Code, err)
		}
		var bonuses []models.BonusPenalty
		if err := tx.Where("book_id = ? AND employee_id = ? AND year = ? AND month = ?", bookID, e.ID, year, month).Order("id asc").Find(&bonuses).Error; err != nil {
			schemaHelper.Rollback(tx)
			return nil, err
		}
		extras := make([]ExtraLine, 0, len(bonuses))
		for _, b := range bonuses {
			extras = append(extras, ExtraLine{Title: b.Title, Kind: b.Kind, Amount: decimal.NewFromFloat(b.Amount), Taxable: b.Taxable, Insurable: b.Insurable})
		}
		result, err := CalculatePayslip(PayslipInput{
			BaseSalary: decimal.NewFromFloat(contracts[0].BaseSalary), MonthDays: monthDays,
			WorkedDays: summary.WorkedDays, OvertimeHours: summary.OvertimeHours,
			Items: items, Extras: extras, Params: params, Brackets: brackets,
			Variables: map[string]decimal.Decimal{
				"children":         decimal.NewFromInt(int64(e.Children)),
				"years_of_service": decimal.NewFromInt(int64(YearsOfService(e.HireDate, period.End))),
			},
		})
		if err != nil {
			schemaHelper.Rollback(tx)
			return nil, fmt.Errorf("employee %s: %w", e.Code, err)
		}
		slip := &models.Payslip{EmployeeId: e.ID, Employee: e, WorkedDays: f64(summary.WorkedDays), OvertimeHours: f64(summary.OvertimeHours),
			Gross: result.Gross, InsuranceBase: result.InsuranceBase, EmployeeInsurance: result.EmployeeInsurance, EmployerInsurance: result.EmployerInsurance,
			TaxableIncome: result.TaxableIncome, Tax: result.Tax, OtherDeductions: result.OtherDeductions, Net: result.Net, BookId: bookID}
		for _, l := range result.Lines {
			slip.Lines = append(slip.Lines, &models.PayslipLine{Code: l.Code, Title: l.Title, Kind: l.Kind, Amount: l.Amount})
		}
		run.Payslips = append(run.Payslips, slip)
		run.TotalGross = AddPayed(run.TotalGross, slip.Gross)
		run.TotalNet = AddPayed(run.TotalNet, slip.Net)
		run.TotalInsurance = AddPayed(AddPayed(run.TotalInsurance, slip.EmployeeInsurance), slip.EmployerInsurance)
		run.TotalTax = AddPayed(run.TotalTax, slip.Tax)
	}
	if len(run.Payslips) == 0 {
		schemaHelper.Rollback(tx)
		return nil, fmt.Errorf("%w: no employee is on the payroll in this month", ErrInvalidPayslipInput)
	}
	if preview {
		schemaHelper.Rollback(tx)
		return run, nil
	}

	// replace the draft of the month
	var existing []models.PayrollRun
	if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("book_id = ? AND year = ? AND month = ?", bookID, year, month).Limit(1).Find(&existing).Error; err != nil {
		schemaHelper.Rollback(tx)
		return nil, err
	}
	if len(existing) == 1 {
		old := existing[0]
		if old.Status != models.PayrollDraft {
			schemaHelper.Rollback(tx)
			return nil, ErrPayrollLocked
		}
		var slipIDs []uint64
		if err := tx.Model(&models.Payslip{}).Where("run_id = ?", old.ID).Pluck("id", &slipIDs).Error; err != nil {
			schemaHelper.Rollback(tx)
			return nil, err
		}
		if len(slipIDs) > 0 {
			if err := tx.Unscoped().Where("payslip_id IN ?", slipIDs).Delete(&models.PayslipLine{}).Error; err != nil {
				schemaHelper.Rollback(tx)
				return nil, err
			}
		}
		if err := tx.Unscoped().Where("run_id = ?", old.ID).Delete(&models.Payslip{}).Error; err != nil {
			schemaHelper.Rollback(tx)
			return nil, err
		}
		if err := tx.Unscoped().Delete(&old).Error; err != nil {
			schemaHelper.Rollback(tx)
			return nil, err
		}
	}
	if err := tx.Omit("Payslips.Employee").Create(run).Error; err != nil {
		schemaHelper.Rollback(tx)
		return nil, err
	}
	if err := schemaHelper.Commit(tx).Error; err != nil {
		return nil, err
	}
	return run, nil
}

func (s *PayrollService) loadRun(tx *gorm.DB, bookID, id uint64, lock bool) (*models.PayrollRun, error) {
	query := tx
	if lock {
		query = query.Clauses(clause.Locking{Strength: "UPDATE"})
	}
	var run models.PayrollRun
	if err := query.Preload("Payslips").Preload("Payslips.Employee").Preload("Payslips.Lines").Where("book_id = ?", bookID).First(&run, id).Error; err != nil {
		return nil, err
	}
	return &run, nil
}

func (s *PayrollService) GetRun(tenantID int64, bookID, id uint64) (*models.PayrollRun, error) {
	tx := schemaHelper.Start(s.DB, tenantID)
	defer schemaHelper.Rollback(tx)
	return s.loadRun(tx, bookID, id, false)
}

func (s *PayrollService) ListRuns(tenantID int64, bookID uint64) ([]models.PayrollRun, error) {
	tx := schemaHelper.Start(s.DB, tenantID)
	defer schemaHelper.Rollback(tx)
	var list []models.PayrollRun
	err := tx.Where("book_id = ?", bookID).Order("year desc, month desc").Limit(120).Find(&list).Error
	return list, err
}

// personCodes maps employee id to the code of his person account (missing = no account).
func personCodes(tx *gorm.DB, employees []*models.Employee) (map[uint64]uint64, error) {
	var accountIDs []uint64
	for _, e := range employees {
		if e != nil && e.ExtraAccountId != 0 {
			accountIDs = append(accountIDs, e.ExtraAccountId)
		}
	}
	codes := map[uint64]uint64{}
	if len(accountIDs) == 0 {
		return codes, nil
	}
	var accounts []models.ExtraAccount
	if err := tx.Select("id", "code").Where("id IN ?", accountIDs).Find(&accounts).Error; err != nil {
		return nil, err
	}
	byAccount := map[uint64]uint64{}
	for _, a := range accounts {
		byAccount[a.ID] = uint64(a.Code)
	}
	for _, e := range employees {
		if e != nil && e.ExtraAccountId != 0 {
			codes[e.ID] = byAccount[e.ExtraAccountId]
		}
	}
	return codes, nil
}

// LockRun posts the payroll journal and locks the run: from then on neither the payslips nor the attendance or
// bonuses of that month can change. The journal is created in the same transaction as the status change.
func (s *PayrollService) LockRun(tenantID int64, bookID, id uint64, version int) (*models.PayrollRun, error) {
	tx := schemaHelper.Start(s.DB, tenantID)
	run, err := s.loadRun(tx, bookID, id, true)
	if err != nil {
		schemaHelper.Rollback(tx)
		return nil, err
	}
	if err := CheckVersion(run.Version, version, false); err != nil {
		schemaHelper.Rollback(tx)
		return nil, err
	}
	if run.Status != models.PayrollDraft {
		schemaHelper.Rollback(tx)
		return nil, ErrPayrollRunState
	}
	setting, err := NewSettingService(tx).FindByTenantId(uint(tenantID))
	if err != nil || setting == nil {
		schemaHelper.Rollback(tx)
		if err == nil {
			err = ErrMissingAccountSetup
		}
		return nil, err
	}
	employees := make([]*models.Employee, 0, len(run.Payslips))
	for _, p := range run.Payslips {
		employees = append(employees, p.Employee)
	}
	codes, err := personCodes(tx, employees)
	if err != nil {
		schemaHelper.Rollback(tx)
		return nil, err
	}
	rows := make([]PayrollJournalEmployee, 0, len(run.Payslips))
	for _, p := range run.Payslips {
		rows = append(rows, PayrollJournalEmployee{Gross: p.Gross, EmployeeInsurance: p.EmployeeInsurance, Tax: p.Tax, OtherDeductions: p.OtherDeductions,
			Net: p.Net, EmployerInsurance: p.EmployerInsurance, PayableExtraCode: codes[p.EmployeeId]})
	}
	lines, err := payrollLines(rows, PayrollAccounts{
		Expense: uint64(setting.PayrollExpenseAccountCode), Payable: uint64(setting.PayrollPayableAccountCode),
		InsurancePayable: uint64(setting.PayrollInsurancePayableAccountCode), TaxPayable: uint64(setting.PayrollTaxPayableAccountCode),
		EmployerInsuranceExpense: uint64(setting.PayrollEmployerInsuranceAccountCode), OtherDeductions: uint64(setting.PayrollOtherDeductionAccountCode),
	})
	if err != nil {
		schemaHelper.Rollback(tx)
		return nil, err
	}
	period := PeriodOf(run.Year, run.Month)
	end := period.End
	journal, err := postTreasuryJournal(tx, tenantID, bookID, &end, "حقوق و دستمزد "+period.Key, lines, map[string]interface{}{"payroll_run_id": run.ID})
	if err != nil {
		schemaHelper.Rollback(tx)
		return nil, err
	}
	if err := tx.Model(run).Updates(map[string]interface{}{"status": models.PayrollLocked, "journal_id": journal.ID, "version": run.Version + 1}).Error; err != nil {
		schemaHelper.Rollback(tx)
		return nil, err
	}
	if err := schemaHelper.Commit(tx).Error; err != nil {
		return nil, err
	}
	run.Status, run.JournalId, run.Version = models.PayrollLocked, journal.ID, run.Version+1
	return run, nil
}

// PayRun pays the net salaries from a bank/cash account: it debits the salary payable of every employee and
// credits the bank, then marks the run as paid.
func (s *PayrollService) PayRun(tenantID int64, bookID, id uint64, version int, bankAccountCode, bankExtraCode uint64, paidAt time.Time) (*models.PayrollRun, error) {
	tx := schemaHelper.Start(s.DB, tenantID)
	run, err := s.loadRun(tx, bookID, id, true)
	if err != nil {
		schemaHelper.Rollback(tx)
		return nil, err
	}
	if err := CheckVersion(run.Version, version, false); err != nil {
		schemaHelper.Rollback(tx)
		return nil, err
	}
	if run.Status != models.PayrollLocked {
		schemaHelper.Rollback(tx)
		return nil, ErrPayrollRunState
	}
	setting, err := NewSettingService(tx).FindByTenantId(uint(tenantID))
	if err != nil || setting == nil {
		schemaHelper.Rollback(tx)
		if err == nil {
			err = ErrMissingAccountSetup
		}
		return nil, err
	}
	employees := make([]*models.Employee, 0, len(run.Payslips))
	for _, p := range run.Payslips {
		employees = append(employees, p.Employee)
	}
	codes, err := personCodes(tx, employees)
	if err != nil {
		schemaHelper.Rollback(tx)
		return nil, err
	}
	payments := make([]PayrollPayment, 0, len(run.Payslips))
	for _, p := range run.Payslips {
		payments = append(payments, PayrollPayment{Net: p.Net, PayableExtraCode: codes[p.EmployeeId]})
	}
	lines, err := payrollPaymentLines(payments, uint64(setting.PayrollPayableAccountCode), bankAccountCode, bankExtraCode)
	if err != nil {
		schemaHelper.Rollback(tx)
		return nil, err
	}
	when := paidAt
	journal, err := postTreasuryJournal(tx, tenantID, bookID, &when, fmt.Sprintf("پرداخت حقوق %04d-%02d", run.Year, run.Month), lines, map[string]interface{}{"payroll_run_id": run.ID})
	if err != nil {
		schemaHelper.Rollback(tx)
		return nil, err
	}
	if err := tx.Model(run).Updates(map[string]interface{}{"status": models.PayrollPaid, "payment_journal_id": journal.ID, "paid_at": &when, "version": run.Version + 1}).Error; err != nil {
		schemaHelper.Rollback(tx)
		return nil, err
	}
	if err := schemaHelper.Commit(tx).Error; err != nil {
		return nil, err
	}
	run.Status, run.PaymentJournalId, run.PaidAt, run.Version = models.PayrollPaid, journal.ID, &when, run.Version+1
	return run, nil
}

// PayslipPrint is the data of a printable payslip (rendering to PDF is done by the client).
type PayslipPrint struct {
	Period      string               `json:"period"`
	RunStatus   string               `json:"run_status"`
	Employee    models.Employee      `json:"employee"`
	Payslip     models.Payslip       `json:"payslip"`
	Earnings    []*models.PayslipLine `json:"earnings"`
	Deductions  []*models.PayslipLine `json:"deductions"`
}

// Payslip returns one payslip with its lines split into earnings and deductions.
func (s *PayrollService) Payslip(tenantID int64, bookID, payslipID uint64) (*PayslipPrint, error) {
	tx := schemaHelper.Start(s.DB, tenantID)
	defer schemaHelper.Rollback(tx)
	var slip models.Payslip
	if err := tx.Preload("Employee").Preload("Lines", func(db *gorm.DB) *gorm.DB { return db.Order("id asc") }).
		Where("book_id = ?", bookID).First(&slip, payslipID).Error; err != nil {
		return nil, err
	}
	var run models.PayrollRun
	if err := tx.First(&run, slip.RunId).Error; err != nil {
		return nil, err
	}
	out := &PayslipPrint{Period: fmt.Sprintf("%04d-%02d", run.Year, run.Month), RunStatus: run.Status, Payslip: slip}
	if slip.Employee != nil {
		out.Employee = *slip.Employee
	}
	for _, l := range slip.Lines {
		switch l.Kind {
		case LineDeduction, LinePenalty, LineInsurance, LineTax:
			out.Deductions = append(out.Deductions, l)
		default:
			out.Earnings = append(out.Earnings, l)
		}
	}
	return out, nil
}

// InsuranceRow is one employee of the monthly insurance list.
type InsuranceRow struct {
	EmployeeCode      string  `json:"employee_code"`
	Name              string  `json:"name"`
	NationalId        string  `json:"national_id"`
	InsuranceNumber   string  `json:"insurance_number"`
	WorkedDays        float64 `json:"worked_days"`
	InsuranceBase     float64 `json:"insurance_base"`
	EmployeeShare     float64 `json:"employee_share"`
	EmployerShare     float64 `json:"employer_share"`
}

// InsuranceList is the data of the monthly insurance list (the official file format of the insurance
// organization is not produced here).
type InsuranceList struct {
	Period        string         `json:"period"`
	Rows          []InsuranceRow `json:"rows"`
	TotalBase     float64        `json:"total_base"`
	TotalEmployee float64        `json:"total_employee"`
	TotalEmployer float64        `json:"total_employer"`
}

func (s *PayrollService) InsuranceList(tenantID int64, bookID uint64, year, month int) (*InsuranceList, error) {
	if !validYearMonth(year, month) {
		return nil, ErrInvalidPeriod
	}
	tx := schemaHelper.Start(s.DB, tenantID)
	defer schemaHelper.Rollback(tx)
	var runs []models.PayrollRun
	if err := tx.Preload("Payslips").Preload("Payslips.Employee").Where("book_id = ? AND year = ? AND month = ?", bookID, year, month).Limit(1).Find(&runs).Error; err != nil {
		return nil, err
	}
	if len(runs) == 0 {
		return nil, ErrNoPayrollRun
	}
	list := &InsuranceList{Period: fmt.Sprintf("%04d-%02d", year, month)}
	for _, p := range runs[0].Payslips {
		row := InsuranceRow{WorkedDays: p.WorkedDays, InsuranceBase: p.InsuranceBase, EmployeeShare: p.EmployeeInsurance, EmployerShare: p.EmployerInsurance}
		if p.Employee != nil {
			row.EmployeeCode, row.NationalId, row.InsuranceNumber = p.Employee.Code, p.Employee.NationalId, p.Employee.InsuranceNumber
			row.Name = strings.TrimSpace(p.Employee.FirstName + " " + p.Employee.LastName)
		}
		list.Rows = append(list.Rows, row)
		list.TotalBase = AddPayed(list.TotalBase, row.InsuranceBase)
		list.TotalEmployee = AddPayed(list.TotalEmployee, row.EmployeeShare)
		list.TotalEmployer = AddPayed(list.TotalEmployer, row.EmployerShare)
	}
	return list, nil
}
