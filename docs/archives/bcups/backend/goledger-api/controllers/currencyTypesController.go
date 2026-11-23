package controllers

import (
	"github.com/labstack/echo/v4"
	"goledger/goledger-api/localization"
	"goledger/goledger-api/response"
	"goledger/goledger-core/services"
	"gorm.io/gorm"
)

type CurrencyTypesController struct {
	currencyService *services.CurrencyTypeService
	localization    *localization.Localization
}

func (ct *CurrencyTypesController) Initialize(router *echo.Group, db *gorm.DB) {
	ct.currencyService = services.NewCurrencyTypeService(db)
	ct.localization = localization.NewLocalization()

	router.GET("/currency-types", ct.findAll)
}

// @Summary get supported currencies
// @Tags Commons
// @Accept json
// @Produce json
// @Param X-TenantID header int true "X-TenantID"
// @Success 200 {array} models.CurrencyTypes
// @Router /currency-types [get]
// @Security OAuth2Password
func (ct *CurrencyTypesController) findAll(ctx echo.Context) error {
	return response.NewSuccessResponseWithData(ctx, ct.currencyService.FindAll())
}
