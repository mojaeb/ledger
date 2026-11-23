package controllers

import (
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
	"goledger/grpc_reports/inventory"
	"goledger/utils"
	"gorm.io/gorm"
	"net/http"
	"reflect"
	"strings"
	"time"
)

type InventoryController struct {
	service      *services.InventoryService
	logService   *services.UserLogService
	localization *localization.Localization
}

/*
* Initialize the Controller
* It will create new instance of AccountService and then
* will create routes for CRUD
 */
func (controller *InventoryController) Initialize(router *echo.Group, db *gorm.DB) {
	controller.service = services.NewInventoryService(db)
	controller.logService = services.NewUserLogService(db)

	controller.localization = localization.NewLocalization()

	router.POST("", controller.create)
	router.GET("", controller.findAll, middlewares.PaginationMiddleware, middlewares.OrderingMiddleware, middlewares.FilteringMiddlerware)
	router.GET("/:id", controller.find)
	router.PUT("/:id", controller.update)
	router.DELETE("/:id", controller.delete)
	router.POST("/search", controller.findAll, middlewares.PaginationMiddleware, middlewares.OrderingMiddleware, middlewares.FilteringMiddlerware)
	router.POST("/product-cardex", controller.getProductCardex, middlewares.PaginationMiddleware)
	router.GET("/aggregate-report", controller.aggregateReport, middlewares.PaginationMiddleware)
	router.GET("/generate-journals", controller.generateJournals)
}

// @Summary create inventory Record
// @Tags inventory
// @inventory
// @Param X-TenantID header int true "X-TenantID"
// @Param inventory body inventory true "inventory"
// @Accept json
// @Produce json
// @Schema inventory
// @Success 200 {object} inventory
// @Router /inventory [post]
// @Security OAuth2Password
func (controller *InventoryController) create(ctx echo.Context) error {
	model := models.InventorySheet{}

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

	if model.BookId == 0 {
		book := ctx.Get("book")
		if book == nil {
			return ctx.JSON(
				http.StatusBadRequest,
				commons.ApiResponse{
					Message:      commons.ResponseText(commons.RESP_BOOK_NOTFOUND),
					ResponseCode: commons.RESP_BOOK_NOTFOUND,
				})
		}

		if ctx.QueryParam("bookId") != "" {
			bookIdStr := ctx.QueryParam("bookId")

			bookId, err := utils.ConvertStringToInt(bookIdStr)

			if err != nil {
				return response.NewBadRequest(ctx, err)
			}

			model.BookId = uint64(bookId)
		} else {
			model.BookId = book.(*models.Book).ID
		}
	}
	result, err := controller.service.Create(&model, tenantId, nil, false, false)

	if err != nil {
		return ctx.JSON(
			http.StatusBadRequest,
			commons.ApiResponse{
				Data:         nil,
				ResponseCode: commons.RESP_CODE_UNKNOWN_ERROR,
				Message:      controller.localization.LoadMessage(ctx, err.Error()),
			},
		)
	}

	return ctx.JSON(
		http.StatusCreated,
		commons.ApiResponse{
			Message:      controller.localization.LoadMessage(ctx, localization.SuccessCreated),
			ResponseCode: commons.RESP_CODE_OK,
			Data:         result,
		})

}

// @Summary find inventory by id
// @Tags inventory
// @inventory
// @Accept json
// @Param X-TenantID header int true "X-TenantID"
// @Param Id path int true "Id"
// @Param output query string false "pdf"
// @Produce json
// @Schema inventory
// @Success 200 {object} inventory
// @Router /inventory/{id} [get]
// @Security OAuth2Password
func (controller *InventoryController) find(c echo.Context) error {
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
		if output == "pdf" {
			tenant := services.NewTenantService(controller.service.DB).FindById(uint(tenantId))
			result, err := inventory.GetSheetDetailsPdfReport(model, tenant)
			if err != nil {
				return response.NewConflictWithMessage(c, localization.ReportServerError, true, err)
			}
			writeContextBinaryHeaders(c, "inventory", pdfFile)
			c.Response().Write(result)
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

// @Summary update inventory
// @Tags inventory
// @inventory
// @Accept json
// @Param X-TenantID header int true "X-TenantID"
// @Param Id path int true "Id"
// @Param inventory body inventory true "inventory"
// @Produce json
// @Schema inventory
// @Success 200 {object} inventory
// @Router /inventory/{id} [put]
// @Security OAuth2Password
func (controller *InventoryController) update(c echo.Context) error {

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

	model := models.InventorySheet{}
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
	if model.BookId == 0 {
		book := c.Get("book")
		if book == nil {
			return c.JSON(
				http.StatusBadRequest,
				commons.ApiResponse{
					Message:      controller.localization.LoadMessage(c, commons.ResponseText(commons.RESP_BOOK_NOTFOUND)),
					ResponseCode: commons.RESP_BOOK_NOTFOUND,
				})
		}

		if c.QueryParam("bookId") != "" {
			bookIdStr := c.QueryParam("bookId")

			bookId, err := utils.ConvertStringToInt(bookIdStr)

			if err != nil {
				return response.NewBadRequest(c, err)
			}

			model.BookId = uint64(bookId)
		} else {
			model.BookId = book.(*models.Book).ID
		}
	}
	model.ID = uint64(id)
	updated, err := controller.service.Update(&model, tenantId, nil, false)

	if err != nil {
		return c.JSON(
			http.StatusBadRequest,
			controller.localization.GetResponseWithError(&c, err))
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

// @Summary delete inventory
// @Tags inventory
// @inventory
// @Accept json
// @Produce json
// @Param X-TenantID header int true "X-TenantID"
// @Param Id path int true "Id"
// @Schema inventory
// @Success 200 {object} inventory
// @Router /inventory/{id} [delete]
// @Security OAuth2Password
func (controller *InventoryController) delete(c echo.Context) error {
	id, err := utils.ConvertStringToInt(c.Param("id"))

	tenantId, tenantIdParseErr := utils.ConvertInterfaceToInt(c.Get(tenantIdHeader))
	if err != nil || (tenantIdParseErr != nil) {
		return c.JSON(400, commons.ApiResponse{Data: nil,
			Message: controller.localization.LoadMessage(c, localization.BadRequest)})
	}
	err = controller.service.DeleteById(uint64(id), tenantId, nil)
	if err != nil {
		return c.JSON(
			http.StatusBadRequest,
			controller.localization.GetResponseWithError(&c, err))
	}

	go controller.logService.CreateLog(int(tenantId), c.Get(authenticatedUser), actionTypes.DELETE, "delete journal", nil)
	return c.JSON(
		http.StatusOK,
		commons.ApiResponse{Message: controller.localization.LoadMessage(c, localization.SuccessDeleted)})

}

// @Summary get all InventoryIncomees
// @Tags inventory
// @inventory
// @Accept json
// @Produce json
// @Schema inventory
// @Param X-TenantID header int true "X-TenantID"
// @Param page query int false "page"
// @Param perPage query int false "perPage"
// @Param orderBy query string false "orderBy"
// @Param filters query string false "filters"
// @Param output query string false "pdf"
// @Success 200 {array} inventory
// @Router /inventory [get]
// @Security OAuth2Password
func (controller *InventoryController) findAll(c echo.Context) error {

	tenantId, err := utils.ConvertInterfaceToInt(c.Get(tenantIdHeader))
	if err != nil {
		return c.JSON(400, commons.ApiResponse{Data: nil,
			Message: controller.localization.LoadMessage(c, localization.BadRequest)})
	}

	//tenant := services.NewTenantService(controller.service.DB).FindById(uint(tenantId))
	orderBy := c.Get("orderBy").(*commons.Ordering)
	filtering := c.Get("filters").(*[]commons.Filtering)
	output := c.QueryParam("output")
	ignorePagination := false
	if output != "" && output == pdfFile {
		ignorePagination = true
	}

	result := controller.service.FindAll(
		int(tenantId),
		c.Get("page").(uint),
		c.Get("perPage").(uint),
		orderBy,
		filtering,
		ignorePagination,
	)

	message := controller.localization.LoadMessage(c, localization.ObjectFound)
	data := result.Data.(*[]models.InventorySheet)
	if len(*data) == 0 {
		message = controller.localization.LoadMessage(c, localization.ObjectListIsEmpty)
	}

	if output != "" {
		if output == "pdf" {
			tenant := services.NewTenantService(controller.service.DB).FindById(uint(tenantId))
			filter := dtos.ReportFilter{}
			for _, filterReq := range *filtering {
				if filterReq.FieldName == "person_id" {
					personId := filterReq.Value.(float64)

					person := services.NewExtraAccountService(controller.service.DB).FindById(uint64(personId), int(tenantId))

					if person != nil {
						filter.PersonName = person.Name
					}

				}

				if filterReq.FieldName == "warehouse_id" {
					warehouseId := filterReq.Value.(float64)

					warehouse, warehouseErr := services.NewWarehouseService(controller.service.DB).FindById(uint(warehouseId), int(tenantId))

					if warehouse != nil && warehouseErr != nil {
						filter.WarehouseName = warehouse.Name
					}

				}

				if filterReq.FieldName == "date_time" {
					if reflect.TypeOf(filterReq.Value).Kind() == reflect.Slice {
						value := filterReq.Value.([]interface{})
						if len(value) > 1 {
							fromDate := value[0].(string)
							toDate := value[1].(string)

							filter.FromDate = &fromDate
							filter.ToDate = &toDate
						}
					}
				}

			}

			result, err := inventory.GetSheetListPdfReport(data, tenant, filter)
			if err != nil {
				return response.NewConflictWithMessage(c, localization.ReportServerError, true, err)
			}
			writeContextBinaryHeaders(c, "inventory-list", pdfFile)
			c.Response().Write(result)
			return nil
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

// @Summary get all InventoryRecords
// @Tags InventoryRecord
// @InventoryRecord
// @Accept json
// @Produce json
// @Schema InventoryRecord
// @Param X-TenantID header int true "X-TenantID"
// @Param page query int false "page"
// @Param perPage query int false "perPage"
// @Param orderBy query string false "orderBy"
// @Param filters query string false "filters"
// @Param output query string false "pdf"
// @Success 200 {array} InventoryRecord
// @Router /inventory/records [get]
// @Security OAuth2Password
func (controller *InventoryController) getProductCardex(c echo.Context) error {
	model := dtos.ProductCardexReportInputDto{}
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
	model.Page = c.Get("page").(uint)
	model.PerPage = c.Get("perPage").(uint)

	if model.BookId == 0 {
		book := c.Get("book")
		if book == nil {
			return c.JSON(
				http.StatusBadRequest,
				commons.ApiResponse{
					Message:      controller.localization.LoadMessage(c, commons.ResponseText(commons.RESP_BOOK_NOTFOUND)),
					ResponseCode: commons.RESP_BOOK_NOTFOUND,
				})
		}

		if c.QueryParam("bookId") != "" {
			bookIdStr := c.QueryParam("bookId")

			bookId, err := utils.ConvertStringToInt(bookIdStr)

			if err != nil {
				return response.NewBadRequest(c, err)
			}

			model.BookId = uint64(bookId)
		} else {
			model.BookId = book.(*models.Book).ID
		}
	}

	result, err := controller.service.ProductCardexReport(model)
	if err != nil {
		return c.JSON(http.StatusBadRequest,
			commons.ApiResponse{
				Message:      controller.localization.LoadMessage(c, err.Error()),
				ResponseCode: commons.RESP_CODE_UNKNOWN_ERROR,
			})
	}
	message := controller.localization.LoadMessage(c, localization.ObjectFound)

	output := c.QueryParam("output")

	if output != "" {
		if output == pdfFile {
			tenant := services.NewTenantService(controller.service.DB).FindById(uint(tenantId))
			records := result.Data.(dtos.ProductCardexOutputDto)

			filter := dtos.ReportFilter{}

			if model.WarehouseId > 0 {
				warehouse, warehouseErr := services.NewWarehouseService(controller.service.DB).FindById(uint(model.WarehouseId), int(tenantId))
				if warehouse != nil && warehouseErr != nil {
					filter.WarehouseName = warehouse.Name
				}

			}

			if model.FromDate != nil {
				fromDate := model.FromDate.Format(config.Layout)
				filter.FromDate = &fromDate
			}

			if model.ToDate != nil {
				toDate := model.ToDate.Format(config.Layout)
				filter.ToDate = &toDate
			}

			if model.ProductId > 0 {
				product, err := services.NewProductService(controller.service.DB).FindById(uint(model.ProductId), int(tenantId))
				if err == nil && product != nil {
					filter.ProductName = product.Title
				}
			}

			output, err := inventory.GetCardexPdfReport(records, tenant, filter)

			if err != nil {
				return response.NewConflictWithMessage(c, localization.ReportServerError, true, err)
			}
			writeContextBinaryHeaders(c, "inventory-cardex-report", pdfFile)
			c.Response().Write(output)
			return nil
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

// @Summary get all InventoryRecords
// @Tags InventoryRecord
// @InventoryRecord
// @Accept json
// @Produce json
// @Schema InventoryRecord
// @Param X-TenantID header int true "X-TenantID"
// @Param page query int false "page"
// @Param perPage query int false "perPage"
// @Param orderBy query string false "orderBy"
// @Param filters query string false "filters"
// @Param output query string false "pdf"
// @Success 200 {array} InventoryRecord
// @Router /inventory/records [get]
// @Security OAuth2Password
func (controller *InventoryController) aggregateReport(c echo.Context) error {

	tenantId, err := utils.ConvertInterfaceToInt(c.Get(tenantIdHeader))
	if err != nil {
		return c.JSON(400, commons.ApiResponse{Data: nil,
			Message: controller.localization.LoadMessage(c, localization.BadRequest)})
	}

	//tenant := services.NewTenantService(controller.service.DB).FindById(uint(tenantId))
	bookIdStr := c.QueryParam("bookId")
	output := c.QueryParam("output")
	output = strings.TrimSpace(output)
	bookId, err := utils.ConvertStringToInt(bookIdStr)

	if err != nil {
		return response.NewBadRequest(c, err)
	}

	model := dtos.AggregateReportInputDto{
		TenantId:    tenantId,
		BookId:      bookId,
		Page:        c.Get("page").(uint),
		PerPage:     c.Get("perPage").(uint),
		WarehouseId: 0,
		ProductId:   0,
	}
	fromDate, err := time.Parse(config.DateTimeFormat, c.QueryParam("from_date"))
	if err == nil {
		model.FromDate = &fromDate
	} else {
		model.FromDate = nil
	}
	toDate, err := time.Parse(config.DateTimeFormat, c.QueryParam("to_date"))
	if err == nil {
		model.ToDate = &toDate
	} else {
		model.ToDate = nil
	}

	productIdStr := c.QueryParam("product_id")

	productId, err := utils.ConvertStringToInt(productIdStr)
	if err == nil {
		model.ProductId = uint64(productId)
	}

	warehouseIdStr := c.QueryParam("warehouse_id")
	warehouseId, err := utils.ConvertStringToInt(warehouseIdStr)
	if err == nil {
		model.WarehouseId = uint64(warehouseId)
	}

	ignorePagination := false

	if output != "" {
		ignorePagination = true
	}

	result := controller.service.AggregateReport(model, ignorePagination)

	message := controller.localization.LoadMessage(c, localization.ObjectFound)

	if result.Data == nil {

		return c.JSON(http.StatusOK, commons.ApiResponse{
			Data:         result.Data,
			Pagination:   result.Pagination,
			OrderBy:      nil,
			Filters:      nil,
			ResponseCode: commons.RESP_CODE_OK,
			Message:      message})
	}

	data := result.Data.(*dtos.AggregateReportDto)

	if output != "" {

		filter := dtos.ReportFilter{}

		fromDate := c.QueryParam("from_date")
		toDate := c.QueryParam("to_date")

		if fromDate != "" {
			filter.FromDate = &fromDate
		}

		if toDate != "" {
			filter.ToDate = &toDate
		}

		if productIdStr != "" {
			product, err := services.NewProductService(controller.service.DB).FindById(uint(productId), int(tenantId))
			if err == nil && product != nil {
				filter.ProductName = product.Title
			}
		}

		if warehouseIdStr != "" {
			warehouse, err := services.NewWarehouseService(controller.service.DB).FindById(uint(warehouseId), int(tenantId))

			if err == nil && warehouse != nil {
				filter.WarehouseName = warehouse.Name
			}
		}

		if output == "pdf" {
			tenant := services.NewTenantService(controller.service.DB).FindById(uint(tenantId))
			result, err := inventory.GetAggregateListPdfReport(data, tenant, filter)
			if err != nil {
				return response.NewConflictWithMessage(c, localization.ReportServerError, true, err)
			}

			writeContextBinaryHeaders(c, "inventory-aggregate", pdfFile)
			c.Response().Write(result)
		} else if output == excelFile {

			report, err := controller.service.GetAggregateExcelReport(data)

			if err != nil {
				utils.Log("error", err.Error())
				return c.JSON(http.StatusInternalServerError, commons.ApiResponse{
					Message:         controller.localization.LoadMessage(c, error_messages.ReportServerError),
					OriginalMessage: err.Error(),
					ResponseCode:    http.StatusInternalServerError,
				})

			} else {

				writeContextBinaryHeaders(c, "inventory-aggregate", xlsx)
				c.Response().Write(report)
			}
		}

		return nil
	}

	return c.JSON(http.StatusOK, commons.ApiResponse{
		Data:         result.Data,
		Pagination:   result.Pagination,
		OrderBy:      nil,
		Filters:      nil,
		ResponseCode: commons.RESP_CODE_OK,
		Message:      message})
}

func (controller *InventoryController) generateJournals(c echo.Context) error {

	tenantId, tIdErr := utils.ConvertInterfaceToInt(c.Get(tenantIdHeader))
	if tIdErr != nil {
		utils.Log("error", tIdErr)
		return c.JSON(
			http.StatusBadRequest,
			commons.ApiResponse{
				Message:      controller.localization.LoadMessage(c, localization.BadRequest),
				ResponseCode: commons.RESP_CODE_UNKNOWN_ERROR,
			})
	}

	book := c.Get("book").(*models.Book)
	if book == nil {
		return c.JSON(
			http.StatusBadRequest,
			commons.ApiResponse{
				Message:      controller.localization.LoadMessage(c, commons.ResponseText(commons.RESP_BOOK_NOTFOUND)),
				ResponseCode: commons.RESP_BOOK_NOTFOUND,
			})
	}

	errs := controller.service.GenerateJournals(tenantId, int64(book.ID))

	if errs == nil || len(errs) == 0 {

		return c.JSON(
			http.StatusOK,
			commons.ApiResponse{
				Message:      controller.localization.LoadMessage(c, commons.ResponseText(commons.RESP_CODE_OK)),
				ResponseCode: commons.RESP_CODE_OK,
			})
	} else {

		var messages []string

		for _, err := range errs {
			messages = append(messages, controller.localization.LoadMessage(c, err.Error()))
		}
		return c.JSON(
			http.StatusBadRequest,
			commons.ApiResponse{
				Message:      messages,
				ResponseCode: commons.RESP_CODE_UNKNOWN_ERROR,
			})
	}

}
