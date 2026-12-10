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

type AdvancedReportsController struct {
	service *services.AdvancedReportService
}

func (c *AdvancedReportsController) Initialize(router *echo.Group, db *gorm.DB) {
	c.service = services.NewAdvancedReportService(db)
	router.GET("/sales", c.sales)
	router.GET("/sold-products", c.soldProducts)
	router.GET("/visitors", c.visitors)
	router.GET("/sales-by-month", c.salesByMonth)
	router.GET("/profit", c.profit)
	router.GET("/price-list", c.priceList)
	router.GET("/stock-valuation", c.stockValuation)
	router.GET("/saved", c.listSaved)
	router.POST("/saved", c.saveReport)
	router.DELETE("/saved/:id", c.deleteSaved)
}

func reportContext(ctx echo.Context) (int64, uint64, error) {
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

// reportRange reads from/to (YYYY-MM-DD); the default is the current Jalali month.
func reportRange(ctx echo.Context) services.ReportRange {
	rng := services.DefaultRange(time.Now())
	if t, err := time.Parse("2006-01-02", ctx.QueryParam("from")); err == nil {
		rng.From = t
	}
	if t, err := time.Parse("2006-01-02", ctx.QueryParam("to")); err == nil {
		rng.To = t
	}
	return rng
}

func reportPaging(ctx echo.Context) (int, int) {
	page, _ := strconv.Atoi(ctx.QueryParam("page"))
	perPage, _ := strconv.Atoi(ctx.QueryParam("per_page"))
	return page, perPage
}

// jsonOnly rejects xlsx/pdf until those exporters exist, instead of silently returning JSON.
func jsonOnly(ctx echo.Context) bool {
	format := ctx.QueryParam("format")
	if format == "" || format == "json" {
		return true
	}
	_ = ctx.JSON(http.StatusBadRequest, map[string]string{"error": "only format=json is supported for this report yet"})
	return false
}

func reportError(ctx echo.Context, err error) error {
	switch {
	case errors.Is(err, services.ErrUnknownGroupBy), errors.Is(err, services.ErrInvalidRange), errors.Is(err, services.ErrInvalidReportRequest):
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	case errors.Is(err, gorm.ErrRecordNotFound):
		return ctx.JSON(http.StatusNotFound, map[string]string{"error": err.Error()})
	}
	return ctx.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
}

func (c *AdvancedReportsController) salesBy(ctx echo.Context, groupBy string) error {
	tenantID, bookID, err := reportContext(ctx)
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}
	if !jsonOnly(ctx) {
		return nil
	}
	page, perPage := reportPaging(ctx)
	commission, _ := strconv.ParseFloat(ctx.QueryParam("commission_percent"), 64)
	report, err := c.service.Sales(tenantID, bookID, groupBy, reportRange(ctx), page, perPage, commission)
	if err != nil {
		return reportError(ctx, err)
	}
	return ctx.JSON(http.StatusOK, report)
}

// @Summary Net sales grouped by customer, visitor, product, category or invoice
// @Tags Reports
// @Produce json
// @Param X-TenantID header int true "Tenant ID"
// @Param group_by query string true "customer, visitor, product, category or invoice"
// @Param from query string false "YYYY-MM-DD (default: first day of the current Jalali month)"
// @Param to query string false "YYYY-MM-DD (default: last day of the current Jalali month)"
// @Param page query int false "Page"
// @Param per_page query int false "Page size (max 500)"
// @Success 200 {object} services.SalesReport
// @Router /reports/sales [get]
// @Security OAuth2Password
func (c *AdvancedReportsController) sales(ctx echo.Context) error {
	return c.salesBy(ctx, ctx.QueryParam("group_by"))
}

// @Summary Sold products (net of returns)
// @Tags Reports
// @Produce json
// @Param X-TenantID header int true "Tenant ID"
// @Success 200 {object} services.SalesReport
// @Router /reports/sold-products [get]
// @Security OAuth2Password
func (c *AdvancedReportsController) soldProducts(ctx echo.Context) error {
	return c.salesBy(ctx, "product")
}

// @Summary Visitor performance with optional commission_percent
// @Tags Reports
// @Produce json
// @Param X-TenantID header int true "Tenant ID"
// @Param commission_percent query number false "Commission percent of net sales"
// @Success 200 {object} services.SalesReport
// @Router /reports/visitors [get]
// @Security OAuth2Password
func (c *AdvancedReportsController) visitors(ctx echo.Context) error {
	return c.salesBy(ctx, "visitor")
}

// @Summary Net sales per Jalali month (dashboard chart)
// @Tags Reports
// @Produce json
// @Param X-TenantID header int true "Tenant ID"
// @Success 200 {array} services.PeriodAmount
// @Router /reports/sales-by-month [get]
// @Security OAuth2Password
func (c *AdvancedReportsController) salesByMonth(ctx echo.Context) error {
	tenantID, bookID, err := reportContext(ctx)
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}
	rng := reportRange(ctx)
	if ctx.QueryParam("from") == "" {
		// a chart over one month is useless: default to the last 12 months
		rng.From = rng.To.AddDate(-1, 0, 1)
	}
	result, err := c.service.SalesByJalaliMonth(tenantID, bookID, rng)
	if err != nil {
		return reportError(ctx, err)
	}
	return ctx.JSON(http.StatusOK, result)
}

// @Summary Profit per invoice, product or customer (net sales minus cost of goods sold)
// @Tags Reports
// @Produce json
// @Param X-TenantID header int true "Tenant ID"
// @Param group_by query string true "invoice, product or customer"
// @Success 200 {object} services.ProfitReport
// @Router /reports/profit [get]
// @Security OAuth2Password
func (c *AdvancedReportsController) profit(ctx echo.Context) error {
	tenantID, bookID, err := reportContext(ctx)
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}
	if !jsonOnly(ctx) {
		return nil
	}
	page, perPage := reportPaging(ctx)
	report, err := c.service.Profit(tenantID, bookID, ctx.QueryParam("group_by"), reportRange(ctx), page, perPage)
	if err != nil {
		return reportError(ctx, err)
	}
	return ctx.JSON(http.StatusOK, report)
}

// @Summary Price list of one price level
// @Tags Reports
// @Produce json
// @Param X-TenantID header int true "Tenant ID"
// @Param price_level_id query int true "Price level ID"
// @Success 200 {object} map[string]interface{}
// @Router /reports/price-list [get]
// @Security OAuth2Password
func (c *AdvancedReportsController) priceList(ctx echo.Context) error {
	tenantID, _, err := reportContext(ctx)
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}
	levelID, _ := strconv.ParseUint(ctx.QueryParam("price_level_id"), 10, 64)
	page, perPage := reportPaging(ctx)
	rows, total, err := c.service.PriceList(tenantID, levelID, page, perPage)
	if err != nil {
		return reportError(ctx, err)
	}
	return ctx.JSON(http.StatusOK, map[string]interface{}{"rows": rows, "total": total})
}

// @Summary Stock quantity and value (quantity x mean cost), optionally per warehouse
// @Tags Reports
// @Produce json
// @Param X-TenantID header int true "Tenant ID"
// @Param warehouse_id query int false "Only this warehouse"
// @Param by_warehouse query bool false "Split every product per warehouse"
// @Success 200 {object} map[string]interface{}
// @Router /reports/stock-valuation [get]
// @Security OAuth2Password
func (c *AdvancedReportsController) stockValuation(ctx echo.Context) error {
	tenantID, bookID, err := reportContext(ctx)
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}
	warehouseID, _ := strconv.ParseUint(ctx.QueryParam("warehouse_id"), 10, 64)
	byWarehouse, _ := strconv.ParseBool(ctx.QueryParam("by_warehouse"))
	page, perPage := reportPaging(ctx)
	rows, totalValue, err := c.service.StockValuation(tenantID, bookID, warehouseID, byWarehouse, page, perPage)
	if err != nil {
		return reportError(ctx, err)
	}
	return ctx.JSON(http.StatusOK, map[string]interface{}{"rows": rows, "total_value": totalValue})
}

func reportUsername(ctx echo.Context) string {
	name, _ := ctx.Get("username").(string)
	return name
}

// @Summary List my saved report filters
// @Tags Reports
// @Produce json
// @Param X-TenantID header int true "Tenant ID"
// @Param report_key query string false "Only this report"
// @Success 200 {array} models.SavedReport
// @Router /reports/saved [get]
// @Security OAuth2Password
func (c *AdvancedReportsController) listSaved(ctx echo.Context) error {
	tenantID, bookID, err := reportContext(ctx)
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}
	list, err := c.service.ListSavedReports(tenantID, bookID, reportUsername(ctx), ctx.QueryParam("report_key"))
	if err != nil {
		return reportError(ctx, err)
	}
	return ctx.JSON(http.StatusOK, list)
}

// @Summary Save report filters under a name
// @Tags Reports
// @Accept json
// @Produce json
// @Param X-TenantID header int true "Tenant ID"
// @Param report body models.SavedReport true "Saved report"
// @Success 201 {object} models.SavedReport
// @Router /reports/saved [post]
// @Security OAuth2Password
func (c *AdvancedReportsController) saveReport(ctx echo.Context) error {
	tenantID, bookID, err := reportContext(ctx)
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}
	var report models.SavedReport
	if err := ctx.Bind(&report); err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request"})
	}
	if err := c.service.SaveReport(tenantID, bookID, reportUsername(ctx), &report); err != nil {
		return reportError(ctx, err)
	}
	return ctx.JSON(http.StatusCreated, report)
}

// @Summary Delete one of my saved reports
// @Tags Reports
// @Param X-TenantID header int true "Tenant ID"
// @Param id path int true "Saved report ID"
// @Success 204
// @Router /reports/saved/{id} [delete]
// @Security OAuth2Password
func (c *AdvancedReportsController) deleteSaved(ctx echo.Context) error {
	tenantID, bookID, err := reportContext(ctx)
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}
	id, err := strconv.ParseUint(ctx.Param("id"), 10, 64)
	if err != nil || id == 0 {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": "invalid id"})
	}
	if err := c.service.DeleteSavedReport(tenantID, bookID, reportUsername(ctx), id); err != nil {
		return reportError(ctx, err)
	}
	return ctx.NoContent(http.StatusNoContent)
}
