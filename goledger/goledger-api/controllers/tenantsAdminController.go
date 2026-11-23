package controllers

import (
	"encoding/json"
	"fmt"
	"github.com/labstack/echo/v4"
	"goledger/commons"
	"goledger/goledger-api/localization"
	"goledger/goledger-api/middlewares"
	"goledger/goledger-api/response"
	"goledger/goledger-core/dtos"
	"goledger/goledger-core/models"
	"goledger/goledger-core/services"
	"goledger/utils"
	"gorm.io/gorm"
	"net/http"
	"strconv"
	"strings"
)

type TenantsAdminController struct {
	service      *services.TenantService
	rolesService *services.RoleService
	logService   *services.UserLogService
	localization *localization.Localization
}

func (controller *TenantsAdminController) Initialize(router *echo.Group, db *gorm.DB) {
	controller.service = services.NewTenantService(db)
	controller.rolesService = services.NewRoleService(db)
	controller.logService = services.NewUserLogService(db)
	controller.localization = localization.NewLocalization()
	router.POST("", controller.Create)
	router.GET("", controller.findAll, middlewares.PaginationMiddleware, middlewares.OrderingMiddleware, middlewares.FilteringMiddlerware)
	router.GET("/:id", controller.Find)
	router.PUT("/:id", controller.Update)
	router.PUT("/:id/renew", controller.renewPlan)
	router.DELETE("/:id", controller.Delete)
	router.GET("/:id/members", controller.GetMembers)
	router.GET("/:id/roles", controller.getRoles, middlewares.PaginationMiddleware, middlewares.OrderingMiddleware, middlewares.FilteringMiddlerware)
	router.POST("/:id/members", controller.addMembers)
	router.DELETE("/:id/members", controller.deleteMembers)
	//router.POST("/:id/members", controller.ManageMembers)
}

// @Summary Get a tenant by id
// @Description Get a tenant item
// @Tags tenants
// @Accept json
// @Produce json
// @Param X-TenantID header int true "X-TenantID"
// @Param Tenant body Tenant true "Tenant"
// @Success 200 {object} Tenant
// @Router /admin/tenants [post]
// @Security OAuth2Password
func (controller *TenantsAdminController) Create(context echo.Context) error {
	tenant := models.Tenant{}
	isDefault := false

	isDefaultStr := context.QueryParam("isDefault")

	if isDefaultStr != "" {
		isDefaultValue, err := strconv.ParseBool(isDefaultStr)
		if err != nil {
			return response.NewBadRequest(context)
		}
		isDefault = isDefaultValue
	}

	if err := context.Bind(&tenant); err != nil {
		utils.Log("error", err)
		return context.JSON(
			http.StatusBadRequest,
			commons.ApiResponse{
				Message: controller.localization.LoadMessage(context, localization.BadRequest),
			})
	} else {
		data, err := controller.service.Create(tenant, isDefault)
		///	msg := localization.GetLocalizedDatabaseError(context, err, "tenants_")

		if err == nil {
			go controller.logService.CreateLog(int(data.TenantId), context.Get(authenticatedUser), actionTypes.CREATE, "created new tenant", data)
			return context.JSON(http.StatusOK, commons.ApiResponse{
				Data:         data,
				ResponseCode: http.StatusOK,
				Message:      controller.localization.LoadMessage(context, localization.SuccessCreated),
			})
		} else {
			return response.NewBadRequestWithDatabaseLocalizeError(context, "tenants_", err)
		}
	}

}

func (controller *TenantsAdminController) renewPlan(context echo.Context) error {
	model := dtos.RenewTenantPlanDto{}
	id, err := utils.ConvertStringToInt(context.Param("id"))

	if err != nil {
		return context.JSON(http.StatusBadRequest, commons.ApiResponse{Data: nil,
			Message: controller.localization.LoadMessage(context, localization.BadRequest)})
	}

	if err := context.Bind(&model); err != nil {
		utils.Log("error", err)
		return context.JSON(
			http.StatusBadRequest,
			commons.ApiResponse{
				Message: controller.localization.LoadMessage(context, localization.BadRequest),
			})
	} else {
		model.TenantId = uint64(id)
		err := controller.service.RenewPlan(&model)

		if err == nil {
			return context.JSON(http.StatusOK, commons.ApiResponse{
				Data:         nil,
				ResponseCode: http.StatusOK,
				Message:      controller.localization.LoadMessage(context, localization.SuccessUpdated),
			})
		} else {
			return context.JSON(http.StatusBadRequest, commons.ApiResponse{
				Data:    nil,
				Message: controller.localization.LoadMessage(context, err.Error()),
			})
		}
	}

}

// @Summary update a tenant by id
// @Description update a tenant item
// @Tags tenants
// @Accept json
// @Produce json
// @Param X-TenantID header int true "X-TenantID"
// @Param Tenant body Tenant true "Tenant"
// @Param Id path int true "Id"
// @Success 200 {object} Tenant
// @Router /admin/tenants/{id} [put]
// @Security OAuth2Password
func (controller *TenantsAdminController) Update(context echo.Context) error {
	id, err := utils.ConvertStringToInt(context.Param("id"))

	if err != nil {
		return context.JSON(http.StatusBadRequest, commons.ApiResponse{Data: nil,
			Message: controller.localization.LoadMessage(context, localization.BadRequest)})
	}

	tenant := controller.service.FindById(uint(id))
	if tenant.ID == 0 {
		return context.JSON(
			http.StatusNotFound,
			commons.ApiResponse{Message: controller.localization.LoadMessage(context, localization.NotFound)})
	}
	if er := context.Bind(tenant); er != nil {
		return context.JSON(http.StatusBadRequest, commons.ApiResponse{
			Message:      controller.localization.LoadMessage(context, localization.BadRequest),
			ResponseCode: http.StatusBadRequest,
		})
	}
	tenant, err = controller.service.Update(*tenant)
	if err != nil {
		go controller.logService.CreateLog(int(id), context.Get(authenticatedUser), actionTypes.UPDATE, "updated tenant", tenant)
		msg := localization.GetLocalizedDatabaseError(context, err, "tenants_")
		return context.JSON(http.StatusBadRequest, commons.ApiResponse{
			Message:      controller.localization.LoadMessage(context, localization.BadRequest),
			Data:         msg,
			ResponseCode: http.StatusBadRequest,
		})
	}
	return context.JSON(http.StatusOK, commons.ApiResponse{
		ResponseCode: http.StatusOK,
		Data:         tenant,
		Message:      controller.localization.LoadMessage(context, localization.SuccessUpdated),
	})
}

// @Summary get a tenant by id
// @Description update a tenant item
// @Tags tenants
// @Accept json
// @Produce json
// @Param id path int true "id"
// @Success 200 {object} Tenant
// @Router /admin/tenants/{id}/members [get]
// @Security OAuth2Password
func (controller *TenantsAdminController) Find(context echo.Context) error {
	id, err := utils.ConvertStringToInt(context.Param("id"))
	if err != nil {
		return context.JSON(http.StatusBadRequest, commons.ApiResponse{Data: nil,
			Message: controller.localization.LoadMessage(context, localization.BadRequest)})
	}

	tenant := controller.service.FindById(uint(id))
	if tenant.ID == 0 {
		return context.JSON(
			http.StatusNotFound,
			commons.ApiResponse{
				Message: controller.localization.LoadMessage(context, localization.NotFound),
				Data:    nil,
			})
	}

	return context.JSON(http.StatusOK, commons.ApiResponse{
		Data:         tenant,
		Message:      controller.localization.LoadMessage(context, localization.ObjectFound),
		ResponseCode: commons.RESP_CODE_OK,
	})
}

// @Summary Get all tenantsi
// @Description Get all tenants
// @Param X-TenantID header int true "X-TenantID"
// @Success 200 {array} Tenant
// @Router /admin/tenants/ [GET]
// @Security OAuth2Password
func (controller *TenantsAdminController) findAll(ctx echo.Context) error {

	ctxUser := ctx.Get("username")
	username := ""

	if ctxUser != nil {
		username = fmt.Sprintf("%s", ctxUser)
	} else {
		return nil
	}

	return response.NewSuccessResponseWithData(ctx, controller.service.GetAuthenticatedUserTenants(username))

	//orderBy := c.Get("orderBy").(*commons.Ordering)
	//filtering := c.Get("filters").(*[]commons.Filtering)
	//
	//result := controller.service.FindAll(
	//	c.Get("page").(uint),
	//	c.Get("perPage").(uint),
	//	orderBy,
	//	filtering)
	//data := result.Data.(*[]*models.Tenant)
	//message := ""
	//
	//if len(*data) == 0 {
	//	message = controller.localization.LoadMessage(c, localization.ObjectListIsEmpty)
	//} else {
	//	message = controller.localization.LoadMessage(c, localization.ObjectFound)
	//}
	//return c.JSON(http.StatusOK, commons.ApiResponse{
	//	Data:         result.Data,
	//	Pagination:   result.Pagination,
	//	OrderBy:      result.OrderBy,
	//	Filters:      result.Filters,
	//	ResponseCode: commons.RESP_CODE_OK,
	//	Message:      message})
}

// @Summary update a tenant by id
// @Description update a tenant item
// @Tags tenants
// @Accept json
// @Produce json
// @Param id path int true "id"
// @Success 200 {object} Tenant
// @Router /admin/tenants/{id} [delete]
// @Security OAuth2Password
func (controller *TenantsAdminController) Delete(context echo.Context) error {
	id, err := utils.ConvertStringToInt(context.Param("id"))
	if err != nil {
		return context.JSON(http.StatusBadRequest, commons.ApiResponse{
			ResponseCode: http.StatusBadRequest,
			Data:         nil,
		})
	}

	tenant := controller.service.FindById(uint(id))
	if tenant.ID == 0 {
		return context.JSON(
			http.StatusNotFound,
			commons.ApiResponse{
				Message: controller.localization.LoadMessage(context, localization.NotFound),
				Data:    nil,
			})
	}
	count, er := controller.service.DeleteById(uint(id))

	if er != nil && count == 0 {
		msg := localization.GetLocalizedDatabaseError(context, err, "tenants_")
		return context.JSON(
			http.StatusBadRequest,
			commons.ApiResponse{
				Message:      controller.localization.LoadMessage(context, localization.BadRequest),
				ResponseCode: commons.RESP_CODE_UNKNOWN_ERROR,
				Data:         msg,
			})
	}
	go controller.logService.CreateLog(int(id), context.Get(authenticatedUser), actionTypes.DELETE, "deleted tenant", tenant)
	return context.JSON(http.StatusOK, commons.ApiResponse{
		ResponseCode: http.StatusOK,
		Message:      controller.localization.LoadMessage(context, localization.SuccessDeleted),
	})
}

func (controller *TenantsAdminController) getRoles(context echo.Context) error {
	tenantId, err := utils.ConvertStringToInt(context.Param("id"))

	if err != nil {
		return context.JSON(http.StatusBadRequest, commons.ApiResponse{Data: nil,
			Message: controller.localization.LoadMessage(context, localization.BadRequest)})
	}

	orderBy := context.Get("orderBy").(*commons.Ordering)
	filtering := context.Get("filters").(*[]commons.Filtering)

	result := controller.rolesService.FindAll(
		int(tenantId),
		context.Get("page").(uint),
		context.Get("perPage").(uint),
		orderBy,
		filtering,
	)

	message := controller.localization.LoadMessage(context, localization.ObjectFound)

	return context.JSON(http.StatusOK, commons.ApiResponse{
		Data:         result.Data,
		Pagination:   result.Pagination,
		OrderBy:      result.OrderBy,
		Filters:      result.Filters,
		ResponseCode: commons.RESP_CODE_OK,
		Message:      message})
}

// @Summary update a tenant by id
// @Description update a tenant item
// @Tags tenants
// @Accept json
// @Produce json
// @Param X-TenantID header int true "X-TenantID"
// @Param Id path int  true "id"
// @Success 200 {object} Tenant
// @Router /admin/tenants/{id} [get]
// @Security OAuth2Password
func (controller *TenantsAdminController) GetMembers(context echo.Context) error {
	id, err := utils.ConvertStringToInt(context.Param("id"))

	if err != nil {
		return context.JSON(http.StatusBadRequest, commons.ApiResponse{Data: nil,
			Message: controller.localization.LoadMessage(context, localization.BadRequest)})
	}

	tenant, err := controller.service.GetTenantByIdWithMembers(uint(id))
	if err != nil {
		return context.JSON(http.StatusBadRequest, commons.ApiResponse{Data: nil,
			Message: controller.localization.LoadMessage(context, localization.BadRequest)})
	}
	return context.JSON(http.StatusOK, commons.ApiResponse{
		Data:         tenant,
		Message:      controller.localization.LoadMessage(context, localization.ObjectFound),
		ResponseCode: http.StatusOK,
	})
}

// @Summary update a tenant by id
// @Description update a tenant item
// @Tags tenants
// @Accept json
// @Produce json
// @Param X-TenantID header int true "X-TenantID"
// @Param Id path int true "id"
// @Param request body Request true "request"
// @Router /admin/tenants/{id}/members [delete]
// @Security OAuth2Password
func (controller *TenantsAdminController) deleteMembers(ctx echo.Context) error {
	return controller.manageMembers(ctx)
}

// @Summary update a tenant by id
// @Description update a tenant item
// @Tags tenants
// @Accept json
// @Produce json
// @Param X-TenantID header int true "X-TenantID"
// @Param Id path int true "id"
// @Param request body Request true "request"
// @Router /admin/tenants/{id}/members [post]
// @Security OAuth2Password
func (controller *TenantsAdminController) addMembers(ctx echo.Context) error {
	return controller.manageMembers(ctx)
}

func (controller *TenantsAdminController) manageMembers(ctx echo.Context) error {
	id, err := utils.ConvertStringToInt(ctx.Param("id"))
	requestMethod := strings.ToUpper(ctx.Request().Method)

	var members dtos.MemberDtoList
	decoder := json.NewDecoder(ctx.Request().Body)
	err = decoder.Decode(&members)

	if err != nil {
		return ctx.JSON(http.StatusBadRequest, commons.ApiResponse{
			Message:      controller.localization.LoadMessage(ctx, localization.BadRequest),
			ResponseCode: http.StatusBadRequest,
		})
	} else {
		var msg string
		if requestMethod == http.MethodPost {

			controller.service.AddMember(uint(id), members)
			//	go controller.logService.CreateLog(int(tenantId), ctx.Get(authenticatedUser), actionTypes.CREATE, "added member to tenant", memberIds)
			msg = controller.localization.LoadMessage(ctx, localization.SuccessCreated)

		} else if requestMethod == http.MethodDelete {

			controller.service.RemoveMember(uint(id), members)
			//go controller.logService.CreateLog(int(tenantId), ctx.Get(authenticatedUser), actionTypes.DELETE, "remove tenant members", memberIds)
			msg = controller.localization.LoadMessage(ctx, localization.SuccessDeleted)

		}
		return ctx.JSON(200, commons.ApiResponse{
			Data:         nil,
			Message:      msg,
			ResponseCode: http.StatusOK,
		})
	}
}
