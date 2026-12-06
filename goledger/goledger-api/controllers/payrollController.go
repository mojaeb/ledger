package controllers

import (
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/labstack/echo/v4"
	"goledger/goledger-core/models"
	"goledger/goledger-core/services"
	"goledger/utils"
	"gorm.io/gorm"
)

// PayrollController serves the payroll configuration, employees, attendance, payroll runs and payslips.
type PayrollController struct {
	service *services.PayrollService
}

// PayrollRouters are the route groups of the payroll module.
type PayrollRouters struct {
	Params, Brackets, Items, Employees, Contracts, Attendance, Bonuses, Runs, Payslips, Reports *echo.Group
}

func (c *PayrollController) Initialize(r PayrollRouters, db *gorm.DB) {
	c.service = services.NewPayrollService(db)
	r.Params.GET("", c.listParams)
	r.Params.PUT("/:key", c.setParam)
	r.Params.DELETE("/:key", c.deleteParam)
	r.Brackets.GET("", c.listBrackets)
	r.Brackets.PUT("", c.replaceBrackets)
	r.Items.GET("", c.listItems)
	r.Items.POST("", c.saveItem)
	r.Items.PUT("/:id", c.saveItem)
	r.Items.DELETE("/:id", c.deleteItem)
	r.Employees.GET("", c.listEmployees)
	r.Employees.POST("", c.saveEmployee)
	r.Employees.PUT("/:id", c.saveEmployee)
	r.Employees.DELETE("/:id", c.deleteEmployee)
	r.Employees.GET("/:id/contracts", c.listContracts)
	r.Contracts.POST("", c.saveContract)
	r.Contracts.PUT("/:id", c.saveContract)
	r.Contracts.DELETE("/:id", c.deleteContract)
	r.Attendance.GET("", c.listAttendance)
	r.Attendance.PUT("", c.upsertAttendance)
	r.Bonuses.GET("", c.listBonuses)
	r.Bonuses.POST("", c.saveBonus)
	r.Bonuses.PUT("/:id", c.saveBonus)
	r.Bonuses.DELETE("/:id", c.deleteBonus)
	r.Runs.GET("", c.listRuns)
	r.Runs.POST("", c.calculate)
	r.Runs.GET("/:id", c.getRun)
	r.Runs.POST("/:id/lock", c.lockRun)
	r.Runs.POST("/:id/pay", c.payRun)
	r.Payslips.GET("/:id", c.payslip)
	r.Reports.GET("/insurance-list", c.insuranceList)
}

func payrollContext(ctx echo.Context) (int64, uint64, error) {
	tenantID, err := utils.ConvertInterfaceToInt(ctx.Get(tenantIdHeader))
	if err != nil {
		return 0, 0, errors.New("invalid tenant")
	}
	book, ok := ctx.Get("book").(*models.Book)
	if !ok || book == nil || book.ID == 0 {
		return 0, 0, errors.New("invalid book")
	}
	return tenantID, book.ID, nil
}

func payrollError(ctx echo.Context, err error) error {
	switch {
	case errors.Is(err, gorm.ErrRecordNotFound):
		return ctx.JSON(http.StatusNotFound, map[string]string{"error": err.Error()})
	case errors.Is(err, services.ErrPayrollLocked), errors.Is(err, services.ErrPayrollRunState), errors.Is(err, services.ErrVersionConflict),
		errors.Is(err, services.ErrEmployeeHasPay), errors.Is(err, services.ErrEmployeeCode):
		return ctx.JSON(http.StatusConflict, map[string]string{"error": err.Error()})
	case errors.Is(err, services.ErrNoPayrollRun):
		return ctx.JSON(http.StatusNotFound, map[string]string{"error": err.Error()})
	case errors.Is(err, services.ErrInvalidEmployee), errors.Is(err, services.ErrInvalidContract), errors.Is(err, services.ErrInvalidPayItem),
		errors.Is(err, services.ErrInvalidParam), errors.Is(err, services.ErrInvalidBonus), errors.Is(err, services.ErrInvalidBrackets),
		errors.Is(err, services.ErrInvalidPeriod), errors.Is(err, services.ErrAttendanceInvalid), errors.Is(err, services.ErrAttendanceIncomplete),
		errors.Is(err, services.ErrNoContract), errors.Is(err, services.ErrPayrollParamMissing), errors.Is(err, services.ErrInvalidPayslipInput),
		errors.Is(err, services.ErrNegativeNet), errors.Is(err, services.ErrNegativeAmount), errors.Is(err, services.ErrMissingAccountSetup),
		errors.Is(err, services.ErrFormulaSyntax), errors.Is(err, services.ErrFormulaVariable), errors.Is(err, services.ErrFormulaFunction),
		errors.Is(err, services.ErrFormulaDivZero), errors.Is(err, services.ErrFormulaLimit):
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}
	return ctx.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
}

func payrollID(ctx echo.Context) (uint64, bool) {
	id, err := strconv.ParseUint(ctx.Param("id"), 10, 64)
	if err != nil || id == 0 {
		_ = ctx.JSON(http.StatusBadRequest, map[string]string{"error": "invalid id"})
		return 0, false
	}
	return id, true
}

func intParam(ctx echo.Context, name string) int {
	v, _ := strconv.Atoi(ctx.QueryParam(name))
	return v
}

// bindAndContext reads the tenant/book and binds the body; it answers 400 itself and returns false on failure.
func bindAndContext(ctx echo.Context, body interface{}) (int64, uint64, bool) {
	tenantID, bookID, err := payrollContext(ctx)
	if err != nil {
		_ = ctx.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
		return 0, 0, false
	}
	if body != nil {
		if err := ctx.Bind(body); err != nil {
			_ = ctx.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request"})
			return 0, 0, false
		}
	}
	return tenantID, bookID, true
}

// @Summary Yearly payroll parameters (rates, ceilings, ...); no legal value is built into the program
// @Tags Payroll
// @Produce json
// @Param X-TenantID header int true "Tenant ID"
// @Param year query int true "Jalali year"
// @Success 200 {array} models.PayrollParam
// @Router /payroll-params [get]
// @Security OAuth2Password
func (c *PayrollController) listParams(ctx echo.Context) error {
	tenantID, bookID, ok := bindAndContext(ctx, nil)
	if !ok {
		return nil
	}
	list, err := c.service.ListParams(tenantID, bookID, intParam(ctx, "year"))
	if err != nil {
		return payrollError(ctx, err)
	}
	return ctx.JSON(http.StatusOK, list)
}

// @Summary Set a yearly parameter (wage_divisor, daily_hours, overtime_rate, insurance_ceiling, employee_insurance_rate, employer_insurance_rate, tax_monthly_exemption, holidays_paid, unrecorded_as_present)
// @Tags Payroll
// @Accept json
// @Param X-TenantID header int true "Tenant ID"
// @Param key path string true "Parameter key"
// @Param request body map[string]interface{} true "year and value"
// @Success 204
// @Router /payroll-params/{key} [put]
// @Security OAuth2Password
func (c *PayrollController) setParam(ctx echo.Context) error {
	var body struct {
		Year  int     `json:"year"`
		Value float64 `json:"value"`
	}
	tenantID, bookID, ok := bindAndContext(ctx, &body)
	if !ok {
		return nil
	}
	if err := c.service.SetParam(tenantID, bookID, body.Year, ctx.Param("key"), body.Value); err != nil {
		return payrollError(ctx, err)
	}
	return ctx.NoContent(http.StatusNoContent)
}

// @Summary Delete a yearly parameter
// @Tags Payroll
// @Param X-TenantID header int true "Tenant ID"
// @Param key path string true "Parameter key"
// @Param year query int true "Jalali year"
// @Success 204
// @Router /payroll-params/{key} [delete]
// @Security OAuth2Password
func (c *PayrollController) deleteParam(ctx echo.Context) error {
	tenantID, bookID, ok := bindAndContext(ctx, nil)
	if !ok {
		return nil
	}
	if err := c.service.DeleteParam(tenantID, bookID, intParam(ctx, "year"), ctx.Param("key")); err != nil {
		return payrollError(ctx, err)
	}
	return ctx.NoContent(http.StatusNoContent)
}

// @Summary Monthly progressive tax brackets of a year
// @Tags Payroll
// @Produce json
// @Param X-TenantID header int true "Tenant ID"
// @Param year query int true "Jalali year"
// @Success 200 {array} models.TaxBracket
// @Router /tax-brackets [get]
// @Security OAuth2Password
func (c *PayrollController) listBrackets(ctx echo.Context) error {
	tenantID, bookID, ok := bindAndContext(ctx, nil)
	if !ok {
		return nil
	}
	list, err := c.service.ListBrackets(tenantID, bookID, intParam(ctx, "year"))
	if err != nil {
		return payrollError(ctx, err)
	}
	return ctx.JSON(http.StatusOK, list)
}

// @Summary Replace the whole bracket table of a year (validated: ordered, no overlap)
// @Tags Payroll
// @Accept json
// @Param X-TenantID header int true "Tenant ID"
// @Param request body map[string]interface{} true "year and brackets [{from_amount,to_amount,rate_percent}]"
// @Success 204
// @Router /tax-brackets [put]
// @Security OAuth2Password
func (c *PayrollController) replaceBrackets(ctx echo.Context) error {
	var body struct {
		Year     int                  `json:"year"`
		Brackets []models.TaxBracket `json:"brackets"`
	}
	tenantID, bookID, ok := bindAndContext(ctx, &body)
	if !ok {
		return nil
	}
	if err := c.service.ReplaceBrackets(tenantID, bookID, body.Year, body.Brackets); err != nil {
		return payrollError(ctx, err)
	}
	return ctx.NoContent(http.StatusNoContent)
}

// @Summary Pay items (benefits and deductions with formulas)
// @Tags Payroll
// @Produce json
// @Param X-TenantID header int true "Tenant ID"
// @Success 200 {array} models.PayItem
// @Router /pay-items [get]
// @Security OAuth2Password
func (c *PayrollController) listItems(ctx echo.Context) error {
	tenantID, bookID, ok := bindAndContext(ctx, nil)
	if !ok {
		return nil
	}
	list, err := c.service.ListItems(tenantID, bookID)
	if err != nil {
		return payrollError(ctx, err)
	}
	return ctx.JSON(http.StatusOK, list)
}

// @Summary Create or update a pay item; the formula is validated when saved
// @Tags Payroll
// @Accept json
// @Produce json
// @Param X-TenantID header int true "Tenant ID"
// @Param item body models.PayItem true "Pay item"
// @Success 200 {object} models.PayItem
// @Router /pay-items [post]
// @Security OAuth2Password
func (c *PayrollController) saveItem(ctx echo.Context) error {
	var item models.PayItem
	tenantID, bookID, ok := bindAndContext(ctx, &item)
	if !ok {
		return nil
	}
	item.ID = optionalID(ctx)
	if err := c.service.SaveItem(tenantID, bookID, &item); err != nil {
		return payrollError(ctx, err)
	}
	return ctx.JSON(http.StatusOK, item)
}

// @Summary Delete a pay item
// @Tags Payroll
// @Param X-TenantID header int true "Tenant ID"
// @Param id path int true "Pay item ID"
// @Success 204
// @Router /pay-items/{id} [delete]
// @Security OAuth2Password
func (c *PayrollController) deleteItem(ctx echo.Context) error {
	tenantID, bookID, ok := bindAndContext(ctx, nil)
	if !ok {
		return nil
	}
	id, ok := payrollID(ctx)
	if !ok {
		return nil
	}
	if err := c.service.DeleteItem(tenantID, bookID, id); err != nil {
		return payrollError(ctx, err)
	}
	return ctx.NoContent(http.StatusNoContent)
}

// @Summary Employees
// @Tags Payroll
// @Produce json
// @Param X-TenantID header int true "Tenant ID"
// @Param status query string false "active or terminated"
// @Success 200 {array} models.Employee
// @Router /employees [get]
// @Security OAuth2Password
func (c *PayrollController) listEmployees(ctx echo.Context) error {
	tenantID, bookID, ok := bindAndContext(ctx, nil)
	if !ok {
		return nil
	}
	list, err := c.service.ListEmployees(tenantID, bookID, ctx.QueryParam("status"))
	if err != nil {
		return payrollError(ctx, err)
	}
	return ctx.JSON(http.StatusOK, list)
}

// @Summary Create or update an employee
// @Tags Payroll
// @Accept json
// @Produce json
// @Param X-TenantID header int true "Tenant ID"
// @Param employee body models.Employee true "Employee"
// @Success 200 {object} models.Employee
// @Router /employees [post]
// @Security OAuth2Password
func (c *PayrollController) saveEmployee(ctx echo.Context) error {
	var employee models.Employee
	tenantID, bookID, ok := bindAndContext(ctx, &employee)
	if !ok {
		return nil
	}
	employee.ID = optionalID(ctx)
	if err := c.service.SaveEmployee(tenantID, bookID, &employee); err != nil {
		return payrollError(ctx, err)
	}
	return ctx.JSON(http.StatusOK, employee)
}

// @Summary Delete an employee without payslips
// @Tags Payroll
// @Param X-TenantID header int true "Tenant ID"
// @Param id path int true "Employee ID"
// @Success 204
// @Router /employees/{id} [delete]
// @Security OAuth2Password
func (c *PayrollController) deleteEmployee(ctx echo.Context) error {
	tenantID, bookID, ok := bindAndContext(ctx, nil)
	if !ok {
		return nil
	}
	id, ok := payrollID(ctx)
	if !ok {
		return nil
	}
	if err := c.service.DeleteEmployee(tenantID, bookID, id); err != nil {
		return payrollError(ctx, err)
	}
	return ctx.NoContent(http.StatusNoContent)
}

// @Summary Pay decrees of an employee
// @Tags Payroll
// @Produce json
// @Param X-TenantID header int true "Tenant ID"
// @Param id path int true "Employee ID"
// @Success 200 {array} models.EmploymentContract
// @Router /employees/{id}/contracts [get]
// @Security OAuth2Password
func (c *PayrollController) listContracts(ctx echo.Context) error {
	tenantID, bookID, ok := bindAndContext(ctx, nil)
	if !ok {
		return nil
	}
	id, ok := payrollID(ctx)
	if !ok {
		return nil
	}
	list, err := c.service.ListContracts(tenantID, bookID, id)
	if err != nil {
		return payrollError(ctx, err)
	}
	return ctx.JSON(http.StatusOK, list)
}

// @Summary Create or update a pay decree (decrees of one employee must not overlap)
// @Tags Payroll
// @Accept json
// @Produce json
// @Param X-TenantID header int true "Tenant ID"
// @Param contract body models.EmploymentContract true "Contract"
// @Success 200 {object} models.EmploymentContract
// @Router /employment-contracts [post]
// @Security OAuth2Password
func (c *PayrollController) saveContract(ctx echo.Context) error {
	var contract models.EmploymentContract
	tenantID, bookID, ok := bindAndContext(ctx, &contract)
	if !ok {
		return nil
	}
	contract.ID = optionalID(ctx)
	if err := c.service.SaveContract(tenantID, bookID, &contract); err != nil {
		return payrollError(ctx, err)
	}
	return ctx.JSON(http.StatusOK, contract)
}

// @Summary Delete a pay decree of an employee without payslips
// @Tags Payroll
// @Param X-TenantID header int true "Tenant ID"
// @Param id path int true "Contract ID"
// @Success 204
// @Router /employment-contracts/{id} [delete]
// @Security OAuth2Password
func (c *PayrollController) deleteContract(ctx echo.Context) error {
	tenantID, bookID, ok := bindAndContext(ctx, nil)
	if !ok {
		return nil
	}
	id, ok := payrollID(ctx)
	if !ok {
		return nil
	}
	if err := c.service.DeleteContract(tenantID, bookID, id); err != nil {
		return payrollError(ctx, err)
	}
	return ctx.NoContent(http.StatusNoContent)
}

// @Summary Attendance records of a Jalali month
// @Tags Payroll
// @Produce json
// @Param X-TenantID header int true "Tenant ID"
// @Param year query int true "Jalali year"
// @Param month query int true "Jalali month 1-12"
// @Param employee_id query int false "Only this employee"
// @Success 200 {array} models.AttendanceRecord
// @Router /attendance [get]
// @Security OAuth2Password
func (c *PayrollController) listAttendance(ctx echo.Context) error {
	tenantID, bookID, ok := bindAndContext(ctx, nil)
	if !ok {
		return nil
	}
	employeeID, _ := strconv.ParseUint(ctx.QueryParam("employee_id"), 10, 64)
	list, err := c.service.ListAttendance(tenantID, bookID, intParam(ctx, "year"), intParam(ctx, "month"), employeeID)
	if err != nil {
		return payrollError(ctx, err)
	}
	return ctx.JSON(http.StatusOK, list)
}

// @Summary Save the attendance records of a month (statuses: present, absent, leave_paid, leave_unpaid, mission, holiday)
// @Tags Payroll
// @Accept json
// @Param X-TenantID header int true "Tenant ID"
// @Param request body map[string]interface{} true "year, month and records"
// @Success 204
// @Router /attendance [put]
// @Security OAuth2Password
func (c *PayrollController) upsertAttendance(ctx echo.Context) error {
	var body struct {
		Year    int                       `json:"year"`
		Month   int                       `json:"month"`
		Records []models.AttendanceRecord `json:"records"`
	}
	tenantID, bookID, ok := bindAndContext(ctx, &body)
	if !ok {
		return nil
	}
	if err := c.service.UpsertAttendance(tenantID, bookID, body.Year, body.Month, body.Records); err != nil {
		return payrollError(ctx, err)
	}
	return ctx.NoContent(http.StatusNoContent)
}

// @Summary Bonuses and penalties of a month
// @Tags Payroll
// @Produce json
// @Param X-TenantID header int true "Tenant ID"
// @Param year query int true "Jalali year"
// @Param month query int true "Jalali month"
// @Success 200 {array} models.BonusPenalty
// @Router /bonus-penalties [get]
// @Security OAuth2Password
func (c *PayrollController) listBonuses(ctx echo.Context) error {
	tenantID, bookID, ok := bindAndContext(ctx, nil)
	if !ok {
		return nil
	}
	list, err := c.service.ListBonuses(tenantID, bookID, intParam(ctx, "year"), intParam(ctx, "month"))
	if err != nil {
		return payrollError(ctx, err)
	}
	return ctx.JSON(http.StatusOK, list)
}

// @Summary Create or update a bonus/penalty (not allowed once the month is locked)
// @Tags Payroll
// @Accept json
// @Produce json
// @Param X-TenantID header int true "Tenant ID"
// @Param bonus body models.BonusPenalty true "Bonus or penalty"
// @Success 200 {object} models.BonusPenalty
// @Router /bonus-penalties [post]
// @Security OAuth2Password
func (c *PayrollController) saveBonus(ctx echo.Context) error {
	var bonus models.BonusPenalty
	tenantID, bookID, ok := bindAndContext(ctx, &bonus)
	if !ok {
		return nil
	}
	bonus.ID = optionalID(ctx)
	if err := c.service.SaveBonus(tenantID, bookID, &bonus); err != nil {
		return payrollError(ctx, err)
	}
	return ctx.JSON(http.StatusOK, bonus)
}

// @Summary Delete a bonus/penalty (not allowed once the month is locked)
// @Tags Payroll
// @Param X-TenantID header int true "Tenant ID"
// @Param id path int true "ID"
// @Success 204
// @Router /bonus-penalties/{id} [delete]
// @Security OAuth2Password
func (c *PayrollController) deleteBonus(ctx echo.Context) error {
	tenantID, bookID, ok := bindAndContext(ctx, nil)
	if !ok {
		return nil
	}
	id, ok := payrollID(ctx)
	if !ok {
		return nil
	}
	if err := c.service.DeleteBonus(tenantID, bookID, id); err != nil {
		return payrollError(ctx, err)
	}
	return ctx.NoContent(http.StatusNoContent)
}

// @Summary Payroll runs (one per month)
// @Tags Payroll
// @Produce json
// @Param X-TenantID header int true "Tenant ID"
// @Success 200 {array} models.PayrollRun
// @Router /payroll-runs [get]
// @Security OAuth2Password
func (c *PayrollController) listRuns(ctx echo.Context) error {
	tenantID, bookID, ok := bindAndContext(ctx, nil)
	if !ok {
		return nil
	}
	list, err := c.service.ListRuns(tenantID, bookID)
	if err != nil {
		return payrollError(ctx, err)
	}
	return ctx.JSON(http.StatusOK, list)
}

// @Summary Calculate the payroll of a month (preview=true does not save; a locked month is never recalculated)
// @Tags Payroll
// @Accept json
// @Produce json
// @Param X-TenantID header int true "Tenant ID"
// @Param request body map[string]interface{} true "year, month, preview"
// @Success 200 {object} models.PayrollRun
// @Router /payroll-runs [post]
// @Security OAuth2Password
func (c *PayrollController) calculate(ctx echo.Context) error {
	var body struct {
		Year    int  `json:"year"`
		Month   int  `json:"month"`
		Preview bool `json:"preview"`
	}
	tenantID, bookID, ok := bindAndContext(ctx, &body)
	if !ok {
		return nil
	}
	run, err := c.service.Calculate(tenantID, bookID, body.Year, body.Month, body.Preview)
	if err != nil {
		return payrollError(ctx, err)
	}
	return ctx.JSON(http.StatusOK, run)
}

// @Summary A payroll run with its payslips
// @Tags Payroll
// @Produce json
// @Param X-TenantID header int true "Tenant ID"
// @Param id path int true "Run ID"
// @Success 200 {object} models.PayrollRun
// @Router /payroll-runs/{id} [get]
// @Security OAuth2Password
func (c *PayrollController) getRun(ctx echo.Context) error {
	tenantID, bookID, ok := bindAndContext(ctx, nil)
	if !ok {
		return nil
	}
	id, ok := payrollID(ctx)
	if !ok {
		return nil
	}
	run, err := c.service.GetRun(tenantID, bookID, id)
	if err != nil {
		return payrollError(ctx, err)
	}
	return ctx.JSON(http.StatusOK, run)
}

// @Summary Lock a payroll run: posts the payroll journal; payslips can no longer change
// @Tags Payroll
// @Accept json
// @Produce json
// @Param X-TenantID header int true "Tenant ID"
// @Param id path int true "Run ID"
// @Param request body map[string]interface{} true "version"
// @Success 200 {object} models.PayrollRun
// @Router /payroll-runs/{id}/lock [post]
// @Security OAuth2Password
func (c *PayrollController) lockRun(ctx echo.Context) error {
	var body struct {
		Version int `json:"version"`
	}
	tenantID, bookID, ok := bindAndContext(ctx, &body)
	if !ok {
		return nil
	}
	id, ok := payrollID(ctx)
	if !ok {
		return nil
	}
	run, err := c.service.LockRun(tenantID, bookID, id, body.Version)
	if err != nil {
		return payrollError(ctx, err)
	}
	return ctx.JSON(http.StatusOK, run)
}

// @Summary Pay the net salaries of a locked run from a bank or cash account
// @Tags Payroll
// @Accept json
// @Produce json
// @Param X-TenantID header int true "Tenant ID"
// @Param id path int true "Run ID"
// @Param request body map[string]interface{} true "version, bank_account_code, bank_extra_code, paid_at"
// @Success 200 {object} models.PayrollRun
// @Router /payroll-runs/{id}/pay [post]
// @Security OAuth2Password
func (c *PayrollController) payRun(ctx echo.Context) error {
	var body struct {
		Version         int        `json:"version"`
		BankAccountCode uint64     `json:"bank_account_code"`
		BankExtraCode   uint64     `json:"bank_extra_code"`
		PaidAt          *time.Time `json:"paid_at"`
	}
	tenantID, bookID, ok := bindAndContext(ctx, &body)
	if !ok {
		return nil
	}
	id, ok := payrollID(ctx)
	if !ok {
		return nil
	}
	paidAt := time.Now()
	if body.PaidAt != nil {
		paidAt = *body.PaidAt
	}
	run, err := c.service.PayRun(tenantID, bookID, id, body.Version, body.BankAccountCode, body.BankExtraCode, paidAt)
	if err != nil {
		return payrollError(ctx, err)
	}
	return ctx.JSON(http.StatusOK, run)
}

// @Summary Printable payslip data
// @Tags Payroll
// @Produce json
// @Param X-TenantID header int true "Tenant ID"
// @Param id path int true "Payslip ID"
// @Success 200 {object} services.PayslipPrint
// @Router /payslips/{id} [get]
// @Security OAuth2Password
func (c *PayrollController) payslip(ctx echo.Context) error {
	tenantID, bookID, ok := bindAndContext(ctx, nil)
	if !ok {
		return nil
	}
	id, ok := payrollID(ctx)
	if !ok {
		return nil
	}
	out, err := c.service.Payslip(tenantID, bookID, id)
	if err != nil {
		return payrollError(ctx, err)
	}
	return ctx.JSON(http.StatusOK, out)
}

// @Summary Monthly insurance list (data; the official file format is not produced)
// @Tags Reports
// @Produce json
// @Param X-TenantID header int true "Tenant ID"
// @Param year query int true "Jalali year"
// @Param month query int true "Jalali month"
// @Success 200 {object} services.InsuranceList
// @Router /reports/insurance-list [get]
// @Security OAuth2Password
func (c *PayrollController) insuranceList(ctx echo.Context) error {
	tenantID, bookID, ok := bindAndContext(ctx, nil)
	if !ok {
		return nil
	}
	list, err := c.service.InsuranceList(tenantID, bookID, intParam(ctx, "year"), intParam(ctx, "month"))
	if err != nil {
		return payrollError(ctx, err)
	}
	return ctx.JSON(http.StatusOK, list)
}
