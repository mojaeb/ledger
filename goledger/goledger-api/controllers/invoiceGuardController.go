package controllers

import (
	"errors"
	"net/http"

	"github.com/labstack/echo/v4"
	"goledger/goledger-core/models"
	"goledger/goledger-core/services"
	"goledger/utils"
	"gorm.io/gorm"
)

type InvoiceGuardController struct {
	service *services.InvoiceGuardService
}

func (c *InvoiceGuardController) Initialize(router *echo.Group, db *gorm.DB) {
	c.service = services.NewInvoiceGuardService(db)
	router.POST("/check", c.check)
}

// @Summary Check credit limit and stock for an invoice draft (read only)
// @Tags Invoices
// @Accept json
// @Produce json
// @Param X-TenantID header int true "Tenant ID"
// @Param request body services.InvoiceGuardRequest true "Invoice draft"
// @Success 200 {object} services.InvoiceGuardResult
// @Router /invoice-guards/check [post]
// @Security OAuth2Password
func (c *InvoiceGuardController) check(ctx echo.Context) error {
	tenantID, err := utils.ConvertInterfaceToInt(ctx.Get(tenantIdHeader))
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": "invalid tenant"})
	}
	book, ok := ctx.Get("book").(*models.Book)
	if !ok || book == nil || book.ID == 0 {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": "invalid book"})
	}
	var request services.InvoiceGuardRequest
	if err := ctx.Bind(&request); err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request"})
	}
	result, err := c.service.Check(tenantID, book.ID, request)
	if err != nil {
		if errors.Is(err, services.ErrInvalidGuardRequest) {
			return ctx.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
		}
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ctx.JSON(http.StatusNotFound, map[string]string{"error": err.Error()})
		}
		return ctx.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	return ctx.JSON(http.StatusOK, result)
}
