package controllers

import (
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
	"strings"
)

type TenantsController struct {
	service      *services.TenantService
	logService   *services.UserLogService
	localization *localization.Localization
}

func (controller *TenantsController) Initialize(router *echo.Group, db *gorm.DB) {
	controller.service = services.NewTenantService(db)
	controller.logService = services.NewUserLogService(db)
	controller.localization = localization.NewLocalization()

	//router.POST("", controller.Create)
	router.GET("", controller.findAll, middlewares.PaginationMiddleware, middlewares.OrderingMiddleware, middlewares.FilteringMiddlerware)
	router.GET("/:id", controller.Find, middlewares.TenantMiddleWare(db), middlewares.MemberMiddleware(db), middlewares.PolicyMiddleware)
	//	router.PUT("/:id", controller.Update)
	//	router.DELETE("/:id", controller.Delete)
	router.GET("/:id/members", controller.GetMembers, middlewares.TenantMiddleWare(db), middlewares.MemberMiddleware(db), middlewares.PolicyMiddleware)
	router.POST("/:id/members", controller.addMembers, middlewares.TenantMiddleWare(db), middlewares.MemberMiddleware(db), middlewares.PolicyMiddleware)
	router.DELETE("/:id/members", controller.deleteMembers, middlewares.TenantMiddleWare(db), middlewares.MemberMiddleware(db), middlewares.PolicyMiddleware)
	router.GET("/with-zone", controller.findAllWithZone)
	//router.POST("/:id/members", controller.ManageMembers)
}

type Tenant = models.Tenant

// @Summary get a tenant by id
// @Description update a tenant item
// @Tags tenants
// @ID
// @Accept json
// @Produce json
// @Param id path int true "id"
// @Success 200 {object} Tenant
// @Router /tenants/{id}/members [get]
// @Security OAuth2Password
func (controller *TenantsController) Find(context echo.Context) error {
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
// @Router /tenants/ [GET]
// @Security OAuth2Password
func (controller *TenantsController) findAll(ctx echo.Context) error {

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

func (controller *TenantsController) findAllWithZone(ctx echo.Context) error {

	ctxUser := ctx.Get("username")
	username := ""

	if ctxUser != nil {
		username = fmt.Sprintf("%s", ctxUser)
	} else {
		return nil
	}
	tenants := controller.service.GetAuthenticatedUserTenants(username)
	var result []dtos.TenantWithZone
	for _, t := range tenants {
		result = append(result, dtos.TenantWithZone{TenantId: t.Hash, ZoneAddress: ctx.Scheme() + "://" + ctx.Request().Host, TenantName: t.Name})
	}
	return ctx.JSON(http.StatusOK,
		result,
	)

}

// @Summary update a tenant by id
// @Description update a tenant item
// @Tags tenants
// @ID
// @Accept json
// @Produce json
// @Param X-TenantID header int true "X-TenantID"
// @Param Id path int  true "id"
// @Success 200 {object} Tenant
// @Router /tenants/{id} [get]
// @Security OAuth2Password
func (controller *TenantsController) GetMembers(context echo.Context) error {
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

type Request struct {
	Members []int `json:"members"`
}

// @Summary update a tenant by id
// @Description update a tenant item
// @Tags tenants
// @ID
// @Accept json
// @Produce json
// @Param X-TenantID header int true "X-TenantID"
// @Param Id path int true "id"
// @Param request body Request true "request"
// @Router /tenants/{id}/members [delete]
// @Security OAuth2Password
func (controller *TenantsController) deleteMembers(ctx echo.Context) error {
	return controller.manageMembers(ctx)
}

// @Summary update a tenant by id
// @Description update a tenant item
// @Tags tenants
// @ID
// @Accept json
// @Produce json
// @Param X-TenantID header int true "X-TenantID"
// @Param Id path int true "id"
// @Param request body Request true "request"
// @Router /tenants/{id}/members [post]
// @Security OAuth2Password
func (controller *TenantsController) addMembers(ctx echo.Context) error {
	return controller.manageMembers(ctx)
}

func (controller *TenantsController) manageMembers(ctx echo.Context) error {
	id, err := utils.ConvertStringToInt(ctx.Param("id"))
	requestMethod := strings.ToUpper(ctx.Request().Method)
	var members dtos.MemberDtoList
	err = ctx.Bind(&members)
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
