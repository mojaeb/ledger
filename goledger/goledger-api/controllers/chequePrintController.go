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

type ChequePrintController struct {
	service *services.ChequePrintService
}

func (c *ChequePrintController) Initialize(router *echo.Group, db *gorm.DB) {
	c.service = services.NewChequePrintService(db)
	router.GET("", c.list)
	router.POST("", c.save)
	router.PUT("/:id", c.save)
	router.DELETE("/:id", c.remove)
	router.POST("/:id/layout", c.layout)
}

type chequeLayoutRequest struct {
	Amount       int64  `json:"amount"`
	Payee        string `json:"payee"`
	DueDate      string `json:"due_date"` // formatted by the client (Jalali)
	ChequeNumber string `json:"cheque_number"`
	SayadId      string `json:"sayad_id"`
	Description  string `json:"description"`
}

func printTenant(ctx echo.Context) (int64, error) {
	tenantID, err := utils.ConvertInterfaceToInt(ctx.Get(tenantIdHeader))
	if err != nil {
		return 0, errors.New("invalid tenant")
	}
	return tenantID, nil
}

func printError(ctx echo.Context, err error) error {
	switch {
	case errors.Is(err, services.ErrInvalidPrintTemplate):
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	case errors.Is(err, gorm.ErrRecordNotFound):
		return ctx.JSON(http.StatusNotFound, map[string]string{"error": err.Error()})
	}
	return ctx.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
}

// @Summary List cheque print templates
// @Tags Cheque
// @Produce json
// @Param X-TenantID header int true "Tenant ID"
// @Success 200 {array} models.ChequePrintTemplate
// @Router /cheque-print-templates [get]
// @Security OAuth2Password
func (c *ChequePrintController) list(ctx echo.Context) error {
	tenantID, err := printTenant(ctx)
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}
	templates, err := c.service.ListTemplates(tenantID)
	if err != nil {
		return printError(ctx, err)
	}
	return ctx.JSON(http.StatusOK, templates)
}

// @Summary Create or update a cheque print template
// @Tags Cheque
// @Accept json
// @Produce json
// @Param X-TenantID header int true "Tenant ID"
// @Param template body models.ChequePrintTemplate true "Template"
// @Success 200 {object} models.ChequePrintTemplate
// @Router /cheque-print-templates [post]
// @Security OAuth2Password
func (c *ChequePrintController) save(ctx echo.Context) error {
	tenantID, err := printTenant(ctx)
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}
	var template models.ChequePrintTemplate
	if err := ctx.Bind(&template); err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request"})
	}
	if id, err := strconv.ParseUint(ctx.Param("id"), 10, 64); err == nil {
		template.ID = id
	} else {
		template.ID = 0
	}
	if err := c.service.SaveTemplate(tenantID, &template); err != nil {
		return printError(ctx, err)
	}
	return ctx.JSON(http.StatusOK, template)
}

// @Summary Delete a cheque print template
// @Tags Cheque
// @Param X-TenantID header int true "Tenant ID"
// @Param id path int true "Template ID"
// @Success 204
// @Router /cheque-print-templates/{id} [delete]
// @Security OAuth2Password
func (c *ChequePrintController) remove(ctx echo.Context) error {
	tenantID, err := printTenant(ctx)
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}
	id, err := strconv.ParseUint(ctx.Param("id"), 10, 64)
	if err != nil || id == 0 {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": "invalid id"})
	}
	if err := c.service.DeleteTemplate(tenantID, id); err != nil {
		return printError(ctx, err)
	}
	return ctx.NoContent(http.StatusNoContent)
}

// @Summary Resolve a template into positioned texts (amount in digits and Persian words, payee, dates, ...)
// @Tags Cheque
// @Accept json
// @Produce json
// @Param X-TenantID header int true "Tenant ID"
// @Param id path int true "Template ID"
// @Param request body chequeLayoutRequest true "Cheque data"
// @Success 200 {array} services.ChequePrintItem
// @Router /cheque-print-templates/{id}/layout [post]
// @Security OAuth2Password
func (c *ChequePrintController) layout(ctx echo.Context) error {
	tenantID, err := printTenant(ctx)
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}
	id, err := strconv.ParseUint(ctx.Param("id"), 10, 64)
	if err != nil || id == 0 {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": "invalid id"})
	}
	var request chequeLayoutRequest
	if err := ctx.Bind(&request); err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request"})
	}
	items, err := c.service.Layout(tenantID, id, services.ChequePrintData{
		Amount: request.Amount, Payee: request.Payee, DueDate: request.DueDate,
		ChequeNumber: request.ChequeNumber, SayadId: request.SayadId, Description: request.Description,
	})
	if err != nil {
		return printError(ctx, err)
	}
	return ctx.JSON(http.StatusOK, items)
}
