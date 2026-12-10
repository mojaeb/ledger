package controllers

import (
	"errors"
	"github.com/labstack/echo/v4"
	"goledger/commons"
	"goledger/goledger-api/localization"
	"goledger/goledger-api/messages"
	"goledger/goledger-api/response"
	"goledger/goledger-core/dtos"
	"goledger/goledger-core/models"
	"goledger/goledger-core/services"
	"goledger/goledger-core/validators"
	"goledger/utils"
	"gorm.io/gorm"
	"net/http"
	"strings"
)

type SettingsController struct {
	settingService *services.SettingService
	invoiceConfigs *services.InvoiceConfigService
	logService     *services.UserLogService
	localization   *localization.Localization
}

func (sc *SettingsController) Initialize(router *echo.Group, db *gorm.DB) {
	sc.settingService = services.NewSettingService(db)
	sc.invoiceConfigs = services.NewInvoiceConfigService(db)
	sc.logService = services.NewUserLogService(db)
	sc.localization = localization.NewLocalization()
	router.POST("", sc.create)
	router.GET("/:id", sc.find)
	router.GET("", sc.loadForTenant)
	router.DELETE("/:id", sc.delete)
	router.PUT("/:id", sc.update)
	router.PUT("/:id/accounts", sc.updateAccounts)
	router.PUT("/:id/business", sc.updateBusinessProps)
	router.GET("/business", sc.getBusinessSetting)
	router.GET("/accounts", sc.getBusinessAccountsSetting)
	router.GET("/invoice-forms", sc.getInvoiceFormSettings)
	router.PUT("/invoice-forms", sc.updateInvoiceFormSettings)
	router.GET("/invoice-print-templates", sc.listInvoicePrintPresets)
	router.POST("/invoice-print-templates", sc.saveInvoicePrintPreset)
	router.PUT("/invoice-print-templates/:template_id", sc.saveInvoicePrintPreset)
	router.DELETE("/invoice-print-templates/:template_id", sc.deleteInvoicePrintPreset)
	router.POST("/invoice-print-templates/preview", sc.previewInvoicePrintPreset)

}

// @Summary Read invoice form settings for a document type
// @Tags Setting
// @Param invoice_type query int true "Invoice type"
// @Success 200 {object} commons.ApiResponse
// @Router /settings/invoice-forms [get]
// @Security OAuth2Password
func (sc *SettingsController) getInvoiceFormSettings(ctx echo.Context) error {
	tenantID, err := utils.ConvertInterfaceToInt(ctx.Get(tenantIdHeader))
	invoiceType, typeErr := utils.ConvertStringToInt(ctx.QueryParam("invoice_type"))
	if err != nil || typeErr != nil || invoiceType < int64(models.InvoiceTypeSale) || invoiceType > int64(models.InvoiceTypeReturnPurchase) {
		return response.NewBadRequest(ctx)
	}
	config, err := sc.invoiceConfigs.FirstByInvoiceType(models.InvoiceType(invoiceType), int(tenantID))
	if err != nil {
		return response.NewBadRequest(ctx, err)
	}
	return response.NewSuccessResponseWithData(ctx, services.InvoiceFormSettings{
		GoodsAccountCode: config.GoodsAccountCode, ServicesAccountCode: config.ServicesAccountCode,
		DiscountAccountCode: config.DiscountAccountCode, TaxAccountCode: config.TaxAccountCode,
		DecimalRoundType: config.DecimalRoundType, FooterMessage: config.FooterMessage,
	})
}

// @Summary Update invoice form settings for a document type
// @Tags Setting
// @Param invoice_type query int true "Invoice type"
// @Param settings body services.InvoiceFormSettings true "Form settings"
// @Success 204
// @Router /settings/invoice-forms [put]
// @Security OAuth2Password
func (sc *SettingsController) updateInvoiceFormSettings(ctx echo.Context) error {
	tenantID, err := utils.ConvertInterfaceToInt(ctx.Get(tenantIdHeader))
	invoiceType, typeErr := utils.ConvertStringToInt(ctx.QueryParam("invoice_type"))
	if err != nil || typeErr != nil || invoiceType < int64(models.InvoiceTypeSale) || invoiceType > int64(models.InvoiceTypeReturnPurchase) {
		return response.NewBadRequest(ctx)
	}
	var settings services.InvoiceFormSettings
	if err := ctx.Bind(&settings); err != nil {
		return response.NewBadRequest(ctx, err)
	}
	err = sc.invoiceConfigs.UpdateFormSettings(tenantID, models.InvoiceType(invoiceType), settings)
	if errors.Is(err, services.ErrInvoiceFormSettings) || errors.Is(err, gorm.ErrRecordNotFound) {
		return response.NewBadRequest(ctx, err)
	}
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError).SetInternal(err)
	}
	return ctx.NoContent(http.StatusNoContent)
}

// @Summary create settings
// @Tags Setting
// @Accept json
// @Produce json
// @Param X-TenantID header int true "X-TenantID"
// @Param Setting body Setting true "Setting"
// @Success 200 {object} Setting
// @Router /settings [post]
// @Security OAuth2Password
func (sc *SettingsController) create(ctx echo.Context) error {
	setting := models.Setting{}

	tenantId, err := utils.ConvertInterfaceToInt(ctx.Get(tenantIdHeader))
	setting.TenantId = tenantId
	if castErr := ctx.Bind(&setting); castErr != nil || (err != nil) {
		return response.NewBadRequest(ctx, castErr, err)
	}

	validator := validators.SettingValidator{}
	isValid, messages := validator.ValidateSetting(&setting)

	if !isValid {
		return response.NewBadRequestForValidation(ctx, messages)
	}

	s, err := sc.settingService.Create(setting)
	if err != nil {
		if strings.Contains(err.Error(), "duplicated") {
			return response.NewBadRequestWithMessage(ctx, localization.TenantDuplicated, true, err)
		}
		return response.NewBadRequest(ctx, err)
	}
	go sc.logService.CreateLog(int(tenantId), ctx.Get(authenticatedUser), actionTypes.CREATE, "create new setting for tenant", s)

	return response.NewSuccessResponseForCreate(ctx, s)
}

// @Summary find setting by id
// @Tags Setting
// @Accept json
// @Produce json
// @Param X-TenantID header int true "X-TenantID"
// @Param Id path int true "Id"
// @Success 200 {object} Setting
// @Router /settings/{id} [get]
// @Security OAuth2Password
func (sc *SettingsController) find(ctx echo.Context) error {
	id, err := utils.ConvertStringToInt(ctx.Param("id"))

	tenantId, tIdErr := utils.ConvertInterfaceToInt(ctx.Get(tenantIdHeader))

	if err != nil || (tIdErr != nil) {
		return response.NewBadRequest(ctx, err, tIdErr)
	}

	setting := sc.settingService.FindById(uint(id), int(tenantId))
	if setting.ID == 0 {
		return response.NewNotFoundError(ctx)
	}

	return response.NewSuccessResponseWithData(ctx, setting)
}

// @Summary delete settings
// @Tags Setting
// @Accept json
// @Param X-TenantID header int true "X-TenantID"
// @Param Id path int true "Id"
// @Produce json
// @Success 200 {object} Setting
// @Router /settings/{id} [delete]
// @Security OAuth2Password
func (sc *SettingsController) delete(ctx echo.Context) error {
	id, err := utils.ConvertStringToInt(ctx.Param("id"))

	tenantId, tIdErr := utils.ConvertInterfaceToInt(ctx.Get(tenantIdHeader))

	if err != nil || (tIdErr != nil) {
		return response.NewBadRequest(ctx, err, tIdErr)
	}

	setting := sc.settingService.FindById(uint(id), int(tenantId))
	if setting.ID == 0 {
		return response.NewNotFoundError(ctx)
	}
	count := sc.settingService.DeleteById(uint(id), int(tenantId))
	if count == 0 {
		return response.NewNotFoundError(ctx)
	}

	go sc.logService.CreateLog(int(tenantId), ctx.Get(authenticatedUser), actionTypes.DELETE, "remove tenant's settings", setting)

	return response.NewSuccessResponseForDelete(ctx)
}

// @Summary update settings
// @Tags Setting
// @Accept json
// @Param X-TenantID header int true "X-TenantID"
// @Param Id path int true "Id"
// @Param Setting body Setting true "Setting"
// @Produce json
// @Success 200 {object} Setting
// @Router /settings/{id} [put]
// @Security OAuth2Password
func (sc *SettingsController) update(ctx echo.Context) error {
	id, err := utils.ConvertStringToInt(ctx.Param("id"))

	tenantId, tIdErr := utils.ConvertInterfaceToInt(ctx.Get(tenantIdHeader))

	if err != nil || (tIdErr != nil) {
		return response.NewBadRequest(ctx, err, tIdErr)
	}

	setting := sc.settingService.FindById(uint(id), int(tenantId))
	if setting.ID == 0 {
		return response.NewNotFoundError(ctx)
	}
	if err := ctx.Bind(setting); err != nil {
		return response.NewBadRequest(ctx, err)
	}

	validator := validators.SettingValidator{}
	isValid, messages := validator.ValidateSetting(setting)

	if !isValid {
		return response.NewBadRequestForValidation(ctx, messages)
	}

	count := sc.settingService.Update(setting)
	if count == 0 {
		return response.NewNotFoundError(ctx)
	}

	go sc.logService.CreateLog(int(tenantId), ctx.Get(authenticatedUser), actionTypes.UPDATE, "update settings data", setting)

	return response.NewSuccessResponseForUpdate(ctx)
}

func (sc *SettingsController) updateBusinessProps(ctx echo.Context) error {
	id, err := utils.ConvertStringToInt(ctx.Param("id"))
	tenantId, tIdErr := utils.ConvertInterfaceToInt(ctx.Get(tenantIdHeader))

	if err != nil || (tIdErr != nil) {
		return response.NewBadRequest(ctx, err, tIdErr)
	}
	model := &dtos.UpdateSetting{}
	if err := ctx.Bind(model); err != nil {
		return response.NewBadRequest(ctx, err)
	}
	model.Id = uint64(id)
	model.TenantId = tenantId
	err = sc.settingService.UpdateBusinessProps(model)

	if err != nil {
		return ctx.JSON(http.StatusBadRequest,
			&commons.ApiResponse{
				Message: sc.localization.LoadMessage(ctx, err.Error()),
			},
		)
	}
	return ctx.JSON(http.StatusOK,
		&commons.ApiResponse{
			Message: sc.localization.LoadMessage(ctx, messages.SuccessUpdated),
		})
}

func (sc *SettingsController) updateAccounts(ctx echo.Context) error {
	id, err := utils.ConvertStringToInt(ctx.Param("id"))

	tenantId, tIdErr := utils.ConvertInterfaceToInt(ctx.Get(tenantIdHeader))

	if err != nil || (tIdErr != nil) {
		return response.NewBadRequest(ctx, err, tIdErr)
	}

	var model dtos.AccountCodesSettingDto
	if err := ctx.Bind(&model); err != nil {
		return response.NewBadRequest(ctx, err)
	}

	model.TenantId = tenantId
	model.Id = uint64(id)

	err = sc.settingService.UpdateAccountSetting(&model)
	if err != nil {
		return ctx.JSON(http.StatusBadRequest,
			&commons.ApiResponse{
				Message: sc.localization.LoadMessage(ctx, err.Error()),
			},
		)
	}
	return ctx.JSON(http.StatusOK,
		&commons.ApiResponse{
			Message: sc.localization.LoadMessage(ctx, messages.SuccessUpdated),
		})
}

// @Summary delete settings
// @Tags Setting
// @Param X-TenantID header int true "X-TenantID"
// @Success 200 {object} Setting
// @Router /settings [get]
// @Security OAuth2Password
func (sc *SettingsController) loadForTenant(ctx echo.Context) error {
	tenantId, err := utils.ConvertInterfaceToInt(ctx.Get(tenantIdHeader))

	if err != nil {
		return response.NewBadRequest(ctx, err)
	}

	setting, err := sc.settingService.FindByTenantId(uint(tenantId))
	if err != nil {
		return response.NewBadRequest(ctx, err)
	}

	return response.NewSuccessResponseWithData(ctx, setting)
}

func (sc *SettingsController) getBusinessSetting(ctx echo.Context) error {
	tenantId, err := utils.ConvertInterfaceToInt(ctx.Get(tenantIdHeader))

	if err != nil {
		return response.NewBadRequest(ctx, err)
	}

	setting, err := sc.settingService.FindBusinessByTenantId(uint(tenantId))
	if err != nil {
		return response.NewBadRequest(ctx, err)
	}

	return response.NewSuccessResponseWithData(ctx, setting)
}

func (sc *SettingsController) getBusinessAccountsSetting(ctx echo.Context) error {
	tenantId, err := utils.ConvertInterfaceToInt(ctx.Get(tenantIdHeader))

	if err != nil {
		return response.NewBadRequest(ctx, err)
	}

	setting, err := sc.settingService.FindBusinessAccountsByTenantId(uint(tenantId))
	if err != nil {
		return response.NewBadRequest(ctx, err)
	}

	return response.NewSuccessResponseWithData(ctx, setting)
}
