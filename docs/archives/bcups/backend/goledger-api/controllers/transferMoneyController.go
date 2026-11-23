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
	"goledger/grpc_reports/moneyTransfer"
	"goledger/utils"
	"gorm.io/gorm"
	"net/http"
	"reflect"
	"strconv"
)

type TransferMoneyController struct {
	service      *services.TransferMoneyService
	logService   *services.UserLogService
	localization *localization.Localization
}

/*
* Initialize the Controller
* It will create new instance of AccountService and then
* will create routes for CRUD
 */
func (controller *TransferMoneyController) Initialize(router *echo.Group, db *gorm.DB) {
	controller.service = services.NewTransferMoneyService(db)
	controller.logService = services.NewUserLogService(db)

	controller.localization = localization.NewLocalization()

	router.POST("", controller.create)
	router.GET("", controller.findAll, middlewares.PaginationMiddleware, middlewares.OrderingMiddleware, middlewares.FilteringMiddlerware)
	router.GET("/:id", controller.find)
	router.PUT("/:id", controller.update)
	router.DELETE("/:id", controller.delete)
	router.POST("/search", controller.findAll, middlewares.PaginationMiddleware, middlewares.OrderingMiddleware, middlewares.FilteringMiddlerware)

}

// @Summary create TransferMoney
// @Tags TransferMoney
// @Payment
// @Param X-TenantID header int true "X-TenantID"
// @Param TransferMoney body TransferMoney true "TransferMoney"
// @Accept json
// @Produce json
// @Schema TransferMoney
// @Success 200 {object} TransferMoney
// @Router /transfer-money [post]
// @Security OAuth2Password
func (controller *TransferMoneyController) create(ctx echo.Context) error {
	model := models.TransferMoney{}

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
			return response.NewNotFoundErrorWithMessage(ctx, commons.BOOK_NOT_FOUND, true)
		}

		if ctx.QueryParam("bookId") != "" {
			bookIdStr := ctx.QueryParam("bookId")

			bookId, err := utils.ConvertStringToInt(bookIdStr)

			if err != nil {
				return response.NewBadRequest(ctx, err)
			}

			model.BookId = uint64(bookId)
		} else {
			book := book.(*models.Book)
			if book.ID == 0 {
				return response.NewBadRequest(ctx)
			}
			model.BookId = book.ID
		}
	}

	result, err := controller.service.Create(&model, tenantId)

	if err != nil {
		return response.NewBadRequestWithDatabaseLocalizeError(ctx, "journals_", err)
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

// @Summary find TransferMoney by id
// @Tags TransferMoney
// @Payment
// @Accept json
// @Param X-TenantID header int true "X-TenantID"
// @Param Id path int true "Id"
// @Param output query string false "pdf"
// @Produce json
// @Schema TransferMoney
// @Success 200 {object} TransferMoney
// @Router /transfer-money/{id} [get]
// @Security OAuth2Password
func (controller *TransferMoneyController) find(c echo.Context) error {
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
	model, err := controller.service.FindById(uint64(id), tenantId)
	if model == nil || err != nil {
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

			tenant := services.NewTenantService(controller.service.DB).FindById(uint(tenantId))
			responseBytes, err := moneyTransfer.GetMoneyTransferPdfReport(model, tenant)
			if err != nil {
				return response.NewConflictWithMessage(c, localization.ReportServerError, true, err)
			}

			writeContextBinaryHeaders(c, fmt.Sprintf("money-transfer-receipt-%d", id), pdfFile)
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

// @Summary update TransferMoney
// @Tags TransferMoney
// @Payment
// @Accept json
// @Param X-TenantID header int true "X-TenantID"
// @Param Id path int true "Id"
// @Param TransferMoney body TransferMoney true "TransferMoney"
// @Produce json
// @Schema Payment
// @Success 200 {object} TransferMoney
// @Router /transfer-money/{id} [put]
// @Security OAuth2Password
func (controller *TransferMoneyController) update(c echo.Context) error {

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

	model := models.TransferMoney{}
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
					Message:      commons.ResponseText(commons.RESP_BOOK_NOTFOUND),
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
	result, err := controller.service.Update(&model, tenantId)

	if err != nil {
		return response.NewBadRequestWithDatabaseLocalizeError(c, "transfer_", err)
	}

	if result != nil && result.ID != 0 {
		go controller.logService.CreateLog(int(tenantId), c.Get(authenticatedUser), actionTypes.UPDATE, "update model .", result)
		return c.JSON(
			http.StatusOK,
			commons.ApiResponse{
				Message:      controller.localization.LoadMessage(c, localization.SuccessUpdated),
				ResponseCode: commons.RESP_CODE_OK,
				Data:         result,
			})

	} else {
		msg := localization.GetLocalizedDatabaseError(c, err, "transfer_")
		return c.JSON(
			http.StatusBadRequest,
			commons.ApiResponse{
				Message:      controller.localization.LoadMessage(c, localization.BadRequest),
				ResponseCode: commons.RESP_CODE_UNKNOWN_ERROR,
				Data:         msg,
			})
	}

}

// @Summary delete TransferMoney
// @Tags TransferMoney
// @TransferMoney
// @Accept json
// @Produce json
// @Param X-TenantID header int true "X-TenantID"
// @Param Id path int true "Id"
// @Schema TransferMoney
// @Success 200 {object} TransferMoney
// @Router /transfer-money/{id} [delete]
// @Security OAuth2Password
func (controller *TransferMoneyController) delete(c echo.Context) error {
	id, err := utils.ConvertStringToInt(c.Param("id"))

	tenantId, tenantIdParseErr := utils.ConvertInterfaceToInt(c.Get(tenantIdHeader))
	if err != nil || (tenantIdParseErr != nil) {
		return c.JSON(400, commons.ApiResponse{Data: nil,
			Message: controller.localization.LoadMessage(c, localization.BadRequest)})
	}
	deleted := controller.service.DeleteById(uint(id), int(tenantId))
	if deleted == 1 {
		go controller.logService.CreateLog(int(tenantId), c.Get(authenticatedUser), actionTypes.DELETE, "delete Transfer money", nil)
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

// @Summary get all TransferMoneys
// @Tags  TransferMoney
// @TransferMoney
// @Accept json
// @Produce json
// @Schema TransferMoney
// @Param X-TenantID header int true "X-TenantID"
// @Param page query int false "page"
// @Param perPage query int false "perPage"
// @Param orderBy query string false "orderBy"
// @Param filters query string false "filters"
// @Param output query string false "pdf"
// @Success 200 {array} TransferMoney
// @Router /transfer-money [get]
// @Security OAuth2Password
func (controller *TransferMoneyController) findAll(c echo.Context) error {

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
		output,
		ignorePagination,
	)

	message := controller.localization.LoadMessage(c, localization.ObjectFound)
	data := result.Data.(*[]models.TransferMoney)
	if len(*data) == 0 {
		message = controller.localization.LoadMessage(c, localization.ObjectListIsEmpty)
	}

	if output == "pdf" {
		tenant := services.NewTenantService(controller.service.DB).FindById(uint(tenantId))
		filter := dtos.ReportFilter{}

		for _, filterReq := range *filtering {

			if filterReq.FieldName == "datetime" {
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
			// client sets amount with string type
			if filterReq.FieldName == "amount" {
				amount := filterReq.Value.(string)

				if s, err := strconv.ParseFloat(amount, 64); err == nil {
					filter.Amount = s
				}
			}

			if filterReq.FieldName == "description" {
				filter.Description = filterReq.Value.(string)
			}

			if filterReq.FieldName == "extra_account_source_id" {
				id := filterReq.Value.(float64)
				ac := services.NewExtraAccountService(controller.service.DB).FindById(uint64(id), int(tenantId))

				if ac != nil && ac.ID != 0 {
					filter.ExtraAccountSource = ac.Name
				}
			}

			if filterReq.FieldName == "extra_account_destination_id" {
				id := filterReq.Value.(float64)
				ac := services.NewExtraAccountService(controller.service.DB).FindById(uint64(id), int(tenantId))

				if ac != nil && ac.ID != 0 {
					filter.ExtraAccountDest = ac.Name
				}
			}

		}

		result, err := moneyTransfer.GetListPdfReport(data, tenant, filter)
		if err != nil {
			return response.NewConflictWithMessage(c, localization.ReportServerError, true, err)
		}
		writeContextBinaryHeaders(c, "transfer-money", pdfFile)
		c.Response().Write(result)
		return nil

	}

	return c.JSON(http.StatusOK, commons.ApiResponse{
		Data:         result.Data,
		Pagination:   result.Pagination,
		OrderBy:      result.OrderBy,
		Filters:      result.Filters,
		ResponseCode: commons.RESP_CODE_OK,
		Message:      message})
}
