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

type InventoryOpsController struct {
	service *services.InventoryOpsService
}

func (c *InventoryOpsController) Initialize(router *echo.Group, db *gorm.DB) {
	c.service = services.NewInventoryOpsService(db)
	router.GET("/transfers", c.listTransfers)
	router.POST("/transfers", c.createTransfer)
	router.POST("/transfers/:id/receive", c.receiveTransfer)
	router.GET("/consignments", c.listConsignments)
	router.POST("/consignments", c.createConsignment)
	router.POST("/consignments/:id/return", c.returnConsignment)
	router.GET("/stock-takes", c.listStockTakes)
	router.POST("/stock-takes", c.createStockTake)
	router.POST("/stock-takes/:id/finalize", c.finalizeStockTake)
	router.POST("/expense-goods", c.expenseGoods)
}

type opsVersionRequest struct {
	Version    int       `json:"version"`
	Quantities []float64 `json:"quantities"`
}

type expenseGoodsRequest struct {
	WarehouseID uint64                 `json:"warehouse_id"`
	DateTime    *time.Time             `json:"date_time"`
	Description string                 `json:"description"`
	Lines       []expenseGoodsLineItem `json:"lines"`
}

type expenseGoodsLineItem struct {
	ProductID uint64  `json:"product_id"`
	Quantity  float64 `json:"quantity"`
}

func opsContext(ctx echo.Context) (int64, uint64, error) {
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

func opsError(ctx echo.Context, err error) error {
	switch {
	case errors.Is(err, gorm.ErrRecordNotFound):
		return ctx.JSON(http.StatusNotFound, map[string]string{"error": err.Error()})
	case errors.Is(err, services.ErrVersionConflict), errors.Is(err, services.ErrStockTakeFinalized):
		return ctx.JSON(http.StatusConflict, map[string]string{"error": err.Error()})
	case errors.Is(err, services.ErrTransferInvalid), errors.Is(err, services.ErrTransferInsufficientStock),
		errors.Is(err, services.ErrConsignmentInvalid), errors.Is(err, services.ErrConsignmentReturnExceeds),
		errors.Is(err, services.ErrConsignmentNothingToReturn), errors.Is(err, services.ErrStockTakeInvalid),
		errors.Is(err, services.ErrSheetTypeNotConfigured):
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}
	return ctx.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
}

func opsID(ctx echo.Context) (uint64, error) {
	id, err := strconv.ParseUint(ctx.Param("id"), 10, 64)
	if err != nil || id == 0 {
		return 0, errors.New("invalid id")
	}
	return id, nil
}

// @Summary List warehouse transfers
// @Tags Inventory
// @Produce json
// @Param X-TenantID header int true "Tenant ID"
// @Param status query string false "sent or received"
// @Success 200 {array} models.WarehouseTransfer
// @Router /inventory-ops/transfers [get]
// @Security OAuth2Password
func (c *InventoryOpsController) listTransfers(ctx echo.Context) error {
	tenantID, bookID, err := opsContext(ctx)
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}
	list, err := c.service.ListTransfers(tenantID, bookID, ctx.QueryParam("status"))
	if err != nil {
		return opsError(ctx, err)
	}
	return ctx.JSON(http.StatusOK, list)
}

// @Summary Create a warehouse transfer (issues the goods from the source warehouse)
// @Tags Inventory
// @Accept json
// @Produce json
// @Param X-TenantID header int true "Tenant ID"
// @Param transfer body models.WarehouseTransfer true "Transfer"
// @Success 201 {object} models.WarehouseTransfer
// @Router /inventory-ops/transfers [post]
// @Security OAuth2Password
func (c *InventoryOpsController) createTransfer(ctx echo.Context) error {
	tenantID, bookID, err := opsContext(ctx)
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}
	var transfer models.WarehouseTransfer
	if err := ctx.Bind(&transfer); err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request"})
	}
	if err := c.service.CreateTransfer(tenantID, bookID, &transfer); err != nil {
		return opsError(ctx, err)
	}
	return ctx.JSON(http.StatusCreated, transfer)
}

// @Summary Receive a transfer into the destination warehouse
// @Tags Inventory
// @Accept json
// @Produce json
// @Param X-TenantID header int true "Tenant ID"
// @Param id path int true "Transfer ID"
// @Param request body map[string]interface{} true "Loaded version"
// @Success 200 {object} models.WarehouseTransfer
// @Router /inventory-ops/transfers/{id}/receive [post]
// @Security OAuth2Password
func (c *InventoryOpsController) receiveTransfer(ctx echo.Context) error {
	tenantID, bookID, err := opsContext(ctx)
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}
	id, err := opsID(ctx)
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}
	var request opsVersionRequest
	if err := ctx.Bind(&request); err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request"})
	}
	transfer, err := c.service.ReceiveTransfer(tenantID, bookID, id, request.Version)
	if err != nil {
		return opsError(ctx, err)
	}
	return ctx.JSON(http.StatusOK, transfer)
}

// @Summary List consignments
// @Tags Inventory
// @Produce json
// @Param X-TenantID header int true "Tenant ID"
// @Param direction query string false "in or out"
// @Param status query string false "open, partially_returned, returned"
// @Success 200 {array} models.Consignment
// @Router /inventory-ops/consignments [get]
// @Security OAuth2Password
func (c *InventoryOpsController) listConsignments(ctx echo.Context) error {
	tenantID, bookID, err := opsContext(ctx)
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}
	list, err := c.service.ListConsignments(tenantID, bookID, ctx.QueryParam("direction"), ctx.QueryParam("status"))
	if err != nil {
		return opsError(ctx, err)
	}
	return ctx.JSON(http.StatusOK, list)
}

// @Summary Register a consignment (outside the main accounts)
// @Tags Inventory
// @Accept json
// @Produce json
// @Param X-TenantID header int true "Tenant ID"
// @Param consignment body models.Consignment true "Consignment"
// @Success 201 {object} models.Consignment
// @Router /inventory-ops/consignments [post]
// @Security OAuth2Password
func (c *InventoryOpsController) createConsignment(ctx echo.Context) error {
	tenantID, bookID, err := opsContext(ctx)
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}
	var consignment models.Consignment
	if err := ctx.Bind(&consignment); err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request"})
	}
	if err := c.service.CreateConsignment(tenantID, bookID, &consignment); err != nil {
		return opsError(ctx, err)
	}
	return ctx.JSON(http.StatusCreated, consignment)
}

// @Summary Return consigned goods (one quantity per line)
// @Tags Inventory
// @Accept json
// @Produce json
// @Param X-TenantID header int true "Tenant ID"
// @Param id path int true "Consignment ID"
// @Param request body map[string]interface{} true "Loaded version and quantities"
// @Success 200 {object} models.Consignment
// @Router /inventory-ops/consignments/{id}/return [post]
// @Security OAuth2Password
func (c *InventoryOpsController) returnConsignment(ctx echo.Context) error {
	tenantID, bookID, err := opsContext(ctx)
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}
	id, err := opsID(ctx)
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}
	var request opsVersionRequest
	if err := ctx.Bind(&request); err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request"})
	}
	consignment, err := c.service.ReturnConsignment(tenantID, bookID, id, request.Version, request.Quantities)
	if err != nil {
		return opsError(ctx, err)
	}
	return ctx.JSON(http.StatusOK, consignment)
}

// @Summary List stock takes
// @Tags Inventory
// @Produce json
// @Param X-TenantID header int true "Tenant ID"
// @Success 200 {array} models.StockTake
// @Router /inventory-ops/stock-takes [get]
// @Security OAuth2Password
func (c *InventoryOpsController) listStockTakes(ctx echo.Context) error {
	tenantID, bookID, err := opsContext(ctx)
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}
	list, err := c.service.ListStockTakes(tenantID, bookID)
	if err != nil {
		return opsError(ctx, err)
	}
	return ctx.JSON(http.StatusOK, list)
}

// @Summary Create a stock take (draft with the counted quantities)
// @Tags Inventory
// @Accept json
// @Produce json
// @Param X-TenantID header int true "Tenant ID"
// @Param stockTake body models.StockTake true "Stock take"
// @Success 201 {object} models.StockTake
// @Router /inventory-ops/stock-takes [post]
// @Security OAuth2Password
func (c *InventoryOpsController) createStockTake(ctx echo.Context) error {
	tenantID, bookID, err := opsContext(ctx)
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}
	var stockTake models.StockTake
	if err := ctx.Bind(&stockTake); err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request"})
	}
	if err := c.service.CreateStockTake(tenantID, bookID, &stockTake); err != nil {
		return opsError(ctx, err)
	}
	return ctx.JSON(http.StatusCreated, stockTake)
}

// @Summary Finalize a stock take: books surplus and shortage
// @Tags Inventory
// @Accept json
// @Produce json
// @Param X-TenantID header int true "Tenant ID"
// @Param id path int true "Stock take ID"
// @Param request body map[string]interface{} true "Loaded version"
// @Success 200 {object} models.StockTake
// @Router /inventory-ops/stock-takes/{id}/finalize [post]
// @Security OAuth2Password
func (c *InventoryOpsController) finalizeStockTake(ctx echo.Context) error {
	tenantID, bookID, err := opsContext(ctx)
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}
	id, err := opsID(ctx)
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}
	var request opsVersionRequest
	if err := ctx.Bind(&request); err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request"})
	}
	stockTake, err := c.service.FinalizeStockTake(tenantID, bookID, id, request.Version)
	if err != nil {
		return opsError(ctx, err)
	}
	return ctx.JSON(http.StatusOK, stockTake)
}

// @Summary Expense goods for internal consumption (journal comes from the configured sheet type)
// @Tags Inventory
// @Accept json
// @Produce json
// @Param X-TenantID header int true "Tenant ID"
// @Param request body map[string]interface{} true "Warehouse and lines"
// @Success 201 {object} models.InventorySheet
// @Router /inventory-ops/expense-goods [post]
// @Security OAuth2Password
func (c *InventoryOpsController) expenseGoods(ctx echo.Context) error {
	tenantID, bookID, err := opsContext(ctx)
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}
	var request expenseGoodsRequest
	if err := ctx.Bind(&request); err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request"})
	}
	lines := make([]services.TransferQty, 0, len(request.Lines))
	for _, l := range request.Lines {
		lines = append(lines, services.TransferQty{ProductID: l.ProductID, Quantity: l.Quantity})
	}
	sheet, err := c.service.ExpenseGoods(tenantID, bookID, request.WarehouseID, request.DateTime, request.Description, lines)
	if err != nil {
		return opsError(ctx, err)
	}
	return ctx.JSON(http.StatusCreated, sheet)
}
