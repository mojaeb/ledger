package controllers

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/labstack/echo/v4"
	"goledger/goledger-core/models"
	"goledger/goledger-core/services"
	"goledger/utils"
	"gorm.io/gorm"
)

type PriceLevelsController struct {
	service *services.PriceLevelService
}

func (c *PriceLevelsController) Initialize(levelRouter, productRouter *echo.Group, db *gorm.DB) {
	c.service = services.NewPriceLevelService(db)
	levelRouter.GET("", c.list)
	levelRouter.POST("", c.create)
	levelRouter.PUT("/:id", c.update)
	levelRouter.DELETE("/:id", c.delete)
	productRouter.GET("/:id/prices", c.productPrices)
	productRouter.PUT("/:id/prices", c.setProductPrices)
}

// @Summary List price levels
// @Tags PriceLevel
// @Produce json
// @Param X-TenantID header int true "Tenant ID"
// @Success 200 {array} models.PriceLevel
// @Router /price-levels [get]
// @Security OAuth2Password
func (c *PriceLevelsController) list(ctx echo.Context) error {
	tenantID, err := utils.ConvertInterfaceToInt(ctx.Get(tenantIdHeader))
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": "invalid tenant"})
	}
	levels, err := c.service.List(tenantID)
	if err != nil {
		return ctx.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	return ctx.JSON(http.StatusOK, levels)
}

// @Summary Create a price level
// @Tags PriceLevel
// @Accept json
// @Produce json
// @Param X-TenantID header int true "Tenant ID"
// @Param level body models.PriceLevel true "Price level"
// @Success 201 {object} models.PriceLevel
// @Router /price-levels [post]
// @Security OAuth2Password
func (c *PriceLevelsController) create(ctx echo.Context) error {
	tenantID, err := utils.ConvertInterfaceToInt(ctx.Get(tenantIdHeader))
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": "invalid tenant"})
	}
	var level models.PriceLevel
	if err := ctx.Bind(&level); err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": "invalid price level"})
	}
	level.ID = 0
	if err := c.service.Save(tenantID, &level); err != nil {
		return c.priceLevelError(ctx, err)
	}
	return ctx.JSON(http.StatusCreated, level)
}

// @Summary Update a price level
// @Tags PriceLevel
// @Accept json
// @Produce json
// @Param X-TenantID header int true "Tenant ID"
// @Param id path int true "Price level ID"
// @Param level body models.PriceLevel true "Price level"
// @Success 200 {object} models.PriceLevel
// @Router /price-levels/{id} [put]
// @Security OAuth2Password
func (c *PriceLevelsController) update(ctx echo.Context) error {
	tenantID, err := utils.ConvertInterfaceToInt(ctx.Get(tenantIdHeader))
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": "invalid tenant"})
	}
	id, err := strconv.ParseUint(ctx.Param("id"), 10, 64)
	if err != nil || id == 0 {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": "invalid price level id"})
	}
	var level models.PriceLevel
	if err := ctx.Bind(&level); err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": "invalid price level"})
	}
	level.ID = id
	if err := c.service.Save(tenantID, &level); err != nil {
		return c.priceLevelError(ctx, err)
	}
	return ctx.JSON(http.StatusOK, level)
}

// @Summary Delete a price level
// @Tags PriceLevel
// @Param X-TenantID header int true "Tenant ID"
// @Param id path int true "Price level ID"
// @Success 204
// @Router /price-levels/{id} [delete]
// @Security OAuth2Password
func (c *PriceLevelsController) delete(ctx echo.Context) error {
	tenantID, err := utils.ConvertInterfaceToInt(ctx.Get(tenantIdHeader))
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": "invalid tenant"})
	}
	id, err := strconv.ParseUint(ctx.Param("id"), 10, 64)
	if err != nil || id == 0 {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": "invalid price level id"})
	}
	if err := c.service.Delete(tenantID, id); err != nil {
		return c.priceLevelError(ctx, err)
	}
	return ctx.NoContent(http.StatusNoContent)
}

// @Summary Get prices for a product
// @Tags Product
// @Param X-TenantID header int true "Tenant ID"
// @Param id path int true "Product ID"
// @Success 200 {array} models.ProductPrice
// @Router /products/{id}/prices [get]
// @Security OAuth2Password
func (c *PriceLevelsController) productPrices(ctx echo.Context) error {
	return c.readProductPrices(ctx)
}

// @Summary Replace prices for a product
// @Tags Product
// @Accept json
// @Param X-TenantID header int true "Tenant ID"
// @Param id path int true "Product ID"
// @Param prices body []models.ProductPrice true "Prices by level"
// @Success 200 {array} models.ProductPrice
// @Router /products/{id}/prices [put]
// @Security OAuth2Password
func (c *PriceLevelsController) setProductPrices(ctx echo.Context) error {
	tenantID, err := utils.ConvertInterfaceToInt(ctx.Get(tenantIdHeader))
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": "invalid tenant"})
	}
	productID, err := strconv.ParseUint(ctx.Param("id"), 10, 64)
	if err != nil || productID == 0 {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": "invalid product id"})
	}
	var prices []models.ProductPrice
	if err := json.NewDecoder(ctx.Request().Body).Decode(&prices); err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": "invalid product prices"})
	}
	if err := c.service.SetProductPrices(tenantID, productID, prices); err != nil {
		return c.priceLevelError(ctx, err)
	}
	return c.readProductPrices(ctx)
}

func (c *PriceLevelsController) readProductPrices(ctx echo.Context) error {
	tenantID, err := utils.ConvertInterfaceToInt(ctx.Get(tenantIdHeader))
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": "invalid tenant"})
	}
	productID, err := strconv.ParseUint(ctx.Param("id"), 10, 64)
	if err != nil || productID == 0 {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": "invalid product id"})
	}
	prices, err := c.service.ProductPrices(tenantID, productID)
	if err != nil {
		return c.priceLevelError(ctx, err)
	}
	return ctx.JSON(http.StatusOK, prices)
}

func (c *PriceLevelsController) priceLevelError(ctx echo.Context, err error) error {
	if errors.Is(err, services.ErrInvalidPriceLevel) || errors.Is(err, services.ErrInvalidProductPrice) || errors.Is(err, services.ErrTooManyPriceLevels) {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return ctx.JSON(http.StatusNotFound, map[string]string{"error": err.Error()})
	}
	return ctx.JSON(http.StatusConflict, map[string]string{"error": err.Error()})
}
