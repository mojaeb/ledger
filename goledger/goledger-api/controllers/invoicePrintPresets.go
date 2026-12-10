package controllers

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/labstack/echo/v4"
	"goledger/goledger-api/response"
	"goledger/goledger-core/models"
	"goledger/goledger-core/services"
	"goledger/grpc_reports/invoice"
	"goledger/utils"
	"gorm.io/gorm"
)

// @Summary List saved invoice print presets
// @Tags Setting
// @Success 200 {object} commons.ApiResponse
// @Router /settings/invoice-print-templates [get]
// @Security OAuth2Password
func (sc *SettingsController) listInvoicePrintPresets(c echo.Context) error {
	tenantID, err := utils.ConvertInterfaceToInt(c.Get(tenantIdHeader))
	if err != nil {
		return response.NewBadRequest(c)
	}
	presets, err := (services.InvoicePrintPresets{DB: sc.settingService.DB}).List(tenantID)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError).SetInternal(err)
	}
	return response.NewSuccessResponseWithData(c, presets)
}

// @Summary Create or update an invoice print preset
// @Tags Setting
// @Param template_id path int false "Preset ID for updates"
// @Param preset body models.InvoicePrintPreset true "Invoice print preset"
// @Success 200 {object} commons.ApiResponse
// @Router /settings/invoice-print-templates [post]
// @Router /settings/invoice-print-templates/{template_id} [put]
// @Security OAuth2Password
func (sc *SettingsController) saveInvoicePrintPreset(c echo.Context) error {
	tenantID, err := utils.ConvertInterfaceToInt(c.Get(tenantIdHeader))
	var preset models.InvoicePrintPreset
	if err != nil || c.Bind(&preset) != nil {
		return response.NewBadRequest(c)
	}
	preset.ID = 0
	if c.Request().Method == http.MethodPut {
		id, err := strconv.ParseUint(c.Param("template_id"), 10, 64)
		if err != nil || id == 0 {
			return response.NewBadRequest(c)
		}
		preset.ID = id
	}
	err = (services.InvoicePrintPresets{DB: sc.settingService.DB}).Save(tenantID, &preset)
	if errors.Is(err, services.ErrInvoicePrintPreset) {
		return response.NewBadRequest(c, err)
	}
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return echo.ErrNotFound
	}
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError).SetInternal(err)
	}
	return response.NewSuccessResponseWithData(c, preset)
}

// @Summary Delete an invoice print preset
// @Tags Setting
// @Param template_id path int true "Preset ID"
// @Success 204
// @Router /settings/invoice-print-templates/{template_id} [delete]
// @Security OAuth2Password
func (sc *SettingsController) deleteInvoicePrintPreset(c echo.Context) error {
	tenantID, err := utils.ConvertInterfaceToInt(c.Get(tenantIdHeader))
	id, idErr := strconv.ParseUint(c.Param("template_id"), 10, 64)
	if err != nil || idErr != nil || id == 0 {
		return response.NewBadRequest(c)
	}
	err = (services.InvoicePrintPresets{DB: sc.settingService.DB}).Delete(tenantID, id)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return echo.ErrNotFound
	}
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError).SetInternal(err)
	}
	return c.NoContent(http.StatusNoContent)
}

// @Summary Preview a print preset with sample invoice data
// @Tags Setting
// @Produce html
// @Param preset body models.InvoicePrintPreset true "Invoice print preset"
// @Success 200 {string} string
// @Router /settings/invoice-print-templates/preview [post]
// @Security OAuth2Password
func (sc *SettingsController) previewInvoicePrintPreset(c echo.Context) error {
	var preset models.InvoicePrintPreset
	if err := c.Bind(&preset); err != nil {
		return response.NewBadRequest(c)
	}
	if err := services.ValidateInvoicePrintPreset(preset); err != nil {
		return response.NewBadRequest(c, err)
	}
	demo := &models.Invoice{
		InvoiceType: models.InvoiceTypeSale, Serial: 1, CounterpartyName: "مشتری نمونه",
		Description: "شرح نمونهٔ فاکتور", Amount: 10000,
		Lines: []*models.InvoiceLine{{Description: "کالای نمونه", Quantity: 2, QuantityUnit: 2, UnitPrice: 5000, Amount: 10000}},
	}
	html, err := invoice.RenderInvoicePresetHTML(demo, "فروشگاه نمونه", preset)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError).SetInternal(err)
	}
	c.Response().Header().Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'")
	c.Response().Header().Set("Cache-Control", "no-store")
	return c.HTMLBlob(http.StatusOK, html)
}
