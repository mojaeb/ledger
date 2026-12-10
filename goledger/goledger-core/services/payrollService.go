package services

import (
	"errors"
	"math"
	"regexp"
	"strings"
	"time"

	"goledger/goledger-core/models"
	"goledger/goledger-core/schemaHelper"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var (
	ErrPayrollLocked    = errors.New("the payroll of this month is locked or paid and can no longer change")
	ErrNoContract       = errors.New("the employee has no pay decree (contract) valid in this month")
	ErrInvalidEmployee  = errors.New("invalid employee: a code, a last name and valid dates are required")
	ErrInvalidContract  = errors.New("invalid contract: a positive base salary, a start date, an end date not before it, and no overlap with another contract")
	ErrInvalidPayItem   = errors.New("invalid pay item: a code (letters, digits, underscore), a title, a kind and a valid formula are required")
	ErrInvalidParam     = errors.New("invalid parameter: a year, a key and a non-negative value are required")
	ErrEmployeeHasPay   = errors.New("an employee with payslips cannot be deleted; mark him as terminated instead")
	ErrEmployeeCode     = errors.New("an employee with this code already exists")
	ErrInvalidBonus     = errors.New("invalid bonus/penalty: an employee, a month, a kind (bonus or penalty) and a positive amount are required")
	ErrPayrollRunState  = errors.New("the payroll run is not in the right state for this operation")
	ErrNoPayrollRun     = errors.New("there is no payroll run for this month")
)

var payItemCode = regexp.MustCompile(`^[a-z][a-z0-9_]{0,39}$`)

// reserved formula variables: a pay item code must not hide them.
var reservedVariables = map[string]bool{"base": true, "earned_base": true, "daily": true, "hourly": true, "worked_days": true,
	"month_days": true, "overtime": true, "children": true, "years_of_service": true}

// PayrollService manages the payroll configuration (parameters, tax brackets, pay items), employees, contracts,
// attendance and monthly bonuses/penalties. The monthly calculation lives in payrollRunService.go.
type PayrollService struct {
	DB *gorm.DB
}

func NewPayrollService(db *gorm.DB) *PayrollService {
	return &PayrollService{DB: db}
}

// monthRunStatus returns the status of the run of a month ("" when there is none).
func monthRunStatus(tx *gorm.DB, bookID uint64, year, month int) (string, error) {
	var runs []models.PayrollRun
	if err := tx.Select("id", "status").Where("book_id = ? AND year = ? AND month = ?", bookID, year, month).Limit(1).Find(&runs).Error; err != nil {
		return "", err
	}
	if len(runs) == 0 {
		return "", nil
	}
	return runs[0].Status, nil
}

func ensureMonthOpen(tx *gorm.DB, bookID uint64, year, month int) error {
	status, err := monthRunStatus(tx, bookID, year, month)
	if err != nil {
		return err
	}
	if status == models.PayrollLocked || status == models.PayrollPaid {
		return ErrPayrollLocked
	}
	return nil
}

func validYearMonth(year, month int) bool { return year >= 1300 && year <= 1600 && month >= 1 && month <= 12 }

// ---- parameters and brackets ----------------------------------------------------------------

func (s *PayrollService) ListParams(tenantID int64, bookID uint64, year int) ([]models.PayrollParam, error) {
	tx := schemaHelper.Start(s.DB, tenantID)
	defer schemaHelper.Rollback(tx)
	var list []models.PayrollParam
	err := tx.Where("book_id = ? AND year = ?", bookID, year).Order("key asc").Find(&list).Error
	return list, err
}

// SetParam creates or replaces one yearly parameter.
func (s *PayrollService) SetParam(tenantID int64, bookID uint64, year int, key string, value float64) error {
	key = strings.ToLower(strings.TrimSpace(key))
	if year < 1300 || year > 1600 || key == "" || len(key) > 60 || value < 0 || math.IsNaN(value) || math.IsInf(value, 0) {
		return ErrInvalidParam
	}
	tx := schemaHelper.Start(s.DB, tenantID)
	row := models.PayrollParam{Year: year, Key: key, Value: value, BookId: bookID}
	err := tx.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "year"}, {Name: "key"}, {Name: "book_id"}},
		DoUpdates: clause.AssignmentColumns([]string{"value", "updated_at"}),
	}).Create(&row).Error
	if err != nil {
		schemaHelper.Rollback(tx)
		return err
	}
	return schemaHelper.Commit(tx).Error
}

func (s *PayrollService) DeleteParam(tenantID int64, bookID uint64, year int, key string) error {
	tx := schemaHelper.Start(s.DB, tenantID)
	if err := tx.Unscoped().Where("book_id = ? AND year = ? AND key = ?", bookID, year, strings.ToLower(key)).Delete(&models.PayrollParam{}).Error; err != nil {
		schemaHelper.Rollback(tx)
		return err
	}
	return schemaHelper.Commit(tx).Error
}

func (s *PayrollService) ListBrackets(tenantID int64, bookID uint64, year int) ([]models.TaxBracket, error) {
	tx := schemaHelper.Start(s.DB, tenantID)
	defer schemaHelper.Rollback(tx)
	var list []models.TaxBracket
	err := tx.Where("book_id = ? AND year = ?", bookID, year).Order("from_amount asc").Find(&list).Error
	return list, err
}

// ReplaceBrackets replaces the whole bracket table of a year after validating it (ordered, no overlap).
func (s *PayrollService) ReplaceBrackets(tenantID int64, bookID uint64, year int, rows []models.TaxBracket) error {
	if year < 1300 || year > 1600 {
		return ErrInvalidParam
	}
	engine := make([]TaxBracket, 0, len(rows))
	for _, r := range rows {
		engine = append(engine, bracketFromModel(r))
	}
	sortBrackets(engine)
	if err := validateBrackets(engine); err != nil {
		return err
	}
	tx := schemaHelper.Start(s.DB, tenantID)
	if err := tx.Unscoped().Where("book_id = ? AND year = ?", bookID, year).Delete(&models.TaxBracket{}).Error; err != nil {
		schemaHelper.Rollback(tx)
		return err
	}
	for i := range rows {
		rows[i].ID, rows[i].Year, rows[i].BookId = 0, year, bookID
		if err := tx.Create(&rows[i]).Error; err != nil {
			schemaHelper.Rollback(tx)
			return err
		}
	}
	return schemaHelper.Commit(tx).Error
}

// ---- pay items ------------------------------------------------------------------------------

func (s *PayrollService) ListItems(tenantID int64, bookID uint64) ([]models.PayItem, error) {
	tx := schemaHelper.Start(s.DB, tenantID)
	defer schemaHelper.Rollback(tx)
	var list []models.PayItem
	err := tx.Where("book_id = ?", bookID).Order("sort_order asc, id asc").Find(&list).Error
	return list, err
}

// SaveItem creates or updates a pay item. The formula is parsed now, so a syntax error is reported when it is
// saved and never in the middle of a payroll run.
func (s *PayrollService) SaveItem(tenantID int64, bookID uint64, item *models.PayItem) error {
	item.Code, item.Title = strings.ToLower(strings.TrimSpace(item.Code)), strings.TrimSpace(item.Title)
	if !payItemCode.MatchString(item.Code) || reservedVariables[item.Code] || item.Title == "" ||
		(item.Kind != PayBenefit && item.Kind != PayDeduction) {
		return ErrInvalidPayItem
	}
	if _, err := ParseFormula(item.Formula); err != nil {
		return ErrInvalidPayItem
	}
	item.BookId = bookID
	tx := schemaHelper.Start(s.DB, tenantID)
	var same int64
	if err := tx.Model(&models.PayItem{}).Where("book_id = ? AND code = ? AND id <> ?", bookID, item.Code, item.ID).Count(&same).Error; err != nil {
		schemaHelper.Rollback(tx)
		return err
	}
	if same > 0 {
		schemaHelper.Rollback(tx)
		return ErrInvalidPayItem
	}
	if err := tx.Save(item).Error; err != nil {
		schemaHelper.Rollback(tx)
		return err
	}
	return schemaHelper.Commit(tx).Error
}

func (s *PayrollService) DeleteItem(tenantID int64, bookID, id uint64) error {
	tx := schemaHelper.Start(s.DB, tenantID)
	res := tx.Where("id = ? AND book_id = ?", id, bookID).Delete(&models.PayItem{})
	if res.Error != nil || res.RowsAffected == 0 {
		schemaHelper.Rollback(tx)
		if res.Error == nil {
			return gorm.ErrRecordNotFound
		}
		return res.Error
	}
	return schemaHelper.Commit(tx).Error
}

// ---- employees and contracts ----------------------------------------------------------------

func (s *PayrollService) ListEmployees(tenantID int64, bookID uint64, status string) ([]models.Employee, error) {
	tx := schemaHelper.Start(s.DB, tenantID)
	defer schemaHelper.Rollback(tx)
	query := tx.Where("book_id = ?", bookID)
	if status != "" {
		query = query.Where("status = ?", status)
	}
	var list []models.Employee
	err := query.Order("code asc").Limit(2000).Find(&list).Error
	return list, err
}

func (s *PayrollService) SaveEmployee(tenantID int64, bookID uint64, e *models.Employee) error {
	e.Code, e.LastName = strings.TrimSpace(e.Code), strings.TrimSpace(e.LastName)
	if e.Code == "" || e.LastName == "" || e.Children < 0 ||
		(e.HireDate != nil && e.TerminationDate != nil && e.TerminationDate.Before(*e.HireDate)) {
		return ErrInvalidEmployee
	}
	if e.Status == "" {
		e.Status = "active"
	}
	if e.Status != "active" && e.Status != "terminated" {
		return ErrInvalidEmployee
	}
	e.BookId = bookID
	tx := schemaHelper.Start(s.DB, tenantID)
	var same int64
	if err := tx.Model(&models.Employee{}).Where("book_id = ? AND code = ? AND id <> ?", bookID, e.Code, e.ID).Count(&same).Error; err != nil {
		schemaHelper.Rollback(tx)
		return err
	}
	if same > 0 {
		schemaHelper.Rollback(tx)
		return ErrEmployeeCode
	}
	if err := tx.Save(e).Error; err != nil {
		schemaHelper.Rollback(tx)
		return err
	}
	return schemaHelper.Commit(tx).Error
}

func (s *PayrollService) DeleteEmployee(tenantID int64, bookID, id uint64) error {
	tx := schemaHelper.Start(s.DB, tenantID)
	var slips int64
	if err := tx.Model(&models.Payslip{}).Where("employee_id = ? AND book_id = ?", id, bookID).Count(&slips).Error; err != nil {
		schemaHelper.Rollback(tx)
		return err
	}
	if slips > 0 {
		schemaHelper.Rollback(tx)
		return ErrEmployeeHasPay
	}
	res := tx.Where("id = ? AND book_id = ?", id, bookID).Delete(&models.Employee{})
	if res.Error != nil || res.RowsAffected == 0 {
		schemaHelper.Rollback(tx)
		if res.Error == nil {
			return gorm.ErrRecordNotFound
		}
		return res.Error
	}
	return schemaHelper.Commit(tx).Error
}

func (s *PayrollService) ListContracts(tenantID int64, bookID, employeeID uint64) ([]models.EmploymentContract, error) {
	tx := schemaHelper.Start(s.DB, tenantID)
	defer schemaHelper.Rollback(tx)
	var list []models.EmploymentContract
	err := tx.Where("book_id = ? AND employee_id = ?", bookID, employeeID).Order("valid_from desc").Find(&list).Error
	return list, err
}

// dateRangesOverlap treats a nil end as "no end". Ranges are inclusive.
func dateRangesOverlap(aFrom time.Time, aTo *time.Time, bFrom time.Time, bTo *time.Time) bool {
	aEndsBeforeB := aTo != nil && dateOnly(*aTo).Before(dateOnly(bFrom))
	bEndsBeforeA := bTo != nil && dateOnly(*bTo).Before(dateOnly(aFrom))
	return !aEndsBeforeB && !bEndsBeforeA
}

// SaveContract stores a pay decree. Decrees of one employee must not overlap, so the salary of a month is never ambiguous.
func (s *PayrollService) SaveContract(tenantID int64, bookID uint64, c *models.EmploymentContract) error {
	if c.EmployeeId == 0 || !validAmount(c.BaseSalary) || c.ValidFrom == nil || (c.ValidTo != nil && c.ValidTo.Before(*c.ValidFrom)) {
		return ErrInvalidContract
	}
	c.BookId = bookID
	tx := schemaHelper.Start(s.DB, tenantID)
	var employees int64
	if err := tx.Model(&models.Employee{}).Where("id = ? AND book_id = ?", c.EmployeeId, bookID).Count(&employees).Error; err != nil || employees == 0 {
		schemaHelper.Rollback(tx)
		if err == nil {
			err = gorm.ErrRecordNotFound
		}
		return err
	}
	var others []models.EmploymentContract
	if err := tx.Where("book_id = ? AND employee_id = ? AND id <> ?", bookID, c.EmployeeId, c.ID).Find(&others).Error; err != nil {
		schemaHelper.Rollback(tx)
		return err
	}
	for _, o := range others {
		if o.ValidFrom != nil && dateRangesOverlap(*c.ValidFrom, c.ValidTo, *o.ValidFrom, o.ValidTo) {
			schemaHelper.Rollback(tx)
			return ErrInvalidContract
		}
	}
	if err := tx.Save(c).Error; err != nil {
		schemaHelper.Rollback(tx)
		return err
	}
	return schemaHelper.Commit(tx).Error
}

func (s *PayrollService) DeleteContract(tenantID int64, bookID, id uint64) error {
	tx := schemaHelper.Start(s.DB, tenantID)
	var c models.EmploymentContract
	if err := tx.Where("book_id = ?", bookID).First(&c, id).Error; err != nil {
		schemaHelper.Rollback(tx)
		return err
	}
	var slips int64
	if err := tx.Model(&models.Payslip{}).Where("employee_id = ? AND book_id = ?", c.EmployeeId, bookID).Count(&slips).Error; err != nil {
		schemaHelper.Rollback(tx)
		return err
	}
	if slips > 0 {
		schemaHelper.Rollback(tx)
		return ErrEmployeeHasPay // the salary history depends on it
	}
	if err := tx.Delete(&c).Error; err != nil {
		schemaHelper.Rollback(tx)
		return err
	}
	return schemaHelper.Commit(tx).Error
}

// ---- attendance and bonuses -----------------------------------------------------------------

func (s *PayrollService) ListAttendance(tenantID int64, bookID uint64, year, month int, employeeID uint64) ([]models.AttendanceRecord, error) {
	if !validYearMonth(year, month) {
		return nil, ErrInvalidPeriod
	}
	period := PeriodOf(year, month)
	tx := schemaHelper.Start(s.DB, tenantID)
	defer schemaHelper.Rollback(tx)
	query := tx.Where("book_id = ? AND date >= ? AND date < ?", bookID, period.Start, period.End.AddDate(0, 0, 1))
	if employeeID != 0 {
		query = query.Where("employee_id = ?", employeeID)
	}
	var list []models.AttendanceRecord
	err := query.Order("employee_id asc, date asc").Limit(10000).Find(&list).Error
	return list, err
}

// UpsertAttendance saves the day records of a month (one per employee and day) unless the month is locked.
func (s *PayrollService) UpsertAttendance(tenantID int64, bookID uint64, year, month int, records []models.AttendanceRecord) error {
	if !validYearMonth(year, month) || len(records) == 0 || len(records) > 10000 {
		return ErrInvalidPeriod
	}
	period := PeriodOf(year, month)
	valid := map[string]bool{DayPresent: true, DayAbsent: true, DayLeavePaid: true, DayLeaveUnpaid: true, DayMission: true, DayHoliday: true}
	for _, r := range records {
		d := dateOnly(r.Date)
		if r.EmployeeId == 0 || !valid[r.Status] || r.OvertimeHours < 0 || d.Before(period.Start) || d.After(period.End) {
			return ErrAttendanceInvalid
		}
	}
	tx := schemaHelper.Start(s.DB, tenantID)
	if err := ensureMonthOpen(tx, bookID, year, month); err != nil {
		schemaHelper.Rollback(tx)
		return err
	}
	for i := range records {
		records[i].ID, records[i].BookId, records[i].Date = 0, bookID, dateOnly(records[i].Date)
		err := tx.Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "employee_id"}, {Name: "date"}},
			DoUpdates: clause.AssignmentColumns([]string{"status", "overtime_hours", "note", "updated_at"}),
		}).Create(&records[i]).Error
		if err != nil {
			schemaHelper.Rollback(tx)
			return err
		}
	}
	return schemaHelper.Commit(tx).Error
}

func (s *PayrollService) ListBonuses(tenantID int64, bookID uint64, year, month int) ([]models.BonusPenalty, error) {
	tx := schemaHelper.Start(s.DB, tenantID)
	defer schemaHelper.Rollback(tx)
	var list []models.BonusPenalty
	err := tx.Where("book_id = ? AND year = ? AND month = ?", bookID, year, month).Order("employee_id asc, id asc").Find(&list).Error
	return list, err
}

func (s *PayrollService) SaveBonus(tenantID int64, bookID uint64, b *models.BonusPenalty) error {
	if b.EmployeeId == 0 || !validYearMonth(b.Year, b.Month) || (b.Kind != LineBonus && b.Kind != LinePenalty) || !validAmount(b.Amount) {
		return ErrInvalidBonus
	}
	b.BookId = bookID
	tx := schemaHelper.Start(s.DB, tenantID)
	if err := ensureMonthOpen(tx, bookID, b.Year, b.Month); err != nil {
		schemaHelper.Rollback(tx)
		return err
	}
	if b.ID != 0 { // an edit must not move a record out of a locked month either
		var old models.BonusPenalty
		if err := tx.Where("book_id = ?", bookID).First(&old, b.ID).Error; err != nil {
			schemaHelper.Rollback(tx)
			return err
		}
		if err := ensureMonthOpen(tx, bookID, old.Year, old.Month); err != nil {
			schemaHelper.Rollback(tx)
			return err
		}
	}
	if err := tx.Save(b).Error; err != nil {
		schemaHelper.Rollback(tx)
		return err
	}
	return schemaHelper.Commit(tx).Error
}

func (s *PayrollService) DeleteBonus(tenantID int64, bookID, id uint64) error {
	tx := schemaHelper.Start(s.DB, tenantID)
	var b models.BonusPenalty
	if err := tx.Where("book_id = ?", bookID).First(&b, id).Error; err != nil {
		schemaHelper.Rollback(tx)
		return err
	}
	if err := ensureMonthOpen(tx, bookID, b.Year, b.Month); err != nil {
		schemaHelper.Rollback(tx)
		return err
	}
	if err := tx.Delete(&b).Error; err != nil {
		schemaHelper.Rollback(tx)
		return err
	}
	return schemaHelper.Commit(tx).Error
}

// ---- small conversions ----------------------------------------------------------------------

func sortBrackets(b []TaxBracket) {
	for i := 1; i < len(b); i++ {
		for j := i; j > 0 && b[j].From.LessThan(b[j-1].From); j-- {
			b[j], b[j-1] = b[j-1], b[j]
		}
	}
}
