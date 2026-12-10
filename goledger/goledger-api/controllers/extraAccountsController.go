package controllers

import (
	"fmt"
	"github.com/labstack/echo/v4"
	"goledger/commons"
	"goledger/config"
	"goledger/goledger-api/localization"
	"goledger/goledger-api/middlewares"
	"goledger/goledger-api/response"
	"goledger/goledger-core/dtos"
	"goledger/goledger-core/error_messages"
	"goledger/goledger-core/models"
	"goledger/goledger-core/services"
	"goledger/goledger-core/validators"
	"goledger/utils"
	"gorm.io/gorm"
	"net/http"
	"strconv"
)

type ExtraAccountsController struct {
	service      *services.ExtraAccountService
	logService   *services.UserLogService
	localization *localization.Localization
}

/*
* Initialize the Controller
* It will create new instance of ExtraAccountService and then
* will create routes for CRUD
 */
func (ac *ExtraAccountsController) Initialize(router *echo.Group, db *gorm.DB) {
	ac.service = services.NewExtraAccountService(db)
	ac.logService = services.NewUserLogService(db)
	ac.localization = localization.NewLocalization()

	router.POST("", ac.create)
	router.GET("", ac.findAll, middlewares.PaginationMiddleware, middlewares.OrderingMiddleware, middlewares.FilteringMiddlerware)
	router.GET("/:id/accounts", ac.accounts, middlewares.PaginationMiddleware, middlewares.OrderingMiddleware, middlewares.FilteringMiddlerware)
	router.GET("/:id", ac.find)
	router.PUT("/:id", ac.update)
	router.DELETE("/:id", ac.delete)
	router.POST("/search", ac.findAll, middlewares.PaginationMiddleware, middlewares.OrderingMiddleware, middlewares.FilteringMiddlerware)
	router.GET("/find-by-type", ac.findByType)
	router.POST("/create-by-excel", ac.createByExcel, middlewares.ExcelUploadMiddleware)
}

// @Summary create new ExtraAccount
// @Tags ExtraAccount
// @Accept json
// @Produce json
// @Param X-TenantID header int true "X-TenantID"
// @Param ExtraAccount body ExtraAccount true "ExtraAccount"
// @Success 200 {object} ExtraAccount
// @Router /extra-accounts [post]
// @Security OAuth2Password
func (ac *ExtraAccountsController) create(c echo.Context) error {
	account := models.ExtraAccount{}
	accountDto := dtos.ExtraAccountDTO{}
	validator := validators.ExtraAccountValidator{}

	tenantId, tIdErr := utils.ConvertInterfaceToInt(c.Get(tenantIdHeader))
	if err := c.Bind(&accountDto); err != nil || (tIdErr != nil) {
		utils.Log("error", err)
		return c.JSON(
			http.StatusBadRequest,
			commons.ApiResponse{
				Message:      ac.localization.LoadMessage(c, localization.BadRequest),
				ResponseCode: commons.RESP_CODE_UNKNOWN_ERROR,
			})
	}

	account.TenantId = tenantId
	ac.service.MapDtoToExtraAccount(&account, accountDto)

	isValid, messages := validator.ValidateExtraAccount(&accountDto)
	if !isValid {
		return response.NewBadRequestForValidation(c, messages)
	}

	result, err := ac.service.Create(account, accountDto.Code)

	if err != nil {
		return c.JSON(
			http.StatusBadRequest,
			commons.ApiResponse{
				Message:      ac.localization.LoadMessage(c, err.Error()),
				ResponseCode: commons.RESP_EXTRA_ACCOUNT_ALREADY_EXISTS,
			})
	}

	go ac.logService.CreateLog(int(tenantId), c.Get(authenticatedUser), actionTypes.CREATE, "created extra account .", result)
	return c.JSON(
		http.StatusCreated,
		commons.ApiResponse{
			Message:      ac.localization.LoadMessage(c, localization.SuccessCreated),
			ResponseCode: commons.RESP_CODE_OK,
			Data:         result,
		})

}

// @Summary find extra account by id
// @Tags ExtraAccount
// @Accept json
// @Produce json
// @Param X-TenantID header int true "X-TenantID"
// @Param Id path int true "Id"
// @Success 200 {object} ExtraAccount
// @Router /extra-accounts/{id} [get]
// @Security OAuth2Password
func (ac *ExtraAccountsController) find(c echo.Context) error {
	id, err := utils.ConvertStringToInt(c.Param("id"))

	tenantId, tIdParseErr := utils.ConvertInterfaceToInt(c.Get(tenantIdHeader))
	if err != nil || (tIdParseErr != nil) {
		return c.JSON(
			http.StatusBadRequest,
			commons.ApiResponse{
				Data:         nil,
				Message:      ac.localization.LoadMessage(c, localization.BadRequest),
				ResponseCode: commons.RESP_CODE_UNKNOWN_ERROR,
			})
	}

	account := ac.service.FindById(uint64(id), int(tenantId))
	if account.ID != uint64(id) {
		return c.JSON(
			http.StatusNotFound,
			commons.ApiResponse{
				Data:         nil,
				Message:      ac.localization.LoadMessage(c, localization.NotFound),
				ResponseCode: commons.RESP_CODE_NOTFOUND,
			})
	}
	return c.JSON(
		http.StatusOK,
		commons.ApiResponse{
			Data:         account,
			Message:      ac.localization.LoadMessage(c, localization.ObjectFound),
			ResponseCode: commons.RESP_CODE_OK,
		})
}

// @Summary find extra account by Type
// @Tags ExtraAccount
// @Accept json
// @Produce json
// @Param X-TenantID header int true "X-TenantID"
// @Success 200 {object} []ExtraAccount
// @Router /extra-accounts/find-by-type [get]
// @Security OAuth2Password
func (ac *ExtraAccountsController) findByType(c echo.Context) error {

	tenantId, tIdParseErr := utils.ConvertInterfaceToInt(c.Get(tenantIdHeader))
	if tIdParseErr != nil {
		return c.JSON(
			http.StatusBadRequest,
			commons.ApiResponse{
				Data:         nil,
				Message:      ac.localization.LoadMessage(c, localization.BadRequest),
				ResponseCode: commons.RESP_CODE_UNKNOWN_ERROR,
			})
	}

	filter := c.QueryParam("filter")
	accountType := c.QueryParam("type")
	if c.QueryParams().Has("cursor") {
		cursor, err := strconv.ParseUint(c.QueryParam("cursor"), 10, 64)
		if err != nil {
			return echo.NewHTTPError(http.StatusBadRequest, "invalid cursor")
		}
		items, nextCursor, err := ac.service.FindByTypePage(filter, accountType, uint64(tenantId), cursor)
		if err != nil {
			return echo.NewHTTPError(http.StatusInternalServerError).SetInternal(err)
		}
		page := struct {
			Items      []models.ExtraAccount `json:"items"`
			NextCursor string                `json:"next_cursor,omitempty"`
		}{Items: items}
		if nextCursor != 0 {
			page.NextCursor = strconv.FormatUint(nextCursor, 10)
		}
		return c.JSON(http.StatusOK, commons.ApiResponse{Data: page, ResponseCode: commons.RESP_CODE_OK})
	}
	result := ac.service.FindByType(filter, accountType, uint64(tenantId))

	return c.JSON(
		http.StatusOK,
		commons.ApiResponse{
			Data:         result,
			Message:      ac.localization.LoadMessage(c, localization.ObjectFound),
			ResponseCode: commons.RESP_CODE_OK,
		})
}

// @Summary update ExtraAccount
// @Tags ExtraAccount
// @Accept json
// @Produce json
// @Param X-TenantID header int true "X-TenantID"
// @Param Id path int true "Id"
// @Param ExtraAccount body ExtraAccount true "ExtraAccount"
// @Success 200 {object} ExtraAccount
// @Router /extra-accounts/{id} [put]
// @Security OAuth2Password
func (ac *ExtraAccountsController) update(c echo.Context) error {
	id, err := utils.ConvertStringToInt(c.Param("id"))
	validator := validators.ExtraAccountValidator{}

	tenantId, tIdParseErr := utils.ConvertInterfaceToInt(c.Get(tenantIdHeader))
	if err != nil || (tIdParseErr != nil) {
		return c.JSON(400, commons.ApiResponse{Data: nil,
			Message: ac.localization.LoadMessage(c, localization.BadRequest)})
	}

	account := ac.service.FindById(uint64(id), int(tenantId))
	accountDto := dtos.ExtraAccountDTO{}
	if account.ID == 0 {
		return c.JSON(
			http.StatusNotFound,
			commons.ApiResponse{Message: ac.localization.LoadMessage(c, localization.NotFound)})
	}

	if err = c.Bind(&accountDto); err != nil {
		utils.Log("error", err.Error())
		return c.JSON(
			http.StatusBadRequest,
			commons.ApiResponse{Message: ac.localization.LoadMessage(c, localization.BadRequest)})
	}

	isValid, messages := validator.ValidateExtraAccount(&accountDto)

	if !isValid {
		return response.NewBadRequestForValidation(c, messages)
	}

	ac.service.MapDtoToExtraAccount(account, accountDto)

	if account != nil && ac.service.GetTransactionsCount(account) > 0 {
		mainCode := fmt.Sprintf("%d", account.Code)
		code := mainCode[config.ExtraAccountTypeCodeLength:]

		if code != accountDto.Code {
			return response.NewConflictWithMessage(c, localization.ExtraAccountCodeIsNotUpdateableWithTransactions, true)
		}
	}
	if account != nil {
		account.TenantId = tenantId
	}
	result, err := ac.service.Update(account, accountDto.Code)
	if result != nil && result.ID != 0 && err == nil {
		go ac.logService.CreateLog(int(tenantId), c.Get(authenticatedUser), actionTypes.UPDATE, "updated extra account .", result)
		return response.NewSuccessResponseForUpdate(c, result)
	}
	msg := localization.GetLocalizedDatabaseError(c, err, "extra_accounts_")
	return c.JSON(http.StatusBadRequest,
		commons.ApiResponse{
			Message: ac.localization.LoadMessage(c, localization.BadRequest),
			Data:    msg,
		})
}

// @Summary delete ExtraAccount
// @Tags ExtraAccount
// @Accept json
// @Produce json
// @Param X-TenantID header int true "X-TenantID"
// @Param Id path int true "Id"
// @Success 200 {object} ExtraAccount
// @Router /extra-accounts/{id} [delete]
// @Security OAuth2Password
func (ac *ExtraAccountsController) delete(c echo.Context) error {
	id, err := utils.ConvertStringToInt(c.Param("id"))

	tenantId, tIdParseErr := utils.ConvertInterfaceToInt(c.Get(tenantIdHeader))
	if err != nil || (tIdParseErr != nil) {
		return c.JSON(400, commons.ApiResponse{Data: nil,
			Message: ac.localization.LoadMessage(c, localization.BadRequest)})
	}
	err = ac.service.DeleteById(uint64(id), int(tenantId), nil)
	if err != nil {
		return c.JSON(http.StatusBadRequest,
			commons.ApiResponse{
				Data: nil, Message: ac.localization.LoadMessage(c, err.Error()),
			})
	}
	return c.JSON(
		http.StatusOK,
		commons.ApiResponse{Message: ac.localization.LoadMessage(c, localization.SuccessDeleted)})
}

// @Summary find all ExtraAccounts
// @Tags ExtraAccount
// @Accept json
// @Produce json
// @Param X-TenantID header int true "X-TenantID"
// @Param page query int false "page"
// @Param perPage query int false "perPage"
// @Param orderBy query string false "orderBy"
// @Param filters query string false "filters"
// @Success 200 {array} ExtraAccount
// @Router /extra-accounts [get]
// @Security OAuth2Password
func (ac *ExtraAccountsController) findAll(c echo.Context) error {

	tenantId, err := utils.ConvertInterfaceToInt(c.Get(tenantIdHeader))
	if err != nil {
		return c.JSON(400, commons.ApiResponse{Data: nil,
			Message: ac.localization.LoadMessage(c, localization.BadRequest)})
	}
	orderBy := c.Get("orderBy").(*commons.Ordering)
	filtering := c.Get("filters").(*[]commons.Filtering)

	output := c.QueryParam("output")
	result := ac.service.FindAll(
		int(tenantId),
		c.Get("page").(uint),
		c.Get("perPage").(uint),
		orderBy,
		filtering,
		output == excelFile,
	)

	message := ""
	data := result.Data.(*[]models.ExtraAccount)
	if len(*data) == 0 && data != nil {
		message = ac.localization.LoadMessage(c, localization.ObjectListIsEmpty)
	} else {
		message = ac.localization.LoadMessage(c, localization.ObjectFound)
	}

	if output != "" {

		if output == excelFile {

			report, err := ac.service.GetExcelReport(*data, tenantId)

			if err != nil {
				return c.JSON(http.StatusInternalServerError, commons.ApiResponse{
					Message:         ac.localization.LoadMessage(c, err.Error()),
					OriginalMessage: err.Error(),
				})

			} else {

				writeContextBinaryHeaders(c, "extra-accounts", xlsx)
				c.Response().Write(report)
				return nil
			}
		}
	}

	return c.JSON(http.StatusOK, commons.ApiResponse{
		Data:         result.Data,
		Pagination:   result.Pagination,
		OrderBy:      result.OrderBy,
		Filters:      result.Filters,
		ResponseCode: commons.RESP_CODE_OK,
		Message:      message})
}

// @Summary get accounts related to extra account's type
// @Tags ExtraAccount
// @Accept json
// @Produce json
// @Param X-TenantID header int true "X-TenantID"
// @Param X-Id path int true "Id"
// @Param page query int false "page"
// @Param perPage query int false "perPage"
// @Param orderBy query string false "orderBy"
// @Param filters query string false "filters"
// @Param ExtraAccount body ExtraAccount true "ExtraAccount"
// @Success 200 {object} ExtraAccount
// @Router /extra-accounts/{id}/accounts [get]
// @Security OAuth2Password
func (ac *ExtraAccountsController) accounts(c echo.Context) error {
	id, err := utils.ConvertStringToInt(c.Param("id"))

	tenantId, err := utils.ConvertInterfaceToInt(c.Get(tenantIdHeader))
	if err != nil {
		return c.JSON(400, commons.ApiResponse{Data: nil,
			Message: ac.localization.LoadMessage(c, localization.BadRequest)})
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

func (ac *ExtraAccountsController) createByExcel(c echo.Context) error {

	file, err := c.FormFile("accountsFile")

	if err != nil {
		return c.JSON(http.StatusBadRequest, commons.ApiResponse{
			Message: ac.localization.LoadMessage(c, error_messages.FileIsEmpty),
		})
	}

	tenantId, err := utils.ConvertInterfaceToInt(c.Get(tenantIdHeader))
	if err != nil {
		utils.Log("error", err)
		return c.JSON(
			http.StatusBadRequest,
			commons.ApiResponse{
				Message:      ac.localization.LoadMessage(c, localization.BadRequest),
				ResponseCode: commons.RESP_CODE_UNKNOWN_ERROR,
			})
	}

	keyStr := c.QueryParam("extraAccountTypeKey")

	if keyStr == "" {

		return c.JSON(http.StatusBadRequest, commons.ApiResponse{
			Message:      ac.localization.LoadMessage(c, error_messages.ExtraAccountKeyIsRequired),
			ResponseCode: http.StatusBadRequest,
		})
	}

	if c.QueryParam("preview") == "true" {
		accounts, err := ac.service.PreviewExcelFile(file, keyStr, tenantId)
		if err != nil {
			return c.JSON(http.StatusBadRequest, commons.ApiResponse{
				Message: ac.localization.LoadMessage(c, err.Error()),
			})
		}
		return c.JSON(http.StatusOK, commons.ApiResponse{Data: accounts})
	}

	err = ac.service.CreateByExcelFile(file, keyStr, tenantId)

	if err != nil {
		return c.JSON(
			http.StatusBadRequest,
			commons.ApiResponse{
				Message: ac.localization.LoadMessage(c, err.Error()),
			})
	}

	return c.JSON(
		http.StatusOK,
		commons.ApiResponse{
			Message:      ac.localization.LoadMessage(c, localization.SuccessCreated),
			ResponseCode: http.StatusOK,
		})

}
