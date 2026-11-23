package controllers

import (
	"github.com/labstack/echo/v4"
	"goledger/commons"
	"goledger/goledger-api/localization"
	"goledger/goledger-api/middlewares"
	"goledger/goledger-api/response"
	"goledger/goledger-core/models"
	"goledger/goledger-core/services"
	"goledger/goledger-core/validators"
	"goledger/utils"
	"gorm.io/gorm"
	"net/http"
	"strings"
)

type ExtraAccountTypesController struct {
	service    *services.ExtraAccountTypeService
	logService *services.UserLogService
}

type RequestDTO struct {
	AccountIds []int64 `json:"account_ids"`
}

func (ac *ExtraAccountTypesController) Initialize(router *echo.Group, db *gorm.DB) {
	ac.service = services.NewExtraAccountTypeService(db)
	ac.logService = services.NewUserLogService(db)

	router.POST("", ac.create)
	router.GET("/:id", ac.find)
	router.PUT("/:id", ac.update)
	router.DELETE("/:id", ac.delete)
	router.POST("/:id/accounts", ac.addAccounts)
	router.PUT("/:id/accounts", ac.updateAccounts)
	router.DELETE("/:id/accounts", ac.removeAccounts)
	router.GET("/:id/accounts", ac.accounts, middlewares.PaginationMiddleware, middlewares.OrderingMiddleware, middlewares.FilteringMiddlerware)
	router.GET("/:id/extra-accounts", ac.extraAccounts, middlewares.PaginationMiddleware, middlewares.OrderingMiddleware, middlewares.FilteringMiddlerware)
	router.GET("", ac.findAll, middlewares.PaginationMiddleware, middlewares.OrderingMiddleware, middlewares.FilteringMiddlerware)

}

// @Summary create extra account type
// @Tags ExtraAccountType
// @ExtraAccountType
// @Accept json
// @Produce json
// @Schema ExtraAccountType
// @Param X-TenantID header int true "X-TenantID"
// @Param ExtraAccountType body ExtraAccountType true "ExtraAccountType"
// @Success 200 {object} ExtraAccountType
// @Router /extra-account-types [post]
// @Security OAuth2Password
func (ac *ExtraAccountTypesController) create(context echo.Context) error {

	tenantId, tenantParseError := utils.ConvertInterfaceToInt(context.Get(tenantIdHeader))

	if tenantParseError != nil {
		return response.NewBadRequest(context, tenantParseError)
	}

	valdator := validators.ExtraAccountTypeValidator{}

	accountType := models.ExtraAccountType{}
	accountType.TenantId = tenantId

	if err := context.Bind(&accountType); err != nil {
		return response.NewBadRequest(context, err)
	}

	isValid, messages := valdator.ValidateExtraTypeAccount(&accountType)

	if !isValid {
		return response.NewBadRequestForValidation(context, messages)
	}

	a, err := ac.service.Create(accountType)
	if err != nil {
		return response.NewBadRequestWithDatabaseLocalizeError(context, "account_types_", err)
	}

	return response.NewSuccessResponseForCreate(context, a)
}

// @Summary list accounts for an extra account type
// @Tags ExtraAccountType
// @ID
// @Accept json
// @Produce json
// @Param X-TenantID header int true "X-TenantID"
// @Param Id path int true "Id"
// @Success 200 {object} ExtraAccountType
// @Router /extra-account-types/{id}/accounts [get]
// @Security OAuth2Password
func (ac *ExtraAccountTypesController) find(context echo.Context) error {
	id, err := utils.ConvertStringToInt(context.Param("id"))

	tenantId, tIdErr := utils.ConvertInterfaceToInt(context.Get(tenantIdHeader))

	if err != nil || (tIdErr != nil) {
		return response.NewBadRequest(context, err, tIdErr)
	}
	accountType, err := ac.service.FindById(uint(id), int(tenantId))
	if err != nil || accountType.ID == 0 {
		return response.NewNotFoundError(context)
	}
	return response.NewSuccessResponseWithData(context, accountType)
}

// @Summary update a extra account type by id
// @Tags ExtraAccountType
// @ID
// @Accept json
// @Produce json
// @Param X-TenantID header int true "X-TenantID"
// @Param Id path int true "Id"
// @Param ExtraAccountType body ExtraAccountType true "ExtraAccountType"
// @Success 200 {object} ExtraAccountType
// @Router /extra-account-types/{id} [put]
// @Security OAuth2Password
func (ac *ExtraAccountTypesController) update(context echo.Context) error {
	id, err := utils.ConvertStringToInt(context.Param("id"))

	tenantId, tenantIdParseError := utils.ConvertInterfaceToInt(context.Get(tenantIdHeader))
	if err != nil || (tenantIdParseError != nil) {
		return response.NewBadRequest(context, err, tenantIdParseError)
	}

	accountType, err := ac.service.FindById(uint(id), int(tenantId))
	if err != nil {
		return response.NewBadRequest(context, err)
	}

	mainCode := accountType.Code

	if er := context.Bind(accountType); er != nil {
		return response.NewBadRequest(context, er)
	}

	valdator := validators.ExtraAccountTypeValidator{}
	isValid, messages := valdator.ValidateExtraTypeAccount(accountType)

	if !isValid {
		return response.NewBadRequestForValidation(context, messages)
	}

	if ac.service.ExtraAccountsCount(uint(id), int(tenantId)) > 0 && mainCode != accountType.Code {
		return response.NewBadRequestWithMessage(context, localization.CodeIsNotUpdatable, true)
	}
	accountType.TenantId = tenantId
	a, err := ac.service.Update(*accountType)
	if err != nil {
		return response.NewBadRequestWithDatabaseLocalizeError(context, "account_types_", err)
	}
	return response.NewSuccessResponseForUpdate(context, a)
}

// @Summary get all extra account types
// @Tags ExtraAccountType
// @Success 200 {array} ExtraAccountType
// @Param X-TenantID header int true "X-TenantID"
// @Param page query int false "page"
// @Param perPage query int false "perPage"
// @Param perPage query int false "perPage"
// @Param orderBy query string false "orderBy"
// @Param filters query string false "filters"
// @Router /extra-account-types [get]
// @Security OAuth2Password
func (ac *ExtraAccountTypesController) findAll(context echo.Context) error {

	tenantId, err := utils.ConvertInterfaceToInt(context.Get(tenantIdHeader))
	if err != nil {
		return response.NewBadRequest(context)
	}
	orderBy := context.Get("orderBy").(*commons.Ordering)
	filtering := context.Get("filters").(*[]commons.Filtering)

	accountId := 0

	accountIdStr := context.QueryParam("accountId")
	if accountIdStr != "" {
		id, err := utils.ConvertStringToInt(accountIdStr)
		if err != nil {
			return response.NewBadRequest(context, err)
		}
		accountId = int(id)
	}

	result := ac.service.FindAll(
		int(tenantId),
		context.Get("page").(uint),
		context.Get("perPage").(uint),
		orderBy,
		filtering, accountId)

	message := ""
	l := localization.NewLocalization()
	if len(result) == 0 {
		message = l.LoadMessage(context, localization.ObjectListIsEmpty)
	} else {
		message = l.LoadMessage(context, localization.ObjectFound)
	}
	return context.JSON(http.StatusOK, commons.ApiResponse{
		Data:         result,
		ResponseCode: commons.RESP_CODE_OK,
		Message:      message})
}

// @Summary delete extra account type
// @Tags ExtraAccountType
// @ID
// @Param X-TenantID header int true "X-TenantID"
// @Param Id path int true "Id"
// @Accept json
// @Produce json
// @Success 200 {object} ExtraAccountType
// @Router /extra-account-types/{id} [delete]
// @Security OAuth2Password
func (ac *ExtraAccountTypesController) delete(context echo.Context) error {
	id, err := utils.ConvertStringToInt(context.Param("id"))

	tenantId, tenantIdParseError := utils.ConvertInterfaceToInt(context.Get(tenantIdHeader))
	if err != nil || (tenantIdParseError != nil) {
		return response.NewBadRequest(context, err, tenantIdParseError)
	}

	accountType, err := ac.service.FindById(uint(id), int(tenantId))
	if err != nil || accountType.ID == 0 {
		return response.NewNotFoundError(context)
	}
	if ac.service.ExtraAccountsCount(uint(id), int(tenantId)) > 0 {
		return response.NewBadRequestWithMessage(context, localization.CantDelete, true)
	}
	count := ac.service.Delete(int(id), uint(tenantId))

	if count == 0 {
		return response.NewNotFoundError(context)
	}
	return response.NewSuccessResponseForDelete(context)
}

// @Summary add account to extra account type
// @Tags ExtraAccountType
// @Param Id path int true "Id"
// @Param X-TenantID header int true "X-TenantID"
// @Param RequestDTO body RequestDTO true "RequestDTO"
// @ID
// @Accept json
// @Produce json
// @Success 200 {object} RequestDTO
// @Router /extra-account-types/{id}/accounts [post]
// @Security OAuth2Password
func (ac *ExtraAccountTypesController) addAccounts(context echo.Context) error {
	return ac.manageAccounts(context)
}

// @Summary remove accounts from extra account type
// @Tags ExtraAccountType
// @ID
// @Accept json
// @Param X-TenantID header int true "X-TenantID"
// @Param Id path int true "Id"
// @Param RequestDTO body RequestDTO true "RequestDTO"
// @Produce json
// @Success 200 {object} RequestDTO
// @Router /extra-account-types/{id}/accounts [delete]
// @Security OAuth2Password
func (ac *ExtraAccountTypesController) removeAccounts(context echo.Context) error {
	return ac.manageAccounts(context)
}

// @Summary update accounts
// @Tags ExtraAccountType
// @Accept json
// @Param X-TenantID header int true "X-TenantID"
// @Param Id path int true "Id"
// @Param RequestDTO body RequestDTO true "RequestDTO"
// @Produce json
// @Success 200 {object} RequestDTO
// @Router /extra-account-types/{id}/accounts [put]
// @Security OAuth2Password
func (ac *ExtraAccountTypesController) updateAccounts(context echo.Context) error {
	return ac.manageAccounts(context)
}

func (ac *ExtraAccountTypesController) manageAccounts(context echo.Context) error {
	method := strings.ToUpper(strings.TrimSpace(context.Request().Method))
	id, err := utils.ConvertStringToInt(context.Param("id"))

	tenantId, tenantIdParseError := utils.ConvertInterfaceToInt(context.Get(tenantIdHeader))

	if err != nil || (tenantIdParseError != nil) {
		return response.NewBadRequest(context, err, tenantIdParseError)
	}
	//	service := ac.service
	request := RequestDTO{}
	if err := context.Bind(&request); err != nil {
		return response.NewBadRequest(context, err)
	}

	if method == http.MethodPost {

		err = ac.service.AddAccount(uint(id), int(tenantId), request.AccountIds)
		if err != nil {
			return response.NewBadRequest(context, err)
		}
		go ac.logService.CreateLog(int(tenantId), context.Get(authenticatedUser), actionTypes.CREATE, "add accounts to extra account type", request.AccountIds)
		return response.NewSuccessResponseForCreate(context, nil)

	} else if method == http.MethodDelete {

		err = ac.service.RemoveAccount(uint(id), int(tenantId), request.AccountIds)
		if err != nil {
			return response.NewBadRequest(context, err)
		}
		go ac.logService.CreateLog(int(tenantId), context.Get(authenticatedUser), actionTypes.DELETE, "remove accounts from extra account type relations", request.AccountIds)
		return response.NewSuccessResponseForDelete(context)

	} else if method == http.MethodPut {

		err = ac.service.UpdateAccount(uint(id), int(tenantId), request.AccountIds)
		if err != nil {
			return response.NewBadRequest(context, err)
		}
		go ac.logService.CreateLog(int(tenantId), context.Get(authenticatedUser), actionTypes.UPDATE, "update accounts from extra account type relations", request.AccountIds)
		return response.NewSuccessResponseForUpdate(context)

	}

	return response.NewBadRequest(context)
}

// @Summary list extra accounts for an extra account type
// @Tags ExtraAccountType
// @ID
// @Accept json
// @Produce json
// @Param Id path int true "Id"
// @Param X-TenantID header int true "X-TenantID"
// @Param page query int false "page"
// @Param perPage query int false "perPage"
// @Param orderBy query string false "orderBy"
// @Param filters query string false "filters"
// @Success 200 {array} Account
// @Router /extra-account-types/{id}/extra-accounts [get]
// @Security OAuth2Password
func (ac *ExtraAccountTypesController) accounts(c echo.Context) error {
	id, err := utils.ConvertStringToInt(c.Param("id"))

	l := localization.NewLocalization()
	tenantId, err := utils.ConvertInterfaceToInt(c.Get(tenantIdHeader))
	if err != nil {
		return c.JSON(400, commons.ApiResponse{Data: nil,
			Message: l.LoadMessage(c, localization.BadRequest)})
	}
	orderBy := c.Get("orderBy").(*commons.Ordering)
	filtering := c.Get("filters").(*[]commons.Filtering)

	result := ac.service.GetAccounts(
		int(id),
		int(tenantId),
		c.Get("page").(uint),
		c.Get("perPage").(uint),
		orderBy,
		filtering,
	)

	return response.NewSuccessResponseWithData(c, result)
}

// @Summary Get a extra account type by id
// @Tags ExtraAccountType
// @ID
// @Accept json
// @Produce json
// @Param Id path int true "Id"
// @Param X-TenantID header int true "X-TenantID"
// @Param page query int false "page"
// @Param perPage query int false "perPage"
// @Param orderBy query string false "orderBy"
// @Param filters query string false "filters"
// @Success 200 {array} ExtraAccount
// @Router /extra-account-types/{id} [get]
// @Security OAuth2Password
func (ac *ExtraAccountTypesController) extraAccounts(c echo.Context) error {
	id, err := utils.ConvertStringToInt(c.Param("id"))

	l := localization.NewLocalization()
	tenantId, err := utils.ConvertInterfaceToInt(c.Get(tenantIdHeader))
	if err != nil {
		return c.JSON(400, commons.ApiResponse{Data: nil,
			Message: l.LoadMessage(c, localization.BadRequest)})
	}
	orderBy := c.Get("orderBy").(*commons.Ordering)
	filtering := c.Get("filters").(*[]commons.Filtering)

	result := ac.service.GetExtraAccounts(
		int(id),
		int(tenantId),
		c.Get("page").(uint),
		c.Get("perPage").(uint),
		orderBy,
		filtering,
	)

	return response.NewSuccessResponseWithData(c, result)
}
