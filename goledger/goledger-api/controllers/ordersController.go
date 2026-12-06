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

type OrdersController struct {
	service *services.OrderService
}

func (c *OrdersController) Initialize(router *echo.Group, db *gorm.DB) {
	c.service = services.NewOrderService(db)
	router.GET("", c.list)
	router.POST("", c.create)
	router.GET("/:id", c.get)
	router.PUT("/:id", c.update)
	router.POST("/:id/cancel", c.cancel)
	router.POST("/:id/convert-to-invoice", c.convert)
	router.POST("/:id/mark-converted", c.markConverted)
	router.DELETE("/:id/conversions/:invoice_id", c.undoConversion)
}

type orderVersionRequest struct {
	Version int `json:"version"`
}

type orderConversionRequest struct {
	Version   int       `json:"version"`
	InvoiceID uint64    `json:"invoice_id"`
	Quantity  []float64 `json:"quantities"`
}

func orderContext(ctx echo.Context) (int64, uint64, error) {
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

func orderID(ctx echo.Context) (uint64, error) {
	id, err := strconv.ParseUint(ctx.Param("id"), 10, 64)
	if err != nil || id == 0 {
		return 0, errors.New("invalid order id")
	}
	return id, nil
}

// @Summary List orders of the active book
// @Tags Orders
// @Produce json
// @Param X-TenantID header int true "Tenant ID"
// @Param type query string false "sale or purchase"
// @Param status query string false "new, in_progress, partially_delivered, completed, canceled"
// @Param person_id query int false "Person ID"
// @Success 200 {array} models.Order
// @Router /orders [get]
// @Security OAuth2Password
func (c *OrdersController) list(ctx echo.Context) error {
	tenantID, bookID, err := orderContext(ctx)
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}
	filter := services.OrderFilter{Type: ctx.QueryParam("type"), Status: ctx.QueryParam("status")}
	if personID, err := strconv.ParseUint(ctx.QueryParam("person_id"), 10, 64); err == nil {
		filter.PersonID = personID
	}
	orders, err := c.service.List(tenantID, bookID, filter)
	if err != nil {
		return ctx.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	return ctx.JSON(http.StatusOK, orders)
}

// @Summary Get an order with its lines
// @Tags Orders
// @Produce json
// @Param X-TenantID header int true "Tenant ID"
// @Param id path int true "Order ID"
// @Success 200 {object} models.Order
// @Router /orders/{id} [get]
// @Security OAuth2Password
func (c *OrdersController) get(ctx echo.Context) error {
	tenantID, _, err := orderContext(ctx)
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}
	id, err := orderID(ctx)
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}
	order, err := c.service.Get(tenantID, id)
	if err != nil {
		return c.orderError(ctx, err)
	}
	return ctx.JSON(http.StatusOK, order)
}

// @Summary Create an order
// @Tags Orders
// @Accept json
// @Produce json
// @Param X-TenantID header int true "Tenant ID"
// @Param order body models.Order true "Order"
// @Success 201 {object} models.Order
// @Router /orders [post]
// @Security OAuth2Password
func (c *OrdersController) create(ctx echo.Context) error {
	tenantID, bookID, err := orderContext(ctx)
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}
	var order models.Order
	if err := ctx.Bind(&order); err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": "invalid order"})
	}
	if err := c.service.Create(tenantID, bookID, &order); err != nil {
		return c.orderError(ctx, err)
	}
	return ctx.JSON(http.StatusCreated, order)
}

// @Summary Update an order (requires the version that was loaded)
// @Tags Orders
// @Accept json
// @Produce json
// @Param X-TenantID header int true "Tenant ID"
// @Param id path int true "Order ID"
// @Param order body models.Order true "Order"
// @Success 200 {object} models.Order
// @Failure 409 {object} map[string]string
// @Router /orders/{id} [put]
// @Security OAuth2Password
func (c *OrdersController) update(ctx echo.Context) error {
	tenantID, _, err := orderContext(ctx)
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}
	id, err := orderID(ctx)
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}
	var order models.Order
	if err := ctx.Bind(&order); err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": "invalid order"})
	}
	order.ID = id
	if err := c.service.Update(tenantID, &order); err != nil {
		return c.orderError(ctx, err)
	}
	return ctx.JSON(http.StatusOK, order)
}

// @Summary Cancel an order
// @Tags Orders
// @Accept json
// @Param X-TenantID header int true "Tenant ID"
// @Param id path int true "Order ID"
// @Param request body map[string]interface{} true "Loaded version"
// @Success 204
// @Router /orders/{id}/cancel [post]
// @Security OAuth2Password
func (c *OrdersController) cancel(ctx echo.Context) error {
	tenantID, _, err := orderContext(ctx)
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}
	id, err := orderID(ctx)
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}
	var request orderVersionRequest
	if err := ctx.Bind(&request); err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request"})
	}
	if err := c.service.Cancel(tenantID, id, request.Version); err != nil {
		return c.orderError(ctx, err)
	}
	return ctx.NoContent(http.StatusNoContent)
}

// @Summary Build a pre-filled invoice draft from an order (full or partial); nothing is saved
// @Tags Orders
// @Accept json
// @Produce json
// @Param X-TenantID header int true "Tenant ID"
// @Param id path int true "Order ID"
// @Param request body map[string]interface{} true "One quantity per order line, in line order"
// @Success 200 {object} models.Invoice
// @Router /orders/{id}/convert-to-invoice [post]
// @Security OAuth2Password
func (c *OrdersController) convert(ctx echo.Context) error {
	tenantID, _, err := orderContext(ctx)
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}
	id, err := orderID(ctx)
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}
	var request orderConversionRequest
	if err := ctx.Bind(&request); err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request"})
	}
	draft, err := c.service.DraftInvoice(tenantID, id, request.Quantity)
	if err != nil {
		return c.orderError(ctx, err)
	}
	return ctx.JSON(http.StatusOK, draft)
}

// @Summary Record that an invoice was created from the order (applies quantities and status)
// @Tags Orders
// @Accept json
// @Produce json
// @Param X-TenantID header int true "Tenant ID"
// @Param id path int true "Order ID"
// @Param request body map[string]interface{} true "Invoice ID, loaded version and quantities"
// @Success 200 {object} models.Order
// @Router /orders/{id}/mark-converted [post]
// @Security OAuth2Password
func (c *OrdersController) markConverted(ctx echo.Context) error {
	tenantID, _, err := orderContext(ctx)
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}
	id, err := orderID(ctx)
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}
	var request orderConversionRequest
	if err := ctx.Bind(&request); err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request"})
	}
	order, err := c.service.MarkConverted(tenantID, id, request.InvoiceID, request.Version, request.Quantity)
	if err != nil {
		return c.orderError(ctx, err)
	}
	return ctx.JSON(http.StatusOK, order)
}

func (c *OrdersController) orderError(ctx echo.Context, err error) error {
	switch {
	case errors.Is(err, gorm.ErrRecordNotFound):
		return ctx.JSON(http.StatusNotFound, map[string]string{"error": err.Error()})
	case errors.Is(err, services.ErrVersionConflict), errors.Is(err, services.ErrOrderNotEditable), errors.Is(err, services.ErrOrderNotConvertible):
		return ctx.JSON(http.StatusConflict, map[string]string{"error": err.Error()})
	case errors.Is(err, services.ErrInvalidOrder), errors.Is(err, services.ErrOrderConversionMismatch),
		errors.Is(err, services.ErrOrderConversionExceeds), errors.Is(err, services.ErrOrderNothingToConvert):
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}
	return ctx.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
}

// @Summary Undo the conversion of an order into one invoice (quantities return to the order)
// @Tags Orders
// @Produce json
// @Param X-TenantID header int true "Tenant ID"
// @Param id path int true "Order ID"
// @Param invoice_id path int true "Invoice ID"
// @Param version query int true "Loaded order version"
// @Success 200 {object} models.Order
// @Router /orders/{id}/conversions/{invoice_id} [delete]
// @Security OAuth2Password
func (c *OrdersController) undoConversion(ctx echo.Context) error {
	tenantID, _, err := orderContext(ctx)
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}
	id, err := orderID(ctx)
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}
	invoiceID, err := strconv.ParseUint(ctx.Param("invoice_id"), 10, 64)
	if err != nil || invoiceID == 0 {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": "invalid invoice id"})
	}
	version, _ := strconv.Atoi(ctx.QueryParam("version"))
	order, err := c.service.UndoConversion(tenantID, id, invoiceID, version)
	if err != nil {
		return c.orderError(ctx, err)
	}
	return ctx.JSON(http.StatusOK, order)
}
