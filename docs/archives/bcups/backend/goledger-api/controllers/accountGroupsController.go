package controllers

import (
	"goledger/commons"
	"goledger/goledger-api/localization"
	"goledger/goledger-api/middlewares"
	"goledger/goledger-api/response"
	"goledger/goledger-core/models"
	"goledger/goledger-core/services"
	"goledger/goledger-core/validators"
	"goledger/utils"
	"net/http"

	"github.com/labstack/echo/v4"
	"gorm.io/gorm"
)

const (
	tenantIdHeader = "tenantId"
	XTenantID      = "X-TenantID"
	pdfFile        = "pdf"
	excelFile      = "excel"
	xlsx           = "xlsx"
)

type AccountGroupsController struct {
	agService    *services.AccountGroupService
	logService   *services.UserLogService
	localization *localization.Localization
}

/*
* Initialize the Controller
* It will create new instance of AccountGroupService and then
* will create routes for CRUD
 */
func (ag *AccountGroupsController) Initialize(router *echo.Group, db *gorm.DB) {
	ag.agService = services.NewAccountGroupService(db)
	ag.logService = services.NewUserLogService(db)
	ag.localization = localization.NewLocalization()
	router.POST("", ag.create)
	router.GET("", ag.findAll, middlewares.PaginationMiddleware, middlewares.OrderingMiddleware, middlewares.FilteringMiddlerware)
	router.GET("/:id", ag.find)
	router.PUT("/:id", ag.update)
	router.DELETE("/:id", ag.delete)
	router.POST("/search", ag.findAll, middlewares.PaginationMiddleware, middlewares.OrderingMiddleware, middlewares.FilteringMiddlerware)
}

// @Summary create new account group
// @Tags AccountGroup
// @Accept json
// @Produce json
// @Param X-TenantID header int true "X-TenantID"
// @Param AccountGroup body AccountGroup true "AccountGroup"
// @Success 200 {object} AccountGroup
// @Router /account-groups [post]
// @Security OAuth2Password
func (ag *AccountGroupsController) create(c echo.Context) error {
	accountGroup := models.AccountGroup{}
	validator := validators.NewAccountGroupValidator()
	tenantId, tIdErr := utils.ConvertInterfaceToInt(c.Get(tenantIdHeader))
	if err := c.Bind(&accountGroup); err != nil || (tIdErr != nil) {
		utils.Log("error", err)
		return response.NewBadRequest(c, err)
	}
	accountGroup.TenantId = tenantId
	isValid, messages := validator.ValidateAccountGroup(&accountGroup)
	if !isValid {
		return response.NewBadRequestForValidation(c, messages)
	}

	result, err := ag.agService.Create(accountGroup, tenantId)

	if result != nil && result.ID != 0 && err == nil {
		go ag.logService.CreateLog(int(tenantId), c.Get(authenticatedUser), actionTypes.CREATE, "created account group", result)

		return response.NewSuccessResponseForCreate(c, result)

	} else {
		return response.NewBadRequestWithDatabaseLocalizeError(c, "account_groups_", err)
	}
}

// @Summary find account group by id
// @Tags AccountGroup
// @ID
// @Accept json
// @Produce json
// @Param X-TenantID header int true "X-TenantID"
// @Param id path int true "id"
// @Success 200 {object} AccountGroup
// @Router /account-groups/{id} [get]
// @Security OAuth2Password
func (ag *AccountGroupsController) find(c echo.Context) error {
	id, err := utils.ConvertStringToInt(c.Param("id"))

	tenantId, tIdErr := utils.ConvertInterfaceToInt(c.Get(tenantIdHeader))
	if err != nil || (tIdErr != nil) {
		return c.JSON(
			http.StatusBadRequest,
			commons.ApiResponse{
				Data:         nil,
				Message:      utils.GetErrorMessages(err, tIdErr),
				ResponseCode: commons.RESP_CODE_UNKNOWN_ERROR,
			})
	}

	accountGroup := ag.agService.FindById(uint(id), int(tenantId))
	if accountGroup.ID != uint64(id) {
		return response.NewNotFoundError(c)
	}
	return c.JSON(
		http.StatusOK,
		commons.ApiResponse{
			Data:         accountGroup,
			Message:      ag.localization.LoadMessage(c, localization.ObjectFound),
			ResponseCode: commons.RESP_CODE_OK,
		})
}

// @Summary update account group
// @Tags AccountGroup
// @ID
// @Accept json
// @Produce json
// @Param X-TenantID header int true "X-TenantID"
// @Param id path int true "id"
// @Param AccountGroup body AccountGroup true "AccountGroup"
// @Success 200 {object} AccountGroup
// @Router /account-groups/{id} [put]
// @Security OAuth2Password
func (ag *AccountGroupsController) update(c echo.Context) error {
	id, err := utils.ConvertStringToInt(c.Param("id"))

	tenantId, tParseError := utils.ConvertInterfaceToInt(c.Get(tenantIdHeader))
	if err != nil || (tParseError != nil) {
		return c.JSON(400, commons.ApiResponse{Data: nil, Message: utils.GetErrorMessages(err, tParseError)})
	}
	accountGroup := ag.agService.FindById(uint(id), int(tenantId))

	if accountGroup.ID == 0 {
		return response.NewNotFoundError(c)
	}

	mainCode := accountGroup.Code

	if err = c.Bind(accountGroup); err != nil {
		utils.Log("error", err.Error())
		return response.NewBadRequest(c, err)
	}

	if ag.agService.AccountsCount(int(id), int(tenantId)) > 0 && mainCode != accountGroup.Code {
		return response.NewBadRequestWithMessage(c, localization.CodeIsNotUpdatable, true)
	}

	validator := validators.NewAccountGroupValidator()

	isValid, messages := validator.ValidateAccountGroup(accountGroup)
	if !isValid {
		return response.NewBadRequestForValidation(c, messages)
	}

	result, err := ag.agService.Update(accountGroup, tenantId)
	if result != nil && err == nil {
		go ag.logService.CreateLog(int(tenantId), c.Get(authenticatedUser), actionTypes.UPDATE, "updated account group", result)

		return response.NewSuccessResponseForUpdate(c, result)
	}

	return response.NewBadRequestWithDatabaseLocalizeError(c, "account_groups_", err)
}

// @Summary remove account group
// @Tags AccountGroup
// @ID
// @Accept json
// @Produce json
// @Param X-TenantID header int true "X-TenantID"
// @Param id path int true "id"
// @Success 200 {object} AccountGroup
// @Router /account-groups/{id} [delete]
// @Security OAuth2Password
func (ag *AccountGroupsController) delete(c echo.Context) error {
	id, err := utils.ConvertStringToInt(c.Param("id"))

	tenantId, tParseError := utils.ConvertInterfaceToInt(c.Get(tenantIdHeader))
	if err != nil || (tParseError != nil) {
		return c.JSON(http.StatusBadRequest, commons.ApiResponse{Data: nil,
			Message: ag.localization.LoadMessage(c, localization.BadRequest)})
	}

	if ag.agService.AccountsCount(int(id), int(tenantId)) > 0 {
		return response.NewBadRequestWithMessage(c, localization.CantDelete, true)
	}

	accountGroup := ag.agService.DeleteById(uint(id), int(tenantId))
	if accountGroup == 1 {
		go ag.logService.CreateLog(int(tenantId), c.Get(authenticatedUser), actionTypes.DELETE, "deleted account group", accountGroup)
		return c.JSON(http.StatusOK, commons.ApiResponse{Data: accountGroup, Message: ag.localization.LoadMessage(c, localization.SuccessDeleted)})
	}
	return response.NewNotFoundError(c)
}

// @Summary find all account groups
// @Tags AccountGroup
// @ID
// @Accept json
// @Produce json
// @Param X-TenantID header int true "X-TenantID"
// @Param page query int false "page"
// @Param perPage query int false "perPage"
// @Param orderBy query string false "orderBy"
// @Param filters query string false "filters"
// @Success 200 {array} AccountGroup
// @Router /account-groups [get]
// @Security OAuth2Password
func (ag *AccountGroupsController) findAll(c echo.Context) error {

	tenantId, err := utils.ConvertInterfaceToInt(c.Get(tenantIdHeader))
	if err != nil {
		return c.JSON(http.StatusBadRequest, commons.ApiResponse{Data: nil,
			Message: ag.localization.LoadMessage(c, localization.BadRequest)})
	}
	orderBy := c.Get("orderBy").(*commons.Ordering)
	filtering := c.Get("filters").(*[]commons.Filtering)

	result := ag.agService.FindAll(
		int(tenantId),
		c.Get("page").(uint),
		c.Get("perPage").(uint),
		orderBy,
		filtering)
	data := result.Data.(*[]models.AccountGroup)
	message := ""
	if len(*data) == 0 {
		message = ag.localization.LoadMessage(c, localization.ObjectListIsEmpty)
	} else {
		message = ag.localization.LoadMessage(c, localization.ObjectFound)
	}
	return c.JSON(http.StatusOK, commons.ApiResponse{
		Data:         result.Data,
		Pagination:   result.Pagination,
		OrderBy:      result.OrderBy,
		Filters:      result.Filters,
		ResponseCode: commons.RESP_CODE_OK,
		Message:      message,
	})
}
