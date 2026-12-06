package controllers

import (
	"github.com/labstack/echo/v4"
	"goledger/commons"
	"goledger/goledger-api/localization"
	"goledger/goledger-api/middlewares"
	"goledger/goledger-api/response"
	"goledger/goledger-core/models"
	"goledger/goledger-core/services"
	"goledger/utils"
	"gorm.io/gorm"
	"net/http"
)

type ProductCategoryController struct {
	service      *services.ProductCategoryService
	logService   *services.UserLogService
	localization *localization.Localization
}

/*
* Initialize the Controller
* It will create new instance of AccountService and then
* will create routes for CRUD
 */
func (controller *ProductCategoryController) Initialize(router *echo.Group, db *gorm.DB) {
	controller.service = services.NewProductCategoryService(db)
	controller.logService = services.NewUserLogService(db)

	controller.localization = localization.NewLocalization()

	router.POST("", controller.create)
	router.GET("", controller.findAll, middlewares.PaginationMiddleware, middlewares.OrderingMiddleware, middlewares.FilteringMiddlerware)
	router.GET("/:id", controller.find)
	router.PUT("/:id", controller.update)
	router.DELETE("/:id", controller.delete)
	router.POST("/search", controller.findAll, middlewares.PaginationMiddleware, middlewares.OrderingMiddleware, middlewares.FilteringMiddlerware)
	router.POST("/:id/clone-structure", controller.cloneStructure)

}

// @Summary clone a product category subtree and its product structure
// @Tags ProductCategory
// @Accept json
// @Produce json
// @Param X-TenantID header int true "X-TenantID"
// @Param Id path int true "Source category ID"
// @Param input body services.CloneProductCategoryRequest true "Destination parent and optional root name"
// @Success 201 {object} services.CloneProductCategoryResult
// @Router /product-categories/{id}/clone-structure [post]
// @Security OAuth2Password
func (controller *ProductCategoryController) cloneStructure(c echo.Context) error {
	id, err := utils.ConvertStringToInt(c.Param("id"))
	tenantID, tenantErr := utils.ConvertInterfaceToInt(c.Get(tenantIdHeader))
	if err != nil || tenantErr != nil || id <= 0 {
		return c.JSON(http.StatusBadRequest, commons.ApiResponse{Message: controller.localization.LoadMessage(c, localization.BadRequest)})
	}
	var input services.CloneProductCategoryRequest
	if err := c.Bind(&input); err != nil {
		return c.JSON(http.StatusBadRequest, commons.ApiResponse{Message: controller.localization.LoadMessage(c, localization.BadRequest)})
	}
	result, err := controller.service.CloneStructure(uint64(id), tenantID, input)
	if err != nil {
		return response.NewBadRequestWithDatabaseLocalizeError(c, "product_categories_", err)
	}
	return c.JSON(http.StatusCreated, commons.ApiResponse{
		Message:      controller.localization.LoadMessage(c, localization.SuccessCreated),
		ResponseCode: commons.RESP_CODE_OK,
		Data:         result,
	})
}

// @Summary create ProductCategory
// @Tags ProductCategory
// @Param X-TenantID header int true "X-TenantID"
// @Param ProductCategory body models.ProductCategory true "ProductCategory"
// @Accept json
// @Produce json
// @Success 200 {object} models.ProductCategory
// @Router /product-categories [post]
// @Security OAuth2Password
func (controller *ProductCategoryController) create(ctx echo.Context) error {
	model := models.ProductCategory{}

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
		msg := localization.GetLocalizedDatabaseError(ctx, err, "product_categories_")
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

// @Summary find ProductCategory by id
// @Tags ProductCategory
// @Accept json
// @Param X-TenantID header int true "X-TenantID"
// @Param Id path int true "Id"
// @Param output query string false "pdf"
// @Produce json
// @Success 200 {object} models.ProductCategory
// @Router /product-categories/{id} [get]
// @Security OAuth2Password
func (controller *ProductCategoryController) find(c echo.Context) error {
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
	if model.ID != uint64(id) || err != nil {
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

// @Summary update ProductCategory
// @Tags ProductCategory
// @Accept json
// @Param X-TenantID header int true "X-TenantID"
// @Param Id path int true "Id"
// @Param ProductCategory body models.ProductCategory true "ProductCategory"
// @Produce json
// @Success 200 {object} models.ProductCategory
// @Router /product-categories/{id} [put]
// @Security OAuth2Password
func (controller *ProductCategoryController) update(c echo.Context) error {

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

	model := models.ProductCategory{}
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

// @Summary delete ProductCategory
// @Tags ProductCategory
// @Accept json
// @Produce json
// @Param X-TenantID header int true "X-TenantID"
// @Param Id path int true "Id"
// @Success 200 {object} models.ProductCategory
// @Router /product-categories/{id} [delete]
// @Security OAuth2Password
func (controller *ProductCategoryController) delete(c echo.Context) error {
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

// @Summary list ProductCategory
// @Tags ProductCategory
// @Accept json
// @Produce json
// @Param X-TenantID header int true "X-TenantID"
// @Param page query int false "page"
// @Param perPage query int false "perPage"
// @Param orderBy query string false "orderBy"
// @Param filters query string false "filters"
// @Param output query string false "pdf"
// @Success 200 {array} models.ProductCategory
// @Router /product-categories [get]
// @Security OAuth2Password
func (controller *ProductCategoryController) findAll(c echo.Context) error {

	tenantId, err := utils.ConvertInterfaceToInt(c.Get(tenantIdHeader))
	if err != nil {
		return c.JSON(400, commons.ApiResponse{Data: nil,
			Message: controller.localization.LoadMessage(c, localization.BadRequest)})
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
	)

	message := controller.localization.LoadMessage(c, localization.ObjectFound)
	data := result.Data.(*[]models.ProductCategory)
	if len(*data) == 0 {
		message = controller.localization.LoadMessage(c, localization.ObjectListIsEmpty)
	}

	output := c.QueryParam("output")

	if output != "" {

		//jDto := dtos.JournalsListReportDTO{
		//	Journals:    *data,
		//	CompanyName: tenant.Name,
		//}
		//
		//for _, filter := range *filtering {
		//	fmt.Println(filter)
		//	if filter.FieldName == "code" {
		//		if reflect.TypeOf(filter.Value).Kind() == reflect.Slice {
		//			value := filter.Value.([]interface{})
		//			if len(value) > 1 {
		//				jDto.FromCode = fmt.Sprintf("%s", value[0])
		//				jDto.ToCode = fmt.Sprintf("%s", value[1])
		//			}
		//		}
		//	}
		//	if filter.FieldName == "journals.datetime" {
		//
		//		if reflect.TypeOf(filter.Value).Kind() == reflect.Slice {
		//			value := filter.Value.([]interface{})
		//			if len(value) > 1 {
		//				jDto.FromDate = fmt.Sprintf("%s", value[0])
		//				jDto.ToDate = fmt.Sprintf("%s", value[1])
		//			}
		//		}
		//	}
		//
		//	if filter.FieldName == "journals.id" {
		//
		//		if reflect.TypeOf(filter.Value).Kind() == reflect.Slice {
		//			value := filter.Value.([]interface{})
		//			if len(value) > 1 {
		//				jDto.FromCode = fmt.Sprintf("%s", value[0])
		//				jDto.ToCode = fmt.Sprintf("%s", value[1])
		//			}
		//		}
		//	}
		//
		//	if filter.FieldName == "transactions.default_account_id" {
		//		dfId, err := utils.ConvertStringToInt(filter.Value.(string))
		//		if err == nil {
		//			account := services.NewAccountService(controller.service.DB).FindById(uint64(dfId), int(tenantId))
		//			jDto.AccountName = account.Name
		//			fmt.Println(jDto.AccountName)
		//		}
		//	}
		//}
		//if output == pdfFile {
		//	result, err := utils.GetJournlasListPdfReport(jDto, *tenant)
		//	if err != nil {
		//		return response.NewConflictWithMessage(c, localization.ReportServerError, true, err)
		//	}
		//	writeContextBinaryHeaders(c, "journals-list", pdfFile)
		//	c.Response().Write(result)
		//	return nil
		//} else if output == excelFile {
		//	writeContextBinaryHeaders(c, "journals-list", xlsx)
		//	result, err := utils.GenerateJournalsListExcelReport(jDto)
		//	if err != nil {
		//	}
		//	c.Response().Write(result)
		//	return nil
		//}
	}

	return c.JSON(http.StatusOK, commons.ApiResponse{
		Data:         result.Data,
		Pagination:   result.Pagination,
		OrderBy:      result.OrderBy,
		Filters:      result.Filters,
		ResponseCode: commons.RESP_CODE_OK,
		Message:      message})
}
