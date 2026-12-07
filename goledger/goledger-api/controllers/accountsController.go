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
	"gopkg.in/jeevatkm/go-model.v1"
	"gorm.io/gorm"
	"net/http"
	"strconv"
	"strings"
)

type AccountsController struct {
	service      *services.AccountService
	logService   *services.UserLogService
	localization *localization.Localization
}

type (
	//lint:ignore U1000 referenced by the account extra-account-type Swagger request schema.
	accountTypesIdDTO struct {
		AccountTypeIds []int64 `json:"account_type_ids"`
	}
	AccountExtraAccount = models.ExtraAccountType
)

/*
* Initialize the Controller
* It will create new instance of AccountService and then
* will create routes for CRUD
 */
func (ac *AccountsController) Initialize(router *echo.Group, db *gorm.DB) {
	ac.service = services.NewAccountService(db)
	ac.logService = services.NewUserLogService(db)
	ac.localization = localization.NewLocalization()

	router.POST("", ac.create)
	router.GET("", ac.findAll, middlewares.PaginationMiddleware, middlewares.OrderingMiddleware, middlewares.FilteringMiddlerware)
	router.GET("/:id", ac.find)

	router.PUT("/:id", ac.update)
	router.DELETE("/:id", ac.delete)
	router.POST("/:id/extra-account-types", ac.addExtraAccountTypes)
	router.PUT("/:id/extra-account-types", ac.updateExtraAccountTypes)
	router.DELETE("/:id/extra-account-types", ac.removeExtraAccountTypes)
	router.GET("/:id/extra-account-types", ac.getExtraAccountTypes, middlewares.PaginationMiddleware, middlewares.OrderingMiddleware, middlewares.FilteringMiddlerware)
	router.GET("/:id/extra-accounts", ac.getExtraAccounts, middlewares.PaginationMiddleware, middlewares.OrderingMiddleware, middlewares.FilteringMiddlerware)
	router.POST("/search", ac.findAll, middlewares.PaginationMiddleware, middlewares.OrderingMiddleware, middlewares.FilteringMiddlerware)
}

// @Summary create new account
// @Tags Account
// @Accept json
// @Produce json
// @Param X-TenantID header int true "X-TenantID"
// @Param Account body Account true "Account"
// @Success 200 {object} Account
// @Router /accounts [post]
// @Security OAuth2Password
func (ac *AccountsController) create(c echo.Context) error {
	accountDto := dtos.AccountDTO{}
	account := models.Account{}
	validator := validators.AccountValidator{}
	tenantId, tenantParseError := utils.ConvertInterfaceToInt(c.Get(tenantIdHeader))
	if err := c.Bind(&accountDto); err != nil || (tenantParseError != nil) {
		utils.Log("error", utils.GetErrorMessages(err, tenantParseError))
		return c.JSON(
			http.StatusBadRequest,
			commons.ApiResponse{
				Message:      ac.localization.LoadMessage(c, localization.BadRequest),
				ResponseCode: commons.RESP_CODE_UNKNOWN_ERROR,
			})
	}
	model.Copy(&account, accountDto)

	isValid, message, _ := validator.ValidateAccount(accountDto)
	if !isValid {
		return response.NewBadRequestForValidation(c, message)
	}
	ac.service.MapDtoToAccount(&account, accountDto)
	result, err := ac.service.Create(account, accountDto.Code, tenantId)
	if result != nil && result.ID != 0 && err == nil {
		go ac.logService.CreateLog(int(tenantId), c.Get(authenticatedUser), actionTypes.CREATE, "created account", result)
		return c.JSON(
			http.StatusCreated,
			commons.ApiResponse{
				Message:      ac.localization.LoadMessage(c, localization.SuccessCreated),
				ResponseCode: commons.RESP_CODE_OK,
				Data:         result,
			})

	} else {

		return response.NewBadRequestWithDatabaseLocalizeError(c, "accounts_", err)
	}
}

// @Summary find account by id
// @Tags Account
// @ID
// @Accept json
// @Produce json
// @Param X-TenantID header int true "X-TenantID"
// @Param Id path int true "Id"
// @Success 200 {object} Account
// @Router /accounts/{id} [get]
// @Security OAuth2Password
func (ac *AccountsController) find(c echo.Context) error {
	id, err := utils.ConvertStringToInt(c.Param("id"))

	tenantId, tenantParseError := utils.ConvertInterfaceToInt(c.Get(tenantIdHeader))
	if err != nil || (tenantParseError != nil) {
		return c.JSON(
			http.StatusBadRequest,
			commons.ApiResponse{
				Data:         nil,
				Message:      utils.GetErrorMessages(err, tenantParseError),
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

// @Summary update account by id
// @Tags Account
// @ID
// @Accept json
// @Produce json
// @Success 200 {object} Account
// @Param X-TenantID header int true "X-TenantID"
// @Param Id path int true "Id"
// @Param Account body Account true "Account"
// @Router /accounts/{id} [put]
// @Security OAuth2Password
func (ac *AccountsController) update(c echo.Context) error {
	id, err := utils.ConvertStringToInt(c.Param("id"))
	//a := models.Account{}
	tenantId, tenantParseError := utils.ConvertInterfaceToInt(c.Get(tenantIdHeader))
	if err != nil || (tenantParseError != nil) {
		return c.JSON(400,
			commons.ApiResponse{Data: nil, Message: utils.GetErrorMessages(err, tenantParseError)})
	}
	account := ac.service.LoadWithoutRelations(uint(id), int(tenantId))
	accountDto := dtos.AccountDTO{}

	if account.ID == 0 {
		return response.NewNotFoundError(c)
	}

	if account.IsDefault {
		return response.NewConflictWithMessage(c, localization.UpdateDefaultAccountError, true)
	}
	mainCode := fmt.Sprintf("%d", account.Code)
	delimiter := config.AccountGroupCodeLength

	if account.IsRoot == false || account.Level > config.RootAccountLevel {
		delimiter = config.RootAccountCodeLength + config.AccountGroupCodeLength
	}

	mainCode = mainCode[delimiter:]

	if err = c.Bind(&accountDto); err != nil {
		utils.Log("error", err.Error())
		return c.JSON(http.StatusBadRequest, commons.ApiResponse{Message: ac.localization.LoadMessage(c, localization.BadRequest)})
	}

	//account.ParentID = a.ParentID
	//if err = c.Bind(account); err != nil {
	//	utils.Log("error", err.Error())
	//	return c.JSON(http.StatusBadRequest, commons.ApiResponse{Message: ac.localization.LoadMessage(c, localization.BadRequest)})
	//}

	validator := validators.AccountValidator{}

	isValid, message, _ := validator.ValidateAccount(accountDto)
	if !isValid {
		return response.NewBadRequestForValidation(c, message)
	}

	if (ac.service.ChildrenCount(uint(id), int(tenantId)) > 0) && (accountDto.Code != mainCode || accountDto.Name != account.Name) {
		return response.NewBadRequestWithMessage(c, localization.UpdateRootAccountError, true)
	}

	if (ac.service.TransactionsCount(uint(id), int(tenantId)) > 0) && (accountDto.Code != mainCode || accountDto.Name != account.Name) {

		return response.NewConflictWithMessage(c, localization.AccountHasTransactionErrorForUpdate, true)
	}

	ac.service.MapDtoToAccount(account, accountDto)

	result, err := ac.service.Update(account, accountDto.Code, tenantId)

	if result != nil && result.ID != 0 && err == nil {
		go ac.logService.CreateLog(int(tenantId), c.Get(authenticatedUser), actionTypes.UPDATE, "updated account .", result)
		return response.NewSuccessResponseForUpdate(c, result)
	}

	return response.NewBadRequestWithDatabaseLocalizeError(c, "accounts_", err)
}

// @Summary remove account
// @Tags Account
// @ID
// @Accept json
// @Produce json
// @Success 200 {object} Account
// @Param X-TenantID header int true "X-TenantID"
// @Param Id path int true "Id"
// @Router /accounts/{id} [delete]
// @Security OAuth2Password
func (ac *AccountsController) delete(c echo.Context) error {
	id, err := utils.ConvertStringToInt(c.Param("id"))

	tenantId, tenantParseError := utils.ConvertInterfaceToInt(c.Get(tenantIdHeader))
	if err != nil || (tenantParseError != nil) {
		return c.JSON(http.StatusBadRequest, commons.ApiResponse{
			Data: nil, Message: utils.GetErrorMessages(err, tenantParseError),
		})
	}
	// fetch account
	/*	a := ac.service.FindById(uint64(id), int(tenantId))
		// prevent to delete default account .
		if a.ID != 0 && a.IsDefault {
			return c.JSON(http.StatusNotAcceptable, commons.ApiResponse{
				Message:      ac.localization.LoadMessage(c, localization.DefaultAccountDeleteError),
				ResponseCode: http.StatusNotAcceptable,
			})
		}*/

	//if ac.service.ChildrenCount(uint(id), int(tenantId)) > 0 {
	//	return response.NewBadRequestWithMessage(c, localization.ParentAccountHasChildrenError, true)
	//}
	//
	//if ac.service.TransactionsCount(uint(id), int(tenantId)) > 0 {
	//	return response.NewBadRequestWithMessage(c, localization.AccountHasTransactionError, true)
	//}

	err = ac.service.DeleteById(uint64(id), int(tenantId))
	if err != nil {
		return c.JSON(http.StatusBadRequest, commons.ApiResponse{
			Message: ac.localization.LoadMessage(c, err.Error()),
		})
	}
	return c.JSON(http.StatusOK, commons.ApiResponse{Message: ac.localization.LoadMessage(c, localization.SuccessDeleted)})
}

// @Summary get all accounts
// @Description Get a extra account type item
// @Tags Account
// @ID
// @Param X-TenantID header int true "X-TenantID"
// @Param page query int false "page"
// @Param perPage query int false "perPage"
// @Param orderBy query string false "orderBy"
// @Param filters query string false "filters"
// @Success 200 {array} Account
// @Router /accounts [get]
// @Security OAuth2Password
func (ac *AccountsController) findAll(c echo.Context) error {
	fmt.Println("inside accounts controller")
	tenantId, err := utils.ConvertInterfaceToInt(c.Get(tenantIdHeader))
	if err != nil {
		return c.JSON(http.StatusBadRequest, commons.ApiResponse{Data: nil,
			Message: ac.localization.LoadMessage(c, localization.BadRequest)})
	}

	isPaginateStr := c.QueryParam("ignorePagination")
	if isPaginateStr != "" {
		isPaginate, isPaginateErr := strconv.ParseBool(isPaginateStr)
		if isPaginateErr != nil {
			return response.NewBadRequest(c, isPaginateErr)
		}
		if isPaginate {
			isRoot := c.QueryParam("is_root")
			return response.NewSuccessResponseWithData(c, ac.service.FindAllWithoutPagination(int(tenantId), isRoot))
		} else {
			return ac.paginateAccounts(c, tenantId)
		}
	}

	return ac.paginateAccounts(c, tenantId)
}

func (ac *AccountsController) paginateAccounts(c echo.Context, tenantId int64) error {
	orderBy := c.Get("orderBy").(*commons.Ordering)
	filtering := c.Get("filters").(*[]commons.Filtering)

	or := false
	orParamStr := c.QueryParam("or")
	if orParamStr != "" {
		checkOr, err := strconv.ParseBool(orParamStr)
		if err == nil {
			or = checkOr
		}
	}

	result := ac.service.FindAll(
		int(tenantId),
		c.Get("page").(uint),
		c.Get("perPage").(uint),
		orderBy,
		filtering,
		or,
	)
	message := ""
	data := result.Data.(*[]models.Account)
	if len(*data) == 0 {
		message = ac.localization.LoadMessage(c, localization.ObjectListIsEmpty)
	} else {
		message = ac.localization.LoadMessage(c, localization.ObjectFound)
	}
	return c.JSON(http.StatusOK, commons.ApiResponse{
		Data:         result.Data,
		Pagination:   result.Pagination,
		OrderBy:      result.OrderBy,
		Filters:      result.Filters,
		ResponseCode: commons.RESP_CODE_OK,
		Message:      message})
}

// @Summary add extra account type to account
// @Description Get a extra account type item
// @Tags Account
// @ID
// @Accept json
// @Produce json
// @Param X-TenantID header int true "X-TenantID"
// @Param accountTypesIdDTO body accountTypesIdDTO true "accountTypesIdDTO"
// @Success 200 {object} accountTypesIdDTO
// @Router /accounts/{id}/extra-account-types [post]
// @Security OAuth2Password
func (ac *AccountsController) addExtraAccountTypes(ctx echo.Context) error {
	return ac.manageExtraAccountsTypes(ctx)
}

// @Summary remove extra account types
// @Tags Account
// @ID
// @Accept json
// @Produce json
// @Param X-TenantID header int true "X-TenantID"
// @Param accountTypesIdDTO body accountTypesIdDTO true "accountTypesIdDTO"
// @Success 200 {object} accountTypesIdDTO
// @Router /accounts/{id}/extra-account-types [delete]
// @Security OAuth2Password
func (ac *AccountsController) removeExtraAccountTypes(ctx echo.Context) error {
	return ac.manageExtraAccountsTypes(ctx)
}

// @Summary update extra account types
// @Tags Account
// @Accept json
// @Produce json
// @Param X-TenantID header int true "X-TenantID"
// @Param accountTypesIdDTO body accountTypesIdDTO true "accountTypesIdDTO"
// @Success 200 {object} accountTypesIdDTO
// @Router /accounts/{id}/extra-account-types [put]
// @Security OAuth2Password
func (ac *AccountsController) updateExtraAccountTypes(ctx echo.Context) error {
	return ac.manageExtraAccountsTypes(ctx)
}

func (ac *AccountsController) manageExtraAccountsTypes(c echo.Context) error {
	accountId, err := utils.ConvertStringToInt(c.Param("id"))

	method := strings.ToUpper(strings.TrimSpace(c.Request().Method))

	tenantId, tenantParseError := utils.ConvertInterfaceToInt(c.Get(tenantIdHeader))
	if err != nil || (tenantParseError != nil) {
		return c.JSON(
			http.StatusBadRequest,
			commons.ApiResponse{
				Data:         nil,
				Message:      ac.localization.LoadMessage(c, localization.BadRequest),
				ResponseCode: commons.RESP_CODE_UNKNOWN_ERROR,
			})
	}

	if accountId <= 0 {
		return c.JSON(
			http.StatusBadRequest,
			commons.ApiResponse{
				Data:         nil,
				Message:      ac.localization.LoadMessage(c, error_messages.AccountNotFound),
				ResponseCode: commons.RESP_ACCOUNT_NOTFOUND,
			})
	}
	var request dtos.ExtraAccountTypeIdsDto
	err = c.Bind(&request)
	if err != nil || request.ExtraAccountTypeIds == nil {
		return c.JSON(
			http.StatusBadRequest,
			commons.ApiResponse{
				Data:         nil,
				Message:      ac.localization.LoadMessage(c, localization.BadRequest),
				ResponseCode: commons.RESP_CODE_UNKNOWN_ERROR,
			})
	}

	//var request = make(map[string][]interface{})
	//body, err := ioutil.ReadAll(c.Request().Body)

	//jsonError := json.Unmarshal([]byte(string(body)), &request)
	//if err != nil || jsonError != nil {
	//	return c.JSON(
	//		http.StatusBadRequest,
	//		commons.ApiResponse{
	//			Data:         nil,
	//			Message:      ac.localization.LoadMessage(c, localization.BadRequest),
	//			ResponseCode: commons.RESP_CODE_UNKNOWN_ERROR,
	//		})
	//}

	msg := ""
	if method == http.MethodPost {

		err = ac.service.AddExtraAccountType(uint64(accountId), int(tenantId), request.ExtraAccountTypeIds)
		go ac.logService.CreateLog(int(tenantId), c.Get(authenticatedUser), actionTypes.CREATE, "add extra account type to account", request)
		msg = ac.localization.LoadMessage(c, localization.SuccessCreated)

	} else if method == http.MethodDelete {

		err = ac.service.RemoveExtraAccountType(uint64(accountId), int(tenantId), request.ExtraAccountTypeIds)
		go ac.logService.CreateLog(int(tenantId), c.Get(authenticatedUser), actionTypes.CREATE, "remove account's extra account types", request)
		msg = ac.localization.LoadMessage(c, localization.SuccessDeleted)

	} else if method == http.MethodPut {

		errorsList := ac.service.UpdateExtraAccountType(uint64(accountId), int(tenantId), request.ExtraAccountTypeIds)
		if errorsList == nil {
			go ac.logService.CreateLog(int(tenantId), c.Get(authenticatedUser), actionTypes.UPDATE, "update account's extra account types", request)
			msg = ac.localization.LoadMessage(c, localization.SuccessUpdated)
		} else {
			return response.GetErrorsArrayLocalizedResponse(c, "accounts_", errorsList)
		}

	}
	if err != nil {
		return c.JSON(http.StatusBadRequest, commons.ApiResponse{Data: nil,
			Message: ac.localization.LoadMessage(c, localization.BadRequest)})
	}
	return c.JSON(http.StatusOK, commons.ApiResponse{Data: nil,
		Message: msg})
}

// @Summary get extra accounts of account
// @Tags Account
// @ID
// @Accept json
// @Produce json
// @Param X-TenantID header int true "X-TenantID"
// @Param Id path int true "path"
// @Success 200 {array} ExtraAccount
// @Router /accounts/{id}/extra-accounts [get]
// @Security OAuth2Password
func (ac *AccountsController) getExtraAccounts(context echo.Context) error {

	id, idErr := utils.ConvertStringToInt(context.Param("id"))
	tenantId, err := utils.ConvertInterfaceToInt(context.Get(tenantIdHeader))
	if err != nil || idErr != nil {
		return response.NewBadRequest(context, err, idErr)
	}
	orderBy := context.Get("orderBy").(*commons.Ordering)
	filtering := context.Get("filters").(*[]commons.Filtering)

	result := ac.service.GetExtraAccounts(
		int(tenantId),
		int(id),
		context.Get("page").(uint),
		context.Get("perPage").(uint),
		orderBy,
		filtering,
	)

	return response.NewSuccessResponseWithData(context, result)
}

// @Summary get extra account types of account
// @Tags Account
// @ID
// @Accept json
// @Produce json
// @Param X-TenantID header int true "X-TenantID"
// @Param Id path int true "Id"
// @Success 200 {array} ExtraAccountType
// @Router /accounts/{id}/extra-account-types [get]
// @Security OAuth2Password
func (ac *AccountsController) getExtraAccountTypes(context echo.Context) error {

	id, idErr := utils.ConvertStringToInt(context.Param("id"))
	tenantId, err := utils.ConvertInterfaceToInt(context.Get(tenantIdHeader))
	if err != nil || idErr != nil {
		return response.NewBadRequest(context, err, idErr)
	}
	orderBy := context.Get("orderBy").(*commons.Ordering)
	filtering := context.Get("filters").(*[]commons.Filtering)

	result := ac.service.GetExtraAccountTypes(
		int(tenantId),
		int(id),
		context.Get("page").(uint),
		context.Get("perPage").(uint),
		orderBy,
		filtering,
	)

	return response.NewSuccessResponseWithData(context, result)

}
