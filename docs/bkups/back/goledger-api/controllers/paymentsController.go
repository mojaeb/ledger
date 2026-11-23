package controllers

import (
	"fmt"
	"github.com/labstack/echo/v4"
	"goledger/commons"
	"goledger/goledger-api/localization"
	"goledger/goledger-api/middlewares"
	"goledger/goledger-api/response"
	"goledger/goledger-core/dtos"
	"goledger/goledger-core/error_messages"
	"goledger/goledger-core/models"
	"goledger/goledger-core/services"
	"goledger/grpc_reports/payments"
	"goledger/utils"
	"gorm.io/gorm"
	"net/http"
	"reflect"
)

type PaymentController struct {
	service      *services.PaymentService
	logService   *services.UserLogService
	localization *localization.Localization
}

/*
* Initialize the Controller
* It will create new instance of AccountService and then
* will create routes for CRUD
 */
func (controller *PaymentController) Initialize(router *echo.Group, db *gorm.DB) {
	controller.service = services.NewPaymentService(db)
	controller.logService = services.NewUserLogService(db)

	controller.localization = localization.NewLocalization()

	router.POST("", controller.create)
	router.GET("", controller.findAll, middlewares.PaginationMiddleware, middlewares.OrderingMiddleware, middlewares.FilteringMiddlerware)
	router.GET("/:id", controller.find)
	router.PUT("/:id", controller.update)
	router.DELETE("/:id", controller.delete)
	router.POST("/search", controller.findAll, middlewares.PaginationMiddleware, middlewares.OrderingMiddleware, middlewares.FilteringMiddlerware)

}

// @Summary create Payment
// @Tags Payment
// @Payment
// @Param X-TenantID header int true "X-TenantID"
// @Param Payment body Payment true "Payment"
// @Accept json
// @Produce json
// @Schema Payment
// @Success 200 {object} Payment
// @Router /Receives [post]
// @Security OAuth2Password
func (controller *PaymentController) create(ctx echo.Context) error {
	model := models.Payment{}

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
	if model.BookID == 0 {
		book := ctx.Get("book")
		if book == nil {
			return response.NewNotFoundErrorWithMessage(ctx, commons.BOOK_NOT_FOUND, true)
		}

		if ctx.QueryParam("bookId") != "" {
			bookIdStr := ctx.QueryParam("bookId")

			bookId, err := utils.ConvertStringToInt(bookIdStr)

			if err != nil {
				return response.NewBadRequest(ctx, err)
			}

			model.BookID = uint64(bookId)
		} else {
			book := book.(*models.Book)
			if book.ID == 0 {
				return response.NewBadRequest(ctx)
			}
			model.BookID = book.ID
		}
	}

	result, err := controller.service.Create(&model, tenantId, nil)

	if err != nil {
		return ctx.JSON(
			http.StatusBadRequest,
			controller.localization.GetResponseWithError(&ctx, err))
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

// @Summary find receive by id
// @Tags Payment
// @Payment
// @Accept json
// @Param X-TenantID header int true "X-TenantID"
// @Param Id path int true "Id"
// @Param output query string false "pdf"
// @Produce json
// @Schema Payment
// @Success 200 {object} Payment
// @Router /receives/{id} [get]
// @Security OAuth2Password
func (controller *PaymentController) find(c echo.Context) error {
	id, err := utils.ConvertStringToInt(c.Param("id"))
	var filter dtos.ReportFilter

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
	model, err := controller.service.FindById(uint64(id), tenantId)
	if model.ID != uint64(id) || err != nil {
		return c.JSON(
			http.StatusNotFound,
			commons.ApiResponse{
				Data:         nil,
				Message:      controller.localization.LoadMessage(c, localization.NotFound),
				ResponseCode: commons.RESP_CODE_NOTFOUND,
			})
	}
	tenant := services.NewTenantService(controller.service.DB).FindById(uint(tenantId))
	output := c.QueryParam("output")
	if output != "" {
		if output == pdfFile {

			responseBytes, err := payments.GetPaymentReceiptListPdfReport(model, tenant, filter)

			if err != nil {
				utils.Log("error", err.Error())
				return response.NewConflictWithMessage(c, localization.ReportServerError, true, err)
			}

			writeContextBinaryHeaders(c, fmt.Sprintf("payment-receipt-%d", id), pdfFile)
			c.Response().Write(responseBytes)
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

// @Summary update receive
// @Tags Payment
// @Payment
// @Accept json
// @Param X-TenantID header int true "X-TenantID"
// @Param Id path int true "Id"
// @Param Payment body Payment true "Payment"
// @Produce json
// @Schema Payment
// @Success 200 {object} Payment
// @Router /receives/{id} [put]
// @Security OAuth2Password
func (controller *PaymentController) update(c echo.Context) error {

	id, err := utils.ConvertStringToInt(c.Param("id"))

	tenantId, tenantIdParseErr := utils.ConvertInterfaceToInt(c.Get(tenantIdHeader))
	if err != nil || (tenantIdParseErr != nil) {
		return c.JSON(400, commons.ApiResponse{Data: nil,
			Message: controller.localization.LoadMessage(c, localization.BadRequest)})
	}

	j, _ := controller.service.FindById(uint64(id), tenantId)

	if j == nil || j.ID == 0 {
		return response.NewNotFoundError(c)
	}

	model := models.Payment{}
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
	if model.BookID == 0 {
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

			model.BookID = uint64(bookId)
		} else {
			model.BookID = book.(*models.Book).ID
		}
	}
	model.ID = uint64(id)
	result, err := controller.service.Update(&model, tenantId, nil)

	if err != nil {
		return c.JSON(
			http.StatusBadRequest,
			commons.ApiResponse{
				Data:         nil,
				ResponseCode: commons.RESP_CODE_UNKNOWN_ERROR,
				Message:      controller.localization.LoadMessage(c, err.Error()),
			})

	}

	if result != nil && result.ID != 0 {
		go controller.logService.CreateLog(int(tenantId), c.Get(authenticatedUser), actionTypes.CREATE, "created model .", result)
		return c.JSON(
			http.StatusOK,
			commons.ApiResponse{
				Message:      controller.localization.LoadMessage(c, localization.SuccessUpdated),
				ResponseCode: commons.RESP_CODE_OK,
				Data:         result,
			})

	} else {
		msg := localization.GetLocalizedDatabaseError(c, err, "payments_")
		return c.JSON(
			http.StatusBadRequest,
			commons.ApiResponse{
				Message:      controller.localization.LoadMessage(c, localization.BadRequest),
				ResponseCode: commons.RESP_CODE_UNKNOWN_ERROR,
				Data:         msg,
			})
	}

}

// @Summary delete journal
// @Tags Journal
// @Journal
// @Accept json
// @Produce json
// @Param X-TenantID header int true "X-TenantID"
// @Param Id path int true "Id"
// @Schema Journal
// @Success 200 {object} Journal
// @Router /journals/{id} [delete]
// @Security OAuth2Password
func (controller *PaymentController) delete(c echo.Context) error {
	id, err := utils.ConvertStringToInt(c.Param("id"))

	tenantId, tenantIdParseErr := utils.ConvertInterfaceToInt(c.Get(tenantIdHeader))
	if err != nil || (tenantIdParseErr != nil) {
		return c.JSON(400, commons.ApiResponse{Data: nil,
			Message: controller.localization.LoadMessage(c, localization.BadRequest)})
	}
	deleted, err := controller.service.DeleteById(uint64(id), tenantId, nil)
	if err != nil {
		return c.JSON(
			http.StatusBadRequest,
			commons.ApiResponse{
				Message:      controller.localization.LoadMessage(c, err.Error()),
				ResponseCode: commons.RESP_CODE_OK,
				Data:         nil,
			})
	}
	if deleted == 1 {
		go controller.logService.CreateLog(int(tenantId), c.Get(authenticatedUser), actionTypes.DELETE, "delete journal", nil)
		return c.JSON(
			http.StatusOK,
			commons.ApiResponse{Data: deleted, Message: controller.localization.LoadMessage(c, localization.SuccessDeleted)})
	}
	return c.JSON(
		http.StatusNotFound,
		commons.ApiResponse{
			Message: controller.localization.LoadMessage(c, localization.NotFound),
		})
}

// @Summary get all receives
// @Tags Payment
// @Payment
// @Accept json
// @Produce json
// @Schema Payment
// @Param X-TenantID header int true "X-TenantID"
// @Param page query int false "page"
// @Param perPage query int false "perPage"
// @Param orderBy query string false "orderBy"
// @Param filters query string false "filters"
// @Param output query string false "pdf"
// @Success 200 {array} Payment
// @Router /receives [get]
// @Security OAuth2Password
func (controller *PaymentController) findAll(c echo.Context) error {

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
	if output != "" && (output == excelFile || output == pdfFile) {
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
	data := result.Data.(*[]models.Payment)
	if len(*data) == 0 {
		message = controller.localization.LoadMessage(c, localization.ObjectListIsEmpty)
	}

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
		if output == pdfFile {
			filter := dtos.ReportFilter{}
			data := result.Data.(*[]models.Payment)
			tenant := services.NewTenantService(controller.service.DB).FindById(uint(tenantId))

			for _, filterReq := range *filtering {
				if filterReq.FieldName == "description" {
					filter.Description = fmt.Sprintf("%s", filterReq.Value)
				}

				if filterReq.FieldName == "person_id" {
					personId := filterReq.Value.(float64)

					person := services.NewExtraAccountService(controller.service.DB).FindById(uint64(personId), int(tenantId))

					if person != nil {
						filter.PersonName = person.Name
					}

				}

				if filterReq.FieldName == "amount" {
					amount := filterReq.Value.(float64)
					filter.Amount = amount
				}

				if filterReq.FieldName == "id" {
					filter.Id = filterReq.Value.(string)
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

			result, err := payments.GetPaymentListPdfReport(data, tenant, filter)
			if err != nil {
				return response.NewConflictWithMessage(c, localization.ReportServerError, true, err)
			}
			writeContextBinaryHeaders(c, "payments", pdfFile)
			c.Response().Write(result)
			return nil
		} else if output == excelFile {

			report, err := controller.service.GetExcelReport(data)

			if err == nil {
				writeContextBinaryHeaders(c, "payments", xlsx)
				c.Response().Write(report)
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
