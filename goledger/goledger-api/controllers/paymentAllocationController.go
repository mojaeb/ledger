package controllers

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/labstack/echo/v4"
	"goledger/goledger-core/models"
	"goledger/goledger-core/services"
	"goledger/utils"
	"gorm.io/gorm"
)

type PaymentAllocationController struct {
	service *services.PaymentAllocationService
}

func (c *PaymentAllocationController) Initialize(router *echo.Group, db *gorm.DB) {
	c.service = services.NewPaymentAllocationService(db)
	router.GET("/open-invoices/:person_id", c.openInvoices)
	router.POST("/allocate", c.allocate)
	router.DELETE("/:id", c.remove)
}

type allocateRequest struct {
	PaymentID uint64                    `json:"payment_id"`
	Lines     []services.AllocationLine `json:"lines"`
}

func allocationContext(ctx echo.Context) (int64, uint64, error) {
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

func allocationError(ctx echo.Context, err error) error {
	switch {
	case services.IsAllocationInputError(err):
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	case errors.Is(err, gorm.ErrRecordNotFound):
		return ctx.JSON(http.StatusNotFound, map[string]string{"error": err.Error()})
	}
	return ctx.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
}

// @Summary Open (not cleared) invoices of a person
// @Tags Payments
// @Produce json
// @Param X-TenantID header int true "Tenant ID"
// @Param person_id path int true "Person (extra account) ID"
// @Success 200 {array} models.Invoice
// @Router /payment-allocations/open-invoices/{person_id} [get]
// @Security OAuth2Password
func (c *PaymentAllocationController) openInvoices(ctx echo.Context) error {
	tenantID, bookID, err := allocationContext(ctx)
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}
	personID, err := strconv.ParseUint(ctx.Param("person_id"), 10, 64)
	if err != nil || personID == 0 {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": "invalid person id"})
	}
	invoices, err := c.service.OpenInvoices(tenantID, bookID, personID)
	if err != nil {
		return allocationError(ctx, err)
	}
	return ctx.JSON(http.StatusOK, invoices)
}

// @Summary Settle invoices with a payment (manual lines, or empty lines = oldest invoices first)
// @Tags Payments
// @Accept json
// @Produce json
// @Param X-TenantID header int true "Tenant ID"
// @Param request body allocateRequest true "Payment and allocation lines"
// @Success 200 {array} models.PaymentAllocation
// @Router /payment-allocations/allocate [post]
// @Security OAuth2Password
func (c *PaymentAllocationController) allocate(ctx echo.Context) error {
	tenantID, bookID, err := allocationContext(ctx)
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}
	var request allocateRequest
	if err := ctx.Bind(&request); err != nil || request.PaymentID == 0 {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request"})
	}
	created, err := c.service.Apply(tenantID, bookID, request.PaymentID, request.Lines)
	if err != nil {
		return allocationError(ctx, err)
	}
	return ctx.JSON(http.StatusOK, created)
}

// @Summary Undo one allocation
// @Tags Payments
// @Param X-TenantID header int true "Tenant ID"
// @Param id path int true "Allocation ID"
// @Success 204
// @Router /payment-allocations/{id} [delete]
// @Security OAuth2Password
func (c *PaymentAllocationController) remove(ctx echo.Context) error {
	tenantID, bookID, err := allocationContext(ctx)
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}
	id, err := strconv.ParseUint(ctx.Param("id"), 10, 64)
	if err != nil || id == 0 {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": "invalid allocation id"})
	}
	if err := c.service.Remove(tenantID, bookID, id); err != nil {
		return allocationError(ctx, err)
	}
	return ctx.NoContent(http.StatusNoContent)
}
