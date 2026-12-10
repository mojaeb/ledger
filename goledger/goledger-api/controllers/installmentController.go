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

type InstallmentController struct {
	service *services.InstallmentService
}

// Initialize registers /installment-contracts and /installment-items.
func (c *InstallmentController) Initialize(contracts *echo.Group, items *echo.Group, db *gorm.DB) {
	c.service = services.NewInstallmentService(db)
	contracts.GET("", c.list)
	contracts.POST("", c.create)
	contracts.POST("/preview", c.preview)
	contracts.GET("/:id", c.get)
	contracts.DELETE("/:id", c.remove)
	items.GET("/overdue", c.overdue)
	items.POST("/:id/pay", c.pay)
}

type installmentPayRequest struct {
	PaymentID uint64     `json:"payment_id"`
	Amount    float64    `json:"amount"`
	PaidAt    *time.Time `json:"paid_at"`
}

func installmentContext(ctx echo.Context) (int64, uint64, error) {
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

func installmentError(ctx echo.Context, err error) error {
	switch {
	case errors.Is(err, gorm.ErrRecordNotFound):
		return ctx.JSON(http.StatusNotFound, map[string]string{"error": err.Error()})
	case errors.Is(err, services.ErrContractHasPayments), errors.Is(err, services.ErrContractNotActive):
		return ctx.JSON(http.StatusConflict, map[string]string{"error": err.Error()})
	case errors.Is(err, services.ErrInvalidInstallmentPlan), errors.Is(err, services.ErrInvalidInstallmentContract),
		errors.Is(err, services.ErrInstallmentPaymentInvalid), errors.Is(err, services.ErrInstallmentExceedsItem),
		errors.Is(err, services.ErrInstallmentExceedsAll), errors.Is(err, services.ErrInstallmentInvalidAmount),
		errors.Is(err, services.ErrMissingAccountSetup):
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}
	return ctx.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
}

// asOfParam reads ?as_of=YYYY-MM-DD (default: now).
func asOfParam(ctx echo.Context) time.Time {
	if raw := ctx.QueryParam("as_of"); raw != "" {
		if t, err := time.Parse("2006-01-02", raw); err == nil {
			return t
		}
	}
	return time.Now()
}

// @Summary List installment contracts
// @Tags Installments
// @Produce json
// @Param X-TenantID header int true "Tenant ID"
// @Param direction query string false "receivable or payable"
// @Param status query string false "active or completed"
// @Param person_id query int false "Person ID"
// @Success 200 {array} models.InstallmentContract
// @Router /installment-contracts [get]
// @Security OAuth2Password
func (c *InstallmentController) list(ctx echo.Context) error {
	tenantID, bookID, err := installmentContext(ctx)
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}
	personID, _ := strconv.ParseUint(ctx.QueryParam("person_id"), 10, 64)
	list, err := c.service.List(tenantID, bookID, ctx.QueryParam("direction"), ctx.QueryParam("status"), personID)
	if err != nil {
		return installmentError(ctx, err)
	}
	return ctx.JSON(http.StatusOK, list)
}

// @Summary Create an installment contract (books the interest journal when there is interest)
// @Tags Installments
// @Accept json
// @Produce json
// @Param X-TenantID header int true "Tenant ID"
// @Param contract body models.InstallmentContract true "Contract"
// @Success 201 {object} models.InstallmentContract
// @Router /installment-contracts [post]
// @Security OAuth2Password
func (c *InstallmentController) create(ctx echo.Context) error {
	tenantID, bookID, err := installmentContext(ctx)
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}
	var contract models.InstallmentContract
	if err := ctx.Bind(&contract); err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request"})
	}
	if err := c.service.Create(tenantID, bookID, &contract); err != nil {
		return installmentError(ctx, err)
	}
	return ctx.JSON(http.StatusCreated, contract)
}

// @Summary Calculate the installment table without saving
// @Tags Installments
// @Accept json
// @Produce json
// @Param X-TenantID header int true "Tenant ID"
// @Param contract body models.InstallmentContract true "Contract parameters"
// @Success 200 {object} services.Schedule
// @Router /installment-contracts/preview [post]
// @Security OAuth2Password
func (c *InstallmentController) preview(ctx echo.Context) error {
	var contract models.InstallmentContract
	if err := ctx.Bind(&contract); err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request"})
	}
	schedule, err := c.service.Preview(&contract)
	if err != nil {
		return installmentError(ctx, err)
	}
	return ctx.JSON(http.StatusOK, schedule)
}

// @Summary Get a contract with its installments and their computed status
// @Tags Installments
// @Produce json
// @Param X-TenantID header int true "Tenant ID"
// @Param id path int true "Contract ID"
// @Param as_of query string false "Date (YYYY-MM-DD) used for statuses and penalties"
// @Success 200 {object} models.InstallmentContract
// @Router /installment-contracts/{id} [get]
// @Security OAuth2Password
func (c *InstallmentController) get(ctx echo.Context) error {
	tenantID, bookID, err := installmentContext(ctx)
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}
	id, err := strconv.ParseUint(ctx.Param("id"), 10, 64)
	if err != nil || id == 0 {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": "invalid id"})
	}
	contract, err := c.service.Get(tenantID, bookID, id, asOfParam(ctx))
	if err != nil {
		return installmentError(ctx, err)
	}
	return ctx.JSON(http.StatusOK, contract)
}

// @Summary Delete a contract without payments
// @Tags Installments
// @Param X-TenantID header int true "Tenant ID"
// @Param id path int true "Contract ID"
// @Success 204
// @Router /installment-contracts/{id} [delete]
// @Security OAuth2Password
func (c *InstallmentController) remove(ctx echo.Context) error {
	tenantID, bookID, err := installmentContext(ctx)
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}
	id, err := strconv.ParseUint(ctx.Param("id"), 10, 64)
	if err != nil || id == 0 {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": "invalid id"})
	}
	if err := c.service.Delete(tenantID, bookID, id); err != nil {
		return installmentError(ctx, err)
	}
	return ctx.NoContent(http.StatusNoContent)
}

// @Summary Overdue installments of active contracts
// @Tags Installments
// @Produce json
// @Param X-TenantID header int true "Tenant ID"
// @Param direction query string false "receivable or payable"
// @Param as_of query string false "Date (YYYY-MM-DD), default today"
// @Success 200 {array} models.InstallmentItem
// @Router /installment-items/overdue [get]
// @Security OAuth2Password
func (c *InstallmentController) overdue(ctx echo.Context) error {
	tenantID, bookID, err := installmentContext(ctx)
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}
	items, err := c.service.Overdue(tenantID, bookID, ctx.QueryParam("direction"), asOfParam(ctx))
	if err != nil {
		return installmentError(ctx, err)
	}
	return ctx.JSON(http.StatusOK, items)
}

// @Summary Pay an installment with an existing payment/receipt of the same person
// @Tags Installments
// @Accept json
// @Produce json
// @Param X-TenantID header int true "Tenant ID"
// @Param id path int true "Installment ID"
// @Param request body map[string]interface{} true "payment_id, amount and optional paid_at"
// @Success 200 {object} models.InstallmentContract
// @Router /installment-items/{id}/pay [post]
// @Security OAuth2Password
func (c *InstallmentController) pay(ctx echo.Context) error {
	tenantID, bookID, err := installmentContext(ctx)
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}
	id, err := strconv.ParseUint(ctx.Param("id"), 10, 64)
	if err != nil || id == 0 {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": "invalid id"})
	}
	var request installmentPayRequest
	if err := ctx.Bind(&request); err != nil || request.PaymentID == 0 {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request"})
	}
	paidAt := time.Now()
	if request.PaidAt != nil {
		paidAt = *request.PaidAt
	}
	contract, err := c.service.Pay(tenantID, bookID, id, request.PaymentID, request.Amount, paidAt)
	if err != nil {
		return installmentError(ctx, err)
	}
	return ctx.JSON(http.StatusOK, contract)
}
