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

// AccountingOpsController exposes period locks, reconciliation and journal finalization.
type AccountingOpsController struct {
	locks *services.PeriodLockService
	recon *services.ReconciliationService
}

func (c *AccountingOpsController) Initialize(locks, recon, journalOps *echo.Group, db *gorm.DB) {
	c.locks = services.NewPeriodLockService(db)
	c.recon = services.NewReconciliationService(db)
	locks.GET("", c.getLock)
	locks.PUT("", c.setLock)
	locks.DELETE("", c.removeLock)
	recon.POST("/run", c.runRecon)
	recon.GET("/issues", c.issues)
	recon.POST("/issues/:id/ignore", c.ignoreIssue)
	journalOps.POST("/finalize", c.finalize)
}

type periodLockRequest struct {
	LockedUntil *time.Time `json:"locked_until"`
	Reason      string     `json:"reason"`
}

type finalizeRequest struct {
	Until   time.Time `json:"until"`
	Confirm bool      `json:"confirm"`
}

func opsAccountingContext(ctx echo.Context) (int64, uint64, error) {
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

func accountingOpsError(ctx echo.Context, err error) error {
	switch {
	case errors.Is(err, services.ErrInvalidLockDate), errors.Is(err, services.ErrFinalizeNeedsConfirm):
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	case errors.Is(err, gorm.ErrRecordNotFound):
		return ctx.JSON(http.StatusNotFound, map[string]string{"error": err.Error()})
	}
	return ctx.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
}

// @Summary Get the period lock of the active book
// @Tags Accounting
// @Produce json
// @Param X-TenantID header int true "Tenant ID"
// @Success 200 {object} models.PeriodLock
// @Router /period-locks [get]
// @Security OAuth2Password
func (c *AccountingOpsController) getLock(ctx echo.Context) error {
	tenantID, bookID, err := opsAccountingContext(ctx)
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}
	lock, err := c.locks.Get(tenantID, bookID)
	if err != nil {
		return accountingOpsError(ctx, err)
	}
	return ctx.JSON(http.StatusOK, lock) // null when the book has no lock
}

// @Summary Lock the period up to a date (journals on or before it become read-only)
// @Tags Accounting
// @Accept json
// @Produce json
// @Param X-TenantID header int true "Tenant ID"
// @Param request body map[string]interface{} true "Lock date and reason"
// @Success 200 {object} models.PeriodLock
// @Router /period-locks [put]
// @Security OAuth2Password
func (c *AccountingOpsController) setLock(ctx echo.Context) error {
	tenantID, bookID, err := opsAccountingContext(ctx)
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}
	var request periodLockRequest
	if err := ctx.Bind(&request); err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request"})
	}
	lock, err := c.locks.Set(tenantID, bookID, request.LockedUntil, request.Reason)
	if err != nil {
		return accountingOpsError(ctx, err)
	}
	return ctx.JSON(http.StatusOK, lock)
}

// @Summary Remove the period lock
// @Tags Accounting
// @Param X-TenantID header int true "Tenant ID"
// @Success 204
// @Router /period-locks [delete]
// @Security OAuth2Password
func (c *AccountingOpsController) removeLock(ctx echo.Context) error {
	tenantID, bookID, err := opsAccountingContext(ctx)
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}
	if err := c.locks.Remove(tenantID, bookID); err != nil {
		return accountingOpsError(ctx, err)
	}
	return ctx.NoContent(http.StatusNoContent)
}

// @Summary Run the reconciliation rules on the active book (report only, nothing is changed)
// @Tags Accounting
// @Produce json
// @Param X-TenantID header int true "Tenant ID"
// @Success 200 {object} models.ReconciliationRun
// @Router /reconciliation/run [post]
// @Security OAuth2Password
func (c *AccountingOpsController) runRecon(ctx echo.Context) error {
	tenantID, bookID, err := opsAccountingContext(ctx)
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}
	run, err := c.recon.Run(tenantID, bookID)
	if err != nil {
		return accountingOpsError(ctx, err)
	}
	return ctx.JSON(http.StatusOK, run)
}

// @Summary List reconciliation issues (latest run by default)
// @Tags Accounting
// @Produce json
// @Param X-TenantID header int true "Tenant ID"
// @Param run_id query int false "Run ID"
// @Param only_open query bool false "Only open issues"
// @Success 200 {array} models.ReconciliationIssue
// @Router /reconciliation/issues [get]
// @Security OAuth2Password
func (c *AccountingOpsController) issues(ctx echo.Context) error {
	tenantID, bookID, err := opsAccountingContext(ctx)
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}
	runID, _ := strconv.ParseUint(ctx.QueryParam("run_id"), 10, 64)
	onlyOpen, _ := strconv.ParseBool(ctx.QueryParam("only_open"))
	issues, err := c.recon.Issues(tenantID, bookID, runID, onlyOpen)
	if err != nil {
		return accountingOpsError(ctx, err)
	}
	return ctx.JSON(http.StatusOK, issues)
}

// @Summary Mark a reconciliation issue as acknowledged
// @Tags Accounting
// @Param X-TenantID header int true "Tenant ID"
// @Param id path int true "Issue ID"
// @Success 204
// @Router /reconciliation/issues/{id}/ignore [post]
// @Security OAuth2Password
func (c *AccountingOpsController) ignoreIssue(ctx echo.Context) error {
	tenantID, bookID, err := opsAccountingContext(ctx)
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}
	id, err := strconv.ParseUint(ctx.Param("id"), 10, 64)
	if err != nil || id == 0 {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": "invalid id"})
	}
	if err := c.recon.Ignore(tenantID, bookID, id); err != nil {
		return accountingOpsError(ctx, err)
	}
	return ctx.NoContent(http.StatusNoContent)
}

// @Summary Make accepted/pending journals up to a date permanent (without confirm=true it only counts them)
// @Tags Accounting
// @Accept json
// @Produce json
// @Param X-TenantID header int true "Tenant ID"
// @Param request body map[string]interface{} true "Date and confirmation"
// @Success 200 {object} map[string]int64
// @Router /journal-ops/finalize [post]
// @Security OAuth2Password
func (c *AccountingOpsController) finalize(ctx echo.Context) error {
	tenantID, bookID, err := opsAccountingContext(ctx)
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}
	var request finalizeRequest
	if err := ctx.Bind(&request); err != nil || request.Until.IsZero() {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request"})
	}
	count, err := c.locks.FinalizeJournals(tenantID, bookID, request.Until, request.Confirm)
	if errors.Is(err, services.ErrFinalizeNeedsConfirm) {
		// dry run: report how many journals would become permanent
		return ctx.JSON(http.StatusOK, map[string]interface{}{"count": count, "confirm_required": true})
	}
	if err != nil {
		return accountingOpsError(ctx, err)
	}
	return ctx.JSON(http.StatusOK, map[string]interface{}{"count": count, "confirm_required": false})
}
