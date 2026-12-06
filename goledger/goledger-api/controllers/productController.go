package controllers

import (
	"fmt"
	"github.com/labstack/echo/v4"
	"goledger/commons"
	"goledger/goledger-api/localization"
	"goledger/goledger-api/messages"
	"goledger/goledger-api/middlewares"
	"goledger/goledger-api/response"
	"goledger/goledger-core/error_messages"
	"goledger/goledger-core/models"
	"goledger/goledger-core/services"
	"goledger/utils"
	"gorm.io/gorm"
	"net/http"
	"strconv"
	"strings"
)

type ProductController struct {
	service      *services.ProductService
	logService   *services.UserLogService
	localization *localization.Localization
}

/*
* Initialize the Controller
* It will create new instance of AccountService and then
* will create routes for CRUD
 */
func (controller *ProductController) Initialize(router *echo.Group, db *gorm.DB) {
	controller.service = services.NewProductService(db)
	controller.logService = services.NewUserLogService(db)

	controller.localization = localization.NewLocalization()

	router.POST("", controller.create)
	router.GET("", controller.findAll, middlewares.PaginationMiddleware, middlewares.OrderingMiddleware, middlewares.FilteringMiddlerware)
	router.GET("/:id", controller.find)
	router.PUT("/:id", controller.update)
	router.DELETE("/:id", controller.delete)
	router.POST("/search", controller.findAll, middlewares.PaginationMiddleware, middlewares.OrderingMiddleware, middlewares.FilteringMiddlerware)
	router.GET("/fast-search", controller.FastSearch)
	router.POST("/create-by-excel", controller.createByExcel, middlewares.ExcelUploadMiddleware)
	router.POST("/bulk-update", controller.bulkUpdate)

}

// @Summary bulk update Products
// @Tags Product
// @Accept json
// @Produce json
// @Param X-TenantID header int true "X-TenantID"
// @Param input body services.BulkProductUpdate true "Product IDs and fields to update"
// @Success 200 {object} commons.ApiResponse
// @Router /products/bulk-update [post]
// @Security OAuth2Password
func (controller *ProductController) bulkUpdate(c echo.Context) error {
	tenantID, err := utils.ConvertInterfaceToInt(c.Get(tenantIdHeader))
	if err != nil {
		return c.JSON(http.StatusBadRequest, commons.ApiResponse{Message: controller.localization.LoadMessage(c, localization.BadRequest)})
	}
	var input services.BulkProductUpdate
	if err := c.Bind(&input); err != nil {
		return c.JSON(http.StatusBadRequest, commons.ApiResponse{Message: controller.localization.LoadMessage(c, localization.BadRequest)})
	}
	if err := controller.service.BulkUpdate(tenantID, input); err != nil {
		return response.NewBadRequestWithDatabaseLocalizeError(c, "products_", err)
	}
	return c.JSON(http.StatusOK, commons.ApiResponse{
		Message:      controller.localization.LoadMessage(c, localization.SuccessUpdated),
		ResponseCode: commons.RESP_CODE_OK,
		Data:         map[string]int{"updated": len(input.IDs)},
	})
}

// @Summary create Product
// @Tags Product
// @Param X-TenantID header int true "X-TenantID"
// @Param Product body models.Product true "Product"
// @Accept json
// @Produce json
// @Success 200 {object} models.Product
// @Router /products [post]
// @Security OAuth2Password
func (controller *ProductController) create(ctx echo.Context) error {
	model := models.Product{}

	tenantId, tIdErr := utils.ConvertInterfaceToInt(ctx.Get(tenantIdHeader))
	if err := ctx.Bind(&model); err != nil || (tIdErr != nil) {
		utils.Log("error", err)
		return ctx.JSON(
			http.StatusBadRequest,
			commons.ApiResponse{
				Message:      controller.localization.LoadMessage(ctx, localization.BadRequest),
				ResponseCode: commons.RESP_CODE_UNKNOWN_ERROR,
			})
	}

	model.TenantId = tenantId

	result, err := controller.service.Create(&model, tenantId)

	if err != nil {
		return response.NewBadRequestWithDatabaseLocalizeError(ctx, "", err)
	}

	if result != nil && result.ID != 0 {
		//go controller.logService.CreateLog(int(tenantId), ctx.Get(authenticatedUser), actionTypes.CREATE, "created model .", result)
		return ctx.JSON(
			http.StatusCreated,
			commons.ApiResponse{
				Message:      controller.localization.LoadMessage(ctx, localization.SuccessCreated),
				ResponseCode: commons.RESP_CODE_OK,
				Data:         result,
			})

	} else {
		msg := localization.GetLocalizedDatabaseError(ctx, err, "journals_")
		utils.Log("error", msg)
		return ctx.JSON(
			http.StatusBadRequest,
			commons.ApiResponse{
				Message:      controller.localization.LoadMessage(ctx, localization.BadRequest),
				ResponseCode: commons.RESP_CODE_UNKNOWN_ERROR,
				Data:         msg,
			})
	}

}

// @Summary find Product by id
// @Tags Product
// @Accept json
// @Param X-TenantID header int true "X-TenantID"
// @Param Id path int true "Id"
// @Param output query string false "pdf"
// @Produce json
// @Success 200 {object} models.Product
// @Router /products/{id} [get]
// @Security OAuth2Password
func (controller *ProductController) find(c echo.Context) error {
	id, err := utils.ConvertStringToInt(c.Param("id"))

	tenantId, tenantIdParseErr := utils.ConvertInterfaceToInt(c.Get(tenantIdHeader))
	if err != nil || (tenantIdParseErr != nil) {
		return c.JSON(
			http.StatusBadRequest,
			commons.ApiResponse{
				Data:         nil,
				Message:      controller.localization.LoadMessage(c, localization.BadRequest),
				ResponseCode: commons.RESP_CODE_UNKNOWN_ERROR,
			})
	}
	model, err := controller.service.FindById(uint(id), int(tenantId))
	if model == nil || model.ID != uint64(id) || err != nil {
		return c.JSON(
			http.StatusNotFound,
			commons.ApiResponse{
				Data:         nil,
				Message:      controller.localization.LoadMessage(c, localization.NotFound),
				ResponseCode: commons.RESP_CODE_NOTFOUND,
			})
	}
	//tenant := services.NewTenantService(controller.service.DB).FindById(uint(tenantId))
	output := c.QueryParam("output")
	if output != "" {
		if output == pdfFile {
			//responseBytes, err := utils.GetJournalDetailsPdfReport(model, *tenant)
			//
			//if err != nil {
			//	return response.NewConflictWithMessage(c, localization.ReportServerError, true, err)
			//}
			//
			//writeContextBinaryHeaders(c, fmt.Sprintf("model-%d", id), pdfFile)
			//c.Response().Write(responseBytes)
			return nil
		}

	}

	return c.JSON(
		http.StatusOK,
		commons.ApiResponse{
			Data:         model,
			Message:      controller.localization.LoadMessage(c, localization.ObjectFound),
			ResponseCode: commons.RESP_CODE_OK,
		})
}

// @Summary update Product
// @Tags Product
// @Accept json
// @Param X-TenantID header int true "X-TenantID"
// @Param Id path int true "Id"
// @Param Product body models.Product true "Product"
// @Produce json
// @Success 200 {object} models.Product
// @Router /products/{id} [put]
// @Security OAuth2Password
func (controller *ProductController) update(c echo.Context) error {

	id, err := utils.ConvertStringToInt(c.Param("id"))

	tenantId, tenantIdParseErr := utils.ConvertInterfaceToInt(c.Get(tenantIdHeader))
	if err != nil || (tenantIdParseErr != nil) {
		return c.JSON(400, commons.ApiResponse{Data: nil,
			Message: controller.localization.LoadMessage(c, localization.BadRequest)})
	}

	j, _ := controller.service.FindById(uint(id), int(tenantId))

	if j == nil || j.ID == 0 {
		return response.NewNotFoundError(c)
	}

	model := models.Product{}
	model.CreatedAt = j.CreatedAt
	tenantId, tIdErr := utils.ConvertInterfaceToInt(c.Get(tenantIdHeader))
	if err := c.Bind(&model); err != nil || (tIdErr != nil) {
		utils.Log("error", err)
		return c.JSON(
			http.StatusBadRequest,
			commons.ApiResponse{
				Message:      controller.localization.LoadMessage(c, localization.BadRequest),
				ResponseCode: commons.RESP_CODE_UNKNOWN_ERROR,
			})
	}
	model.TenantId = tenantId

	model.ID = uint64(id)
	updated, err := controller.service.Update(&model, tenantId)

	if err != nil {
		return response.NewBadRequestWithDatabaseLocalizeError(c, "payments_", err)
	} else {

		return c.JSON(
			http.StatusOK,
			commons.ApiResponse{
				Message:      controller.localization.LoadMessage(c, localization.SuccessUpdated),
				ResponseCode: commons.RESP_CODE_OK,
				Data:         updated,
			})
	}

}

// @Summary delete Product
// @Tags Journal
// @Accept json
// @Produce json
// @Param X-TenantID header int true "X-TenantID"
// @Param Id path int true "Id"
// @Success 200 {object} models.Product
// @Router /products/{id} [delete]
// @Security OAuth2Password
func (controller *ProductController) delete(c echo.Context) error {
	id, err := utils.ConvertStringToInt(c.Param("id"))

	tenantId, tenantIdParseErr := utils.ConvertInterfaceToInt(c.Get(tenantIdHeader))
	if err != nil || (tenantIdParseErr != nil) {
		return c.JSON(400, commons.ApiResponse{Data: nil,
			Message: controller.localization.LoadMessage(c, localization.BadRequest)})
	}
	err = controller.service.DeleteById(uint(id), int(tenantId))
	if err != nil {
		return c.JSON(
			http.StatusBadRequest,
			commons.ApiResponse{
				Message:      controller.localization.LoadMessage(c, err.Error()),
				ResponseCode: commons.RESP_CODE_OK,
				Data:         nil,
			})
	}

	go controller.logService.CreateLog(int(tenantId), c.Get(authenticatedUser), actionTypes.DELETE, "delete journal", nil)
	return c.JSON(
		http.StatusOK,
		commons.ApiResponse{Message: controller.localization.LoadMessage(c, localization.SuccessDeleted)})

}

// @Summary list Products
// @Tags Product
// @Accept json
// @Produce json
// @Param X-TenantID header int true "X-TenantID"
// @Param page query int false "page"
// @Param perPage query int false "perPage"
// @Param orderBy query string false "orderBy"
// @Param filters query string false "filters"
// @Param output query string false "pdf"
// @Success 200 {array} models.Product
// @Router /products [get]
// @Security OAuth2Password
func (controller *ProductController) findAll(c echo.Context) error {

	tenantId, err := utils.ConvertInterfaceToInt(c.Get(tenantIdHeader))
	if err != nil {
		return c.JSON(400, commons.ApiResponse{Data: nil,
			Message: controller.localization.LoadMessage(c, localization.BadRequest)})
	}

	output := c.QueryParam("output")
	ignorePagination := false

	if output != "" && strings.TrimSpace(output) != "" {
		if output == excelFile {
			ignorePagination = true
		}
	}

	//tenant := services.NewTenantService(controller.service.DB).FindById(uint(tenantId))
	orderBy := c.Get("orderBy").(*commons.Ordering)
	filtering := c.Get("filters").(*[]commons.Filtering)

	result := controller.service.FindAll(
		int(tenantId),
		c.Get("page").(uint),
		c.Get("perPage").(uint),
		orderBy,
		filtering,
		ignorePagination,
	)

	message := controller.localization.LoadMessage(c, localization.ObjectFound)
	data := result.Data.(*[]models.Product)
	if output != "" && output == excelFile {
		excelResult, err := controller.service.GetExcelReport(data)
		if err == nil {

			writeContextBinaryHeaders(c, fmt.Sprintf("products"), xlsx)
			c.Response().Write(excelResult)
			return nil

		} else {

			utils.Log("error", err.Error())
			return c.JSON(http.StatusInternalServerError, commons.ApiResponse{
				Message:         controller.localization.LoadMessage(c, error_messages.ReportServerError),
				OriginalMessage: err.Error(),
				ResponseCode:    http.StatusInternalServerError,
			})
		}
	}

	if data != nil && len(*data) == 0 {
		message = controller.localization.LoadMessage(c, localization.ObjectListIsEmpty)
	}

	return c.JSON(http.StatusOK, commons.ApiResponse{
		Data:         result.Data,
		Pagination:   result.Pagination,
		OrderBy:      result.OrderBy,
		Filters:      result.Filters,
		ResponseCode: commons.RESP_CODE_OK,
		Message:      message})

}

func (controller *ProductController) FastSearch(c echo.Context) error {

	tenantId, err := utils.ConvertInterfaceToInt(c.Get(tenantIdHeader))
	if err != nil {
		return c.JSON(400, commons.ApiResponse{Data: nil,
			Message: controller.localization.LoadMessage(c, localization.BadRequest)})
	}

	filter := c.QueryParam("filter")
	catStr := c.QueryParam("category_id")
	categoryId, err := utils.ConvertStringToInt(catStr)
	if err != nil {
		categoryId = 0
	}
	if categoryId < 0 {
		categoryId = 0
	}

	excludeServicesStr := c.QueryParam("exclude_services")
	excludeServices, err := strconv.ParseBool(excludeServicesStr)
	if err != nil {
		excludeServices = false
	}

	result, err := controller.service.FastSearch(filter, uint64(categoryId), excludeServices, tenantId)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, commons.ApiResponse{
			Data:         result,
			ResponseCode: commons.RESP_CODE_UNKNOWN_ERROR,
			Message:      controller.localization.LoadMessage(c, err.Error())})
	}
	message := controller.localization.LoadMessage(c, localization.ObjectFound)

	return c.JSON(http.StatusOK, commons.ApiResponse{
		Data:         result,
		ResponseCode: commons.RESP_CODE_OK,
		Message:      message})
}

func (controller *ProductController) createByExcel(c echo.Context) error {

	file, err := c.FormFile("productsFile")

	if err != nil {
		utils.Log("error", err.Error())
	}

	tenantId, err := utils.ConvertInterfaceToInt(c.Get(tenantIdHeader))
	if err != nil {
		return c.JSON(http.StatusBadRequest, commons.ApiResponse{Data: nil,
			Message: controller.localization.LoadMessage(c, localization.BadRequest)})
	}

	err = controller.service.CreateByExcelFile(file, tenantId)

	if err != nil {
		return c.JSON(http.StatusBadRequest, commons.ApiResponse{Data: nil,
			Message: controller.localization.LoadMessage(c, err.Error())})
	}

	return c.JSON(http.StatusOK, commons.ApiResponse{
		Message:         messages.SuccessCreated,
		OriginalMessage: controller.localization.LoadMessage(c, localization.SuccessCreated),
		ResponseCode:    http.StatusOK,
	})
}
