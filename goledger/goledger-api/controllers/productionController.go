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

// ProductionController serves formulas, estimates, production orders and the production report.
type ProductionController struct {
	service *services.ProductionService
}

func (c *ProductionController) Initialize(formulas, orders, reports *echo.Group, db *gorm.DB) {
	c.service = services.NewProductionService(db)
	formulas.GET("", c.listFormulas)
	formulas.POST("", c.createFormula)
	formulas.GET("/:id", c.getFormula)
	formulas.PUT("/:id", c.updateFormula)
	formulas.POST("/:id/deactivate", c.deactivateFormula)
	orders.GET("", c.listOrders)
	orders.POST("", c.createOrder)
	orders.POST("/estimate", c.estimate)
	orders.GET("/:id", c.getOrder)
	orders.POST("/:id/finalize", c.finalizeOrder)
	orders.POST("/:id/cancel", c.cancelOrder)
	reports.GET("/production", c.report)
}

func productionContext(ctx echo.Context) (int64, uint64, error) {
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

func productionError(ctx echo.Context, err error) error {
	switch {
	case errors.Is(err, gorm.ErrRecordNotFound):
		return ctx.JSON(http.StatusNotFound, map[string]string{"error": err.Error()})
	case errors.Is(err, services.ErrVersionConflict), errors.Is(err, services.ErrProductionNotDraft), errors.Is(err, services.ErrFormulaExists):
		return ctx.JSON(http.StatusConflict, map[string]string{"error": err.Error()})
	case errors.Is(err, services.ErrInvalidFormula), errors.Is(err, services.ErrFormulaCycle), errors.Is(err, services.ErrFormulaTooDeep),
		errors.Is(err, services.ErrInvalidProduction), errors.Is(err, services.ErrFormulaInactive), errors.Is(err, services.ErrProductionOrderInvalid),
		errors.Is(err, services.ErrProductionMaterial), errors.Is(err, services.ErrTransferInsufficientStock), errors.Is(err, services.ErrTransferInvalid),
		errors.Is(err, services.ErrSheetTypeNotConfigured), errors.Is(err, services.ErrMissingAccountSetup), errors.Is(err, services.ErrInvalidRange):
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}
	return ctx.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
}

func productionID(ctx echo.Context) (uint64, bool) {
	id, err := strconv.ParseUint(ctx.Param("id"), 10, 64)
	if err != nil || id == 0 {
		_ = ctx.JSON(http.StatusBadRequest, map[string]string{"error": "invalid id"})
		return 0, false
	}
	return id, true
}

// @Summary List production formulas (all versions, newest first per product)
// @Tags Production
// @Produce json
// @Param X-TenantID header int true "Tenant ID"
// @Param only_active query bool false "Only the active version of each product"
// @Success 200 {array} models.ProductionFormula
// @Router /production-formulas [get]
// @Security OAuth2Password
func (c *ProductionController) listFormulas(ctx echo.Context) error {
	tenantID, bookID, err := productionContext(ctx)
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}
	onlyActive, _ := strconv.ParseBool(ctx.QueryParam("only_active"))
	list, err := c.service.ListFormulas(tenantID, bookID, onlyActive)
	if err != nil {
		return productionError(ctx, err)
	}
	return ctx.JSON(http.StatusOK, list)
}

// @Summary Create the first version of a product's formula
// @Tags Production
// @Accept json
// @Produce json
// @Param X-TenantID header int true "Tenant ID"
// @Param formula body models.ProductionFormula true "Formula"
// @Success 201 {object} models.ProductionFormula
// @Router /production-formulas [post]
// @Security OAuth2Password
func (c *ProductionController) createFormula(ctx echo.Context) error {
	tenantID, bookID, err := productionContext(ctx)
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}
	var formula models.ProductionFormula
	if err := ctx.Bind(&formula); err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request"})
	}
	if err := c.service.CreateFormula(tenantID, bookID, &formula); err != nil {
		return productionError(ctx, err)
	}
	return ctx.JSON(http.StatusCreated, formula)
}

// @Summary Get a formula with its materials
// @Tags Production
// @Produce json
// @Param X-TenantID header int true "Tenant ID"
// @Param id path int true "Formula ID"
// @Success 200 {object} models.ProductionFormula
// @Router /production-formulas/{id} [get]
// @Security OAuth2Password
func (c *ProductionController) getFormula(ctx echo.Context) error {
	tenantID, bookID, err := productionContext(ctx)
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}
	id, ok := productionID(ctx)
	if !ok {
		return nil
	}
	formula, err := c.service.GetFormula(tenantID, bookID, id)
	if err != nil {
		return productionError(ctx, err)
	}
	return ctx.JSON(http.StatusOK, formula)
}

// @Summary Edit a formula: saves the next version and retires this one (orders keep the version they used)
// @Tags Production
// @Accept json
// @Produce json
// @Param X-TenantID header int true "Tenant ID"
// @Param id path int true "Formula ID (the active version)"
// @Param formula body models.ProductionFormula true "Formula"
// @Success 200 {object} models.ProductionFormula
// @Router /production-formulas/{id} [put]
// @Security OAuth2Password
func (c *ProductionController) updateFormula(ctx echo.Context) error {
	tenantID, bookID, err := productionContext(ctx)
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}
	id, ok := productionID(ctx)
	if !ok {
		return nil
	}
	var formula models.ProductionFormula
	if err := ctx.Bind(&formula); err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request"})
	}
	saved, err := c.service.UpdateFormula(tenantID, bookID, id, &formula)
	if err != nil {
		return productionError(ctx, err)
	}
	return ctx.JSON(http.StatusOK, saved)
}

// @Summary Retire a formula (no new orders can use it)
// @Tags Production
// @Param X-TenantID header int true "Tenant ID"
// @Param id path int true "Formula ID"
// @Success 204
// @Router /production-formulas/{id}/deactivate [post]
// @Security OAuth2Password
func (c *ProductionController) deactivateFormula(ctx echo.Context) error {
	tenantID, bookID, err := productionContext(ctx)
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}
	id, ok := productionID(ctx)
	if !ok {
		return nil
	}
	if err := c.service.DeactivateFormula(tenantID, bookID, id); err != nil {
		return productionError(ctx, err)
	}
	return ctx.NoContent(http.StatusNoContent)
}

// @Summary List production orders
// @Tags Production
// @Produce json
// @Param X-TenantID header int true "Tenant ID"
// @Param status query string false "draft, finalized or canceled"
// @Success 200 {array} models.ProductionOrder
// @Router /production-orders [get]
// @Security OAuth2Password
func (c *ProductionController) listOrders(ctx echo.Context) error {
	tenantID, bookID, err := productionContext(ctx)
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}
	list, err := c.service.ListOrders(tenantID, bookID, ctx.QueryParam("status"))
	if err != nil {
		return productionError(ctx, err)
	}
	return ctx.JSON(http.StatusOK, list)
}

// @Summary Create a draft production order (the planned consumption comes from the formula version in use)
// @Tags Production
// @Accept json
// @Produce json
// @Param X-TenantID header int true "Tenant ID"
// @Param order body models.ProductionOrder true "Order"
// @Success 201 {object} models.ProductionOrder
// @Router /production-orders [post]
// @Security OAuth2Password
func (c *ProductionController) createOrder(ctx echo.Context) error {
	tenantID, bookID, err := productionContext(ctx)
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}
	var order models.ProductionOrder
	if err := ctx.Bind(&order); err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request"})
	}
	if err := c.service.CreateOrder(tenantID, bookID, &order); err != nil {
		return productionError(ctx, err)
	}
	return ctx.JSON(http.StatusCreated, order)
}

// @Summary Estimate the materials, shortages and cost of producing a quantity
// @Tags Production
// @Accept json
// @Produce json
// @Param X-TenantID header int true "Tenant ID"
// @Param request body map[string]interface{} true "formula_id, qty, warehouse_id, expand_semis"
// @Success 200 {object} services.Estimate
// @Router /production-orders/estimate [post]
// @Security OAuth2Password
func (c *ProductionController) estimate(ctx echo.Context) error {
	tenantID, bookID, err := productionContext(ctx)
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}
	var request struct {
		FormulaID   uint64  `json:"formula_id"`
		Qty         float64 `json:"qty"`
		WarehouseID uint64  `json:"warehouse_id"`
		ExpandSemis bool    `json:"expand_semis"`
	}
	if err := ctx.Bind(&request); err != nil || request.FormulaID == 0 {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request"})
	}
	est, err := c.service.Estimate(tenantID, bookID, request.FormulaID, request.Qty, request.WarehouseID, request.ExpandSemis)
	if err != nil {
		return productionError(ctx, err)
	}
	return ctx.JSON(http.StatusOK, est)
}

// @Summary Get a production order with its materials
// @Tags Production
// @Produce json
// @Param X-TenantID header int true "Tenant ID"
// @Param id path int true "Order ID"
// @Success 200 {object} models.ProductionOrder
// @Router /production-orders/{id} [get]
// @Security OAuth2Password
func (c *ProductionController) getOrder(ctx echo.Context) error {
	tenantID, bookID, err := productionContext(ctx)
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}
	id, ok := productionID(ctx)
	if !ok {
		return nil
	}
	order, err := c.service.GetOrder(tenantID, bookID, id)
	if err != nil {
		return productionError(ctx, err)
	}
	return ctx.JSON(http.StatusOK, order)
}

// @Summary Finalize an order: consumes materials, books labor/overhead and receives the product at full cost
// @Tags Production
// @Accept json
// @Produce json
// @Param X-TenantID header int true "Tenant ID"
// @Param id path int true "Order ID"
// @Param request body map[string]interface{} true "version, and for variable mode actual_qty, labor_cost, overhead_cost, items[{material_product_id, actual_qty}]"
// @Success 200 {object} models.ProductionOrder
// @Router /production-orders/{id}/finalize [post]
// @Security OAuth2Password
func (c *ProductionController) finalizeOrder(ctx echo.Context) error {
	tenantID, bookID, err := productionContext(ctx)
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}
	id, ok := productionID(ctx)
	if !ok {
		return nil
	}
	var request struct {
		Version      int      `json:"version"`
		ActualQty    float64  `json:"actual_qty"`
		LaborCost    *float64 `json:"labor_cost"`
		OverheadCost *float64 `json:"overhead_cost"`
		Items        []struct {
			MaterialProductID uint64  `json:"material_product_id"`
			ActualQty         float64 `json:"actual_qty"`
		} `json:"items"`
	}
	if err := ctx.Bind(&request); err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request"})
	}
	input := services.FinalizeInput{Version: request.Version, ActualQty: request.ActualQty, LaborCost: request.LaborCost, OverheadCost: request.OverheadCost}
	for _, it := range request.Items {
		input.Items = append(input.Items, services.FinalizeItem{MaterialProductID: it.MaterialProductID, ActualQty: it.ActualQty})
	}
	order, err := c.service.FinalizeOrder(tenantID, bookID, id, input)
	if err != nil {
		return productionError(ctx, err)
	}
	return ctx.JSON(http.StatusOK, order)
}

// @Summary Cancel a draft production order
// @Tags Production
// @Accept json
// @Param X-TenantID header int true "Tenant ID"
// @Param id path int true "Order ID"
// @Param request body map[string]interface{} true "version"
// @Success 204
// @Router /production-orders/{id}/cancel [post]
// @Security OAuth2Password
func (c *ProductionController) cancelOrder(ctx echo.Context) error {
	tenantID, bookID, err := productionContext(ctx)
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}
	id, ok := productionID(ctx)
	if !ok {
		return nil
	}
	var request struct {
		Version int `json:"version"`
	}
	if err := ctx.Bind(&request); err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request"})
	}
	if err := c.service.CancelOrder(tenantID, bookID, id, request.Version); err != nil {
		return productionError(ctx, err)
	}
	return ctx.NoContent(http.StatusNoContent)
}

// @Summary Production report: cost per product and planned-vs-actual consumption per material
// @Tags Reports
// @Produce json
// @Param X-TenantID header int true "Tenant ID"
// @Param from query string false "YYYY-MM-DD (default: current Jalali month)"
// @Param to query string false "YYYY-MM-DD"
// @Success 200 {object} services.ProductionReport
// @Router /reports/production [get]
// @Security OAuth2Password
func (c *ProductionController) report(ctx echo.Context) error {
	tenantID, bookID, err := productionContext(ctx)
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}
	rng := services.DefaultRange(time.Now())
	if t, err := time.Parse("2006-01-02", ctx.QueryParam("from")); err == nil {
		rng.From = t
	}
	if t, err := time.Parse("2006-01-02", ctx.QueryParam("to")); err == nil {
		rng.To = t
	}
	report, err := c.service.Report(tenantID, bookID, rng)
	if err != nil {
		return productionError(ctx, err)
	}
	return ctx.JSON(http.StatusOK, report)
}
