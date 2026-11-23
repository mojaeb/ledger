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

type MembersController struct {
	service      *services.MemberService
	logService   *services.UserLogService
	localization *localization.Localization
}

/*
* Initialize the Controller
* It will create new instance of MemberService and then
* will create routes for CRUD
 */
func (c *MembersController) Initialize(router *echo.Group, db *gorm.DB) {
	c.service = services.NewMemberService(db)
	c.logService = services.NewUserLogService(db)

	c.localization = localization.NewLocalization()
	router.POST("", c.create)
	router.GET("", c.findAll, middlewares.PaginationMiddleware, middlewares.OrderingMiddleware, middlewares.FilteringMiddlerware)
	router.GET("/:id", c.find)
	router.PUT("/:id", c.update)
	router.PUT("/set-role/:username/:role", c.setRole)
	router.DELETE("/:id", c.delete)
	router.GET("/:id/tenants", c.tenants)
	router.POST("/search", c.findAll, middlewares.PaginationMiddleware, middlewares.OrderingMiddleware, middlewares.FilteringMiddlerware)
}

func (c *MembersController) setRole(context echo.Context) error {

	username := strings.Trim(strings.ToLower(context.Param("username")), " ")
	roleName := strings.Trim(strings.ToLower(context.Param("role")), " ")
	currentUsername := context.Get("username").(string)
	tenantId, err := utils.ConvertInterfaceToInt(context.Get(tenantIdHeader))
	if err != nil {
		utils.Log("error", err)
		return context.JSON(
			http.StatusBadRequest,
			commons.ApiResponse{
				Message:      c.localization.LoadMessage(context, localization.BadRequest),
				ResponseCode: commons.RESP_CODE_UNKNOWN_ERROR,
			})
	}
	if username != "" && roleName != "" {
		err := c.service.SetRole(username, roleName, uint64(tenantId), currentUsername)
		if err != nil {
			utils.Log("error", err)
			return context.JSON(
				http.StatusBadRequest,
				commons.ApiResponse{
					Message:      c.localization.LoadMessage(context, err.Error()),
					ResponseCode: commons.RESP_CODE_UNKNOWN_ERROR,
				})
		} else {

			return context.JSON(
				http.StatusOK,
				commons.ApiResponse{
					Message:      c.localization.LoadMessage(context, localization.SuccessUpdated),
					ResponseCode: commons.RESP_CODE_OK,
					Data:         nil,
				})
		}
	} else {
		utils.Log("error", err)
		return context.JSON(
			http.StatusBadRequest,
			commons.ApiResponse{
				Message:      c.localization.LoadMessage(context, localization.BadRequest),
				ResponseCode: commons.RESP_CODE_UNKNOWN_ERROR,
			})
	}

}

// @Summary create member
// @Tags Member
// @ID
// @Param X-TenantID header int true "X-TenantID"
// @Param Member body Member true "Member"
// @Accept json
// @Produce json
// @Success 200 {object} Member
// @Router /members [post]
// @Security OAuth2Password
func (c *MembersController) create(context echo.Context) error {
	member := models.Member{}

	validator := validators.MemberValidator{}
	tenantId, tIdErr := utils.ConvertInterfaceToInt(context.Get(tenantIdHeader))
	if err := context.Bind(&member); err != nil || (tIdErr != nil) {
		utils.Log("error", err)
		return context.JSON(
			http.StatusBadRequest,
			commons.ApiResponse{
				Message:      c.localization.LoadMessage(context, localization.BadRequest),
				ResponseCode: commons.RESP_CODE_UNKNOWN_ERROR,
			})
	}
	member.TenantId = tenantId

	isValid, messages := validator.ValidateMember(&member)
	if !isValid {
		return response.NewBadRequestForValidation(context, messages)
	}

	result, err := c.service.Create(member, uint64(tenantId))
	if err != nil {
		return context.JSON(
			http.StatusBadRequest,
			commons.ApiResponse{
				Message:      c.localization.LoadMessage(context, err.Error()),
				ResponseCode: commons.RESP_CODE_UNKNOWN_ERROR,
				Data:         result,
			})
	}
	if result != nil && result.ID != 0 {
		go c.logService.CreateLog(int(tenantId), context.Get(authenticatedUser), actionTypes.CREATE, "create log", result)
		return context.JSON(
			http.StatusCreated,
			commons.ApiResponse{
				Message:      c.localization.LoadMessage(context, localization.SuccessCreated),
				ResponseCode: commons.RESP_CODE_OK,
				Data:         result,
			})
	} else {

		msg := localization.GetLocalizedDatabaseError(context, err, "members_")

		return context.JSON(
			http.StatusBadRequest,
			commons.ApiResponse{
				Message:      c.localization.LoadMessage(context, localization.BadRequest),
				ResponseCode: commons.RESP_CODE_UNKNOWN_ERROR,
				Data:         msg,
			})
	}
}

// @Summary find member by id
// @Tags Member
// @ID
// @Param X-TenantID header int true "X-TenantID"
// @Param Id path int true "Id"
// @Accept json
// @Produce json
// @Success 200 {object} Member
// @Router /members/{id} [get]
// @Security OAuth2Password
func (c *MembersController) find(context echo.Context) error {
	id, err := utils.ConvertStringToInt(context.Param("id"))
	if err != nil {
		return context.JSON(
			http.StatusBadRequest,
			commons.ApiResponse{
				Data:    nil,
				Message: err.Error(),
			})
	}

	member := c.service.FindById(uint(id))
	if member.ID != uint64(id) {
		return context.JSON(
			http.StatusNotFound,
			commons.ApiResponse{
				Data:         nil,
				Message:      c.localization.LoadMessage(context, localization.NotFound),
				ResponseCode: commons.RESP_CODE_NOTFOUND,
			})
	}
	return context.JSON(
		http.StatusOK,
		commons.ApiResponse{
			Data:         member,
			Message:      c.localization.LoadMessage(context, localization.ObjectFound),
			ResponseCode: commons.RESP_CODE_OK,
		})
}

// @Summary update member
// @Tags Member
// @ID
// @Accept json
// @Param X-TenantID header int true "X-TenantID"
// @Param Id path int true "Id"
// @Param Member body Member true "Member"
// @Produce json
// @Success 200 {object} Member
// @Router /members/{id} [put]
// @Security OAuth2Password
func (c *MembersController) update(context echo.Context) error {
	id, err := utils.ConvertStringToInt(context.Param("id"))

	tenantId, tenantIdParseError := utils.ConvertInterfaceToInt(context.Get(tenantIdHeader))
	if err != nil || (tenantIdParseError != nil) {
		return context.JSON(http.StatusBadRequest,
			commons.ApiResponse{Data: nil,
				Message: c.localization.LoadMessage(context, localization.BadRequest)})
	}
	member := c.service.FindById(uint(id))
	if member.ID == 0 {
		return context.JSON(
			http.StatusNotFound,
			commons.ApiResponse{Message: c.localization.LoadMessage(context, localization.NotFound)})
	}

	if err = context.Bind(member); err != nil {
		utils.Log("error", err.Error())
		return context.JSON(
			http.StatusBadRequest,
			commons.ApiResponse{Message: c.localization.LoadMessage(context, localization.BadRequest)})
	}

	validator := validators.MemberValidator{}
	isValid, messages := validator.ValidateMember(member)
	if !isValid {
		return response.NewBadRequestForValidation(context, messages)
	}

	result, err := c.service.Update(member)
	if result != nil && result.ID != 0 && err == nil {
		go c.logService.CreateLog(int(tenantId), context.Get(authenticatedUser), actionTypes.UPDATE, "update member", result)
		return response.NewSuccessResponseForUpdate(context, result)
	}
	msg := localization.GetLocalizedDatabaseError(context, err, "members_")
	return context.JSON(http.StatusBadRequest,
		commons.ApiResponse{
			Message: c.localization.LoadMessage(context, localization.BadRequest),
			Data:    msg,
		})
}

// @Summary delete member
// @Tags Member
// @ID
// @Param X-TenantID header int true "X-TenantID"
// @Param Id path int true "Id"
// @Accept json
// @Produce json
// @Success 200 {object} Member
// @Router /members/{id} [delete]
// @Security OAuth2Password
func (c *MembersController) delete(context echo.Context) error {
	id, err := utils.ConvertStringToInt(context.Param("id"))

	tenantId, tenantIdParseError := utils.ConvertInterfaceToInt(context.Get(tenantIdHeader))
	if err != nil || (tenantIdParseError != nil) {
		return context.JSON(http.StatusBadRequest,
			commons.ApiResponse{Data: nil,
				Message: c.localization.LoadMessage(context, localization.BadRequest)})
	}
	currentUsername := context.Get("username").(string)
	err = c.service.DeleteById(uint(id), int(tenantId), currentUsername)
	if err != nil {
		return context.JSON(
			http.StatusNotFound,
			commons.ApiResponse{
				Message: c.localization.LoadMessage(context, err.Error()),
			})
	} else {
		go c.logService.CreateLog(int(tenantId), context.Get(authenticatedUser), actionTypes.DELETE, "remove member", id)
		return context.JSON(http.StatusOK,
			commons.ApiResponse{
				Data: nil, Message: c.localization.LoadMessage(context, localization.SuccessDeleted),
			})
	}

}

// @Summary get all members
// @Tags Member
// @ID
// @Accept json
// @Produce json
// @Param X-TenantID header int true "X-TenantID"
// @Param page query int false "page"
// @Param perPage query int false "perPage"
// @Param orderBy query string false "orderBy"
// @Param filters query string false "filters"
// @Success 200 {array} Member
// @Router /members [get]
// @Security OAuth2Password
func (c *MembersController) findAll(context echo.Context) error {

	tenantId, err := utils.ConvertInterfaceToInt(context.Get(tenantIdHeader))
	if err != nil {
		return context.JSON(http.StatusBadRequest,
			commons.ApiResponse{Data: nil,
				Message: c.localization.LoadMessage(context, localization.BadRequest)})
	}
	orderBy := context.Get("orderBy").(*commons.Ordering)
	filtering := context.Get("filters").(*[]commons.Filtering)

	result, err := c.service.FindAll(
		int(tenantId),
		context.Get("page").(uint),
		context.Get("perPage").(uint),
		orderBy,
		filtering,
	)
	if err != nil {
		return context.JSON(http.StatusBadRequest,
			commons.ApiResponse{Data: nil,
				Message: c.localization.LoadMessage(context, err.Error())})
	}
	message := c.localization.LoadMessage(context, localization.ObjectFound)

	return context.JSON(http.StatusOK, commons.ApiResponse{
		Data:         result.Data,
		Pagination:   result.Pagination,
		OrderBy:      result.OrderBy,
		Filters:      result.Filters,
		ResponseCode: commons.RESP_CODE_OK,
		Message:      message})
}

// @Summary get member's tenants
// @Tags Member
// @ID
// @Param Id path int true "Id"
// @Param X-TenantID header int true "X-TenantID"
// @Param page query int false "page"
// @Param perPage query int false "perPage"
// @Param orderBy query string false "orderBy"
// @Param filters query string false "filters"
// @Accept json
// @Produce json
// @Success 200 {array} Tenant
// @Router /members/{id}/tenants [get]
// @Security OAuth2Password
func (c *MembersController) tenants(context echo.Context) error {

	return nil
}
