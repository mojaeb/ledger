package controllers

import (
	"encoding/json"
	"errors"
	"fmt"
	"github.com/labstack/echo/v4"
	"goledger/commons"
	"goledger/goledger-api/globals"
	"goledger/goledger-api/localization"
	"goledger/goledger-api/middlewares"
	"goledger/goledger-api/response"
	"goledger/goledger-core/dtos"
	"goledger/goledger-core/models"
	"goledger/goledger-core/services"
	"goledger/grpc_reports/invoice"
	ledgerReport "goledger/grpc_reports/reports_grpc"
	"goledger/utils"
	"gorm.io/gorm"
	"net/http"
	"strconv"
	"time"
)

type InvoiceController struct {
	service       *services.InvoiceService
	configService *services.InvoiceConfigService
	logService    *services.UserLogService
	localization  *localization.Localization
	limitService  *services.MemberLimitService
	auditService  *services.AuditService
}

type InvoiceCreateRequest struct {
	models.Invoice
	OrderConversion    *services.OrderConversion    `json:"order_conversion,omitempty"`
	ProformaConversion *services.ProformaConversion `json:"proforma_conversion,omitempty"`
}

/*
* Initialize the Controller
* It will create new instance of AccountService and then
* will create routes for CRUD
 */
func (controller *InvoiceController) Initialize(router *echo.Group, db *gorm.DB) {
	controller.service = services.NewInvoiceService(db)
	controller.configService = services.NewInvoiceConfigService(db)
	controller.logService = services.NewUserLogService(db)
	controller.limitService = services.NewMemberLimitService(db)
	controller.auditService = services.NewAuditService(db)

	controller.localization = localization.NewLocalization()

	router.POST("", controller.create)
	router.POST("/quick-sale", controller.quickSale)
	router.GET("", controller.findAll, middlewares.PaginationMiddleware, middlewares.OrderingMiddleware, middlewares.FilteringMiddlerware)
	router.GET("/:id", controller.find)
	router.GET("/:id/print", controller.printInvoice)
	router.PUT("/:id", controller.update)
	router.DELETE("/:id", controller.delete)
	router.POST("/search", controller.findAll, middlewares.PaginationMiddleware, middlewares.OrderingMiddleware, middlewares.FilteringMiddlerware)
	router.POST("/ledger", controller.getLedgerReport, middlewares.PaginationMiddleware)

}

// @Summary Render an invoice using an A4, A5 or thermal layout
// @Tags Invoice
// @Param id path int true "Invoice ID"
// @Param template query string false "a4, a5 or thermal"
// @Param template_id query int false "Saved template ID"
// @Param format query string false "pdf (default) or html"
// @Produce application/pdf,text/html
// @Success 200 {file} file
// @Router /invoices/{id}/print [get]
// @Security OAuth2Password
func (controller *InvoiceController) printInvoice(c echo.Context) error {
	tenantID, err := utils.ConvertInterfaceToInt(c.Get(tenantIdHeader))
	id, idErr := utils.ConvertStringToInt(c.Param("id"))
	format := c.QueryParam("format")
	if err != nil || idErr != nil || id <= 0 || (format != "" && format != "html" && format != "pdf") {
		return response.NewBadRequest(c)
	}
	book, ok := c.Get("book").(*models.Book)
	if !ok || book == nil || book.ID == 0 {
		return response.NewBadRequest(c)
	}
	document, err := controller.service.FindById(uint64(id), tenantID)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError).SetInternal(err)
	}
	if document.ID == 0 || document.BookId != book.ID {
		return echo.ErrNotFound
	}
	businessName := ""
	if tenant := services.NewTenantService(controller.service.DB).FindById(uint(tenantID)); tenant != nil {
		businessName = tenant.Name
	}
	preset := models.InvoicePrintPreset{Paper: c.QueryParam("template")}
	if value := c.QueryParam("template_id"); value != "" {
		templateID, err := strconv.ParseUint(value, 10, 64)
		if err != nil || templateID == 0 || preset.Paper != "" {
			return response.NewBadRequest(c)
		}
		preset, err = (services.InvoicePrintPresets{DB: controller.service.DB}).Get(tenantID, templateID)
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return echo.ErrNotFound
		}
		if err != nil {
			return echo.NewHTTPError(http.StatusInternalServerError).SetInternal(err)
		}
	}
	html, err := invoice.RenderInvoicePresetHTML(document, businessName, preset)
	if errors.Is(err, invoice.ErrInvoicePrintTemplate) {
		return response.NewBadRequest(c, err)
	}
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError).SetInternal(err)
	}
	c.Response().Header().Set("Cache-Control", "no-store")
	if format == "html" {
		c.Response().Header().Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'")
		return c.HTMLBlob(http.StatusOK, html)
	}
	pdf, err := invoice.RenderInvoicePDF(c.Request().Context(), html)
	if err != nil {
		return echo.NewHTTPError(http.StatusServiceUnavailable, "invoice PDF rendering is unavailable").SetInternal(err)
	}
	c.Response().Header().Set(echo.HeaderContentDisposition, fmt.Sprintf("inline; filename=invoice-%d.pdf", id))
	return c.Blob(http.StatusOK, "application/pdf", pdf)
}

// @Summary create Invoice
// @Tags Invoice
// @Param X-TenantID header int true "X-TenantID"
// @Param Invoice body controllers.InvoiceCreateRequest true "Invoice and optional source conversion"
// @Accept json
// @Produce json
// @Success 200 {object} models.Invoice
// @Router /invoices [post]
// @Security OAuth2Password
func (controller *InvoiceController) create(ctx echo.Context) error {
	return controller.createInvoice(ctx, false)
}

// @Summary Register a sale and its full cash receipt in one transaction
// @Tags Invoice
// @Accept json
// @Param Invoice body models.Invoice true "Sales invoice"
// @Success 201 {object} commons.ApiResponse
// @Router /invoices/quick-sale [post]
// @Security OAuth2Password
func (controller *InvoiceController) quickSale(ctx echo.Context) error {
	return controller.createInvoice(ctx, true)
}

func (controller *InvoiceController) createInvoice(ctx echo.Context, quickSale bool) error {
	var request InvoiceCreateRequest
	ignoreJournal := utils.ConvertStringToBool(ctx.QueryParam("ignore_journal"))
	forceCash := utils.ConvertStringToBool(ctx.QueryParam("force_cash"))
	tenantId, tIdErr := utils.ConvertInterfaceToInt(ctx.Get(tenantIdHeader))
	if err := ctx.Bind(&request); err != nil || (tIdErr != nil) {
		utils.Log("error", err)
		return ctx.JSON(
			http.StatusBadRequest,
			commons.ApiResponse{
				Message:      controller.localization.LoadMessage(ctx, localization.BadRequest),
				ResponseCode: commons.RESP_CODE_UNKNOWN_ERROR,
			})
	}
	model := request.Invoice

	res2B, _ := json.Marshal(model)
	fmt.Println(string(res2B))

	model.TenantId = tenantId

	book := ctx.Get("book")
	if book == nil {
		return response.NewNotFoundErrorWithMessage(ctx, commons.BOOK_NOT_FOUND, true)
	}

	if model.BookId == 0 {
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
	configId, err := utils.ConvertStringToInt(ctx.QueryParam("config_id"))
	if err != nil {
		utils.Log("warning", err.Error())
		configId = 0
	}
	if controller.enforceInvoiceLimits(ctx, tenantId, &model, nil) {
		return nil
	}
	var result *models.Invoice
	if request.OrderConversion != nil && request.ProformaConversion != nil {
		return response.NewBadRequest(ctx)
	}
	if quickSale {
		activeBook, ok := book.(*models.Book)
		if !ok || activeBook == nil || activeBook.ID == 0 || model.BookId != activeBook.ID ||
			request.OrderConversion != nil || request.ProformaConversion != nil {
			return response.NewBadRequest(ctx, services.ErrQuickSaleConfig)
		}
		result, err = controller.service.CreateQuickSale(&model, tenantId)
	} else if conversion := request.OrderConversion; conversion != nil {
		activeBook, ok := book.(*models.Book)
		if !ok || activeBook.ID == 0 || model.BookId != activeBook.ID || conversion.OrderID == 0 {
			return response.NewBadRequest(ctx, services.ErrOrderConversionMismatch)
		}
		orderPath := fmt.Sprintf("/v1/orders/%d/mark-converted", conversion.OrderID)
		allowed, policyErr := globals.CasbinEnforcer.Enforce(ctx.Get("username"), fmt.Sprintf("%d", tenantId), orderPath, "post")
		if policyErr != nil {
			return echo.ErrInternalServerError
		}
		if !allowed {
			return echo.ErrForbidden
		}
		result, err = controller.service.CreateFromOrder(&model, uint64(configId), tenantId, forceCash, *conversion)
	} else if conversion := request.ProformaConversion; conversion != nil {
		activeBook, ok := book.(*models.Book)
		if !ok || activeBook == nil || activeBook.ID == 0 || model.BookId != activeBook.ID || conversion.InvoiceID == 0 {
			return response.NewBadRequest(ctx, services.ErrProformaMismatch)
		}
		sourcePath := fmt.Sprintf("/v1/invoices/%d", conversion.InvoiceID)
		allowed, policyErr := globals.CasbinEnforcer.Enforce(ctx.Get("username"), fmt.Sprintf("%d", tenantId), sourcePath, "get")
		if policyErr != nil {
			return echo.ErrInternalServerError
		}
		if !allowed {
			return echo.ErrForbidden
		}
		result, err = controller.service.CreateFromProforma(&model, uint64(configId), tenantId, forceCash, *conversion)
	} else {
		result, err = controller.service.Create(&model, uint64(configId), tenantId, ignoreJournal, forceCash)
	}

	if err != nil {
		if errors.Is(err, services.ErrVersionConflict) || errors.Is(err, services.ErrOrderNotConvertible) || errors.Is(err, services.ErrProformaConverted) {
			return ctx.JSON(http.StatusConflict, commons.ApiResponse{Message: err.Error(), ResponseCode: commons.RESP_CODE_UNKNOWN_ERROR})
		}
		return ctx.JSON(
			http.StatusBadRequest,
			commons.ApiResponse{
				Message:      controller.localization.LoadMessage(ctx, err.Error()),
				ResponseCode: commons.RESP_CODE_UNKNOWN_ERROR,
				Data:         nil,
			})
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
		return ctx.JSON(
			http.StatusBadRequest,
			controller.localization.GetResponseWithError(&ctx, err))
	}

}

// @Summary find Invoice by id
// @Tags Invoice
// @Accept json
// @Param X-TenantID header int true "X-TenantID"
// @Param Id path int true "Id"
// @Param output query string false "pdf"
// @Produce json
// @Success 200 {object} models.Invoice
// @Router /invoices/{id} [get]
// @Security OAuth2Password
func (controller *InvoiceController) find(c echo.Context) error {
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
	if model.ID != uint64(id) || err != nil {
		return c.JSON(
			http.StatusNotFound,
			commons.ApiResponse{
				Data:         nil,
				Message:      controller.localization.LoadMessage(c, localization.NotFound),
				ResponseCode: commons.RESP_CODE_NOTFOUND,
			})
	}

	output := c.QueryParam("output")

	if output == "pdf" {
		tenant := services.NewTenantService(controller.service.DB).FindById(uint(tenantId))
		result, err := invoice.GetInvoiceDetailsPdfReport(model, tenant)
		if err != nil {
			return response.NewConflictWithMessage(c, localization.ReportServerError, true, err)
		}
		writeContextBinaryHeaders(c, "invoice", pdfFile)
		c.Response().Write(result)
		return nil
	}

	return c.JSON(
		http.StatusOK,
		commons.ApiResponse{
			Data:         model,
			Message:      controller.localization.LoadMessage(c, localization.ObjectFound),
			ResponseCode: commons.RESP_CODE_OK,
		})
}

// @Summary update Invoice
// @Tags Invoice
// @Accept json
// @Param X-TenantID header int true "X-TenantID"
// @Param Id path int true "Id"
// @Param Invoice body models.Invoice true "Invoice"
// @Produce json
// @Success 200 {object} models.Invoice
// @Router /invoices/{id} [put]
// @Security OAuth2Password
func (controller *InvoiceController) update(c echo.Context) error {

	id, err := utils.ConvertStringToInt(c.Param("id"))
	ignoreJournal := utils.ConvertStringToBool(c.QueryParam("ignore_journal"))
	forceCash := utils.ConvertStringToBool(c.QueryParam("force_cash"))
	tenantId, tenantIdParseErr := utils.ConvertInterfaceToInt(c.Get(tenantIdHeader))
	if err != nil || (tenantIdParseErr != nil) {
		return c.JSON(400, commons.ApiResponse{Data: nil,
			Message: controller.localization.LoadMessage(c, localization.BadRequest)})
	}

	j, _ := controller.service.FindById(uint64(id), tenantId)

	if j == nil || j.ID == 0 {
		return response.NewNotFoundError(c)
	}

	model := models.Invoice{}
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
	if controller.enforceInvoiceLimits(c, tenantId, &model, j) {
		return nil
	}
	configId, err := utils.ConvertStringToInt(c.QueryParam("config_id"))
	if err != nil {
		utils.Log("warning", err.Error())
		configId = 0
	}
	model.ID = uint64(id)
	updated, err := controller.service.Update(&model, uint64(configId), tenantId, ignoreJournal, forceCash)

	if errors.Is(err, services.ErrVersionConflict) {
		// optimistic lock: the invoice was changed by someone else after the client loaded it
		return c.JSON(
			http.StatusConflict,
			commons.ApiResponse{
				Message:      err.Error(),
				ResponseCode: commons.RESP_CODE_UNKNOWN_ERROR,
				Data:         nil,
			})
	}
	if err != nil {

		return c.JSON(
			http.StatusBadRequest,
			commons.ApiResponse{
				Message:      controller.localization.LoadMessage(c, err.Error()),
				ResponseCode: commons.RESP_CODE_UNKNOWN_ERROR,
				Data:         nil,
			})

	} else {

		controller.auditInvoiceChange(c, tenantId, uint64(id), j, updated)
		return c.JSON(
			http.StatusOK,
			commons.ApiResponse{
				Message:      controller.localization.LoadMessage(c, localization.SuccessUpdated),
				ResponseCode: commons.RESP_CODE_OK,
				Data:         updated,
			})
	}

}

// @Summary delete journal
// @Tags Journal
// @Accept json
// @Produce json
// @Param X-TenantID header int true "X-TenantID"
// @Param Id path int true "Id"
// @Success 200 {object} models.Invoice
// @Router /invoices/{id} [delete]
// @Security OAuth2Password
func (controller *InvoiceController) delete(c echo.Context) error {
	id, err := utils.ConvertStringToInt(c.Param("id"))

	tenantId, tenantIdParseErr := utils.ConvertInterfaceToInt(c.Get(tenantIdHeader))
	if err != nil || (tenantIdParseErr != nil) {
		return c.JSON(400, commons.ApiResponse{Data: nil,
			Message: controller.localization.LoadMessage(c, localization.BadRequest)})
	}
	affectedRows, err := controller.service.DeleteById(uint(id), tenantId)
	if err != nil {
		return c.JSON(
			http.StatusBadRequest,
			controller.localization.GetResponseWithError(&c, err))
	}

	go controller.logService.CreateLog(int(tenantId), c.Get(authenticatedUser), actionTypes.DELETE, "delete journal", nil)
	return c.JSON(
		http.StatusOK,
		commons.ApiResponse{
			Message: controller.localization.LoadMessage(c, localization.SuccessDeleted),
			Data:    affectedRows,
		})

}

// @Summary get all receives
// @Tags Invoice
// @Accept json
// @Produce json
// @Param X-TenantID header int true "X-TenantID"
// @Param page query int false "page"
// @Param perPage query int false "perPage"
// @Param orderBy query string false "orderBy"
// @Param filters query string false "filters"
// @Param custom_outstanding query string false "Outstanding mode: receivable or payable, with filtered totals in JSON"
// @Param output query string false "pdf"
// @Success 200 {array} models.Invoice
// @Router /invoices [get]
// @Security OAuth2Password
func (controller *InvoiceController) findAll(c echo.Context) error {

	tenantId, err := utils.ConvertInterfaceToInt(c.Get(tenantIdHeader))
	if err != nil {
		return c.JSON(400, commons.ApiResponse{Data: nil,
			Message: controller.localization.LoadMessage(c, localization.BadRequest)})
	}

	orderBy := c.Get("orderBy").(*commons.Ordering)
	filtering := c.Get("filters").(*[]commons.Filtering)
	output := c.QueryParam("output")
	if direction := c.QueryParam("custom_outstanding"); direction != "" {
		book, ok := c.Get("book").(*models.Book)
		if !ok || book == nil || book.ID == 0 {
			return response.NewBadRequest(c)
		}
		var invoiceType models.InvoiceType
		switch direction {
		case "receivable":
			invoiceType = models.InvoiceTypeSale
		case "payable":
			invoiceType = models.InvoiceTypePurchase
		default:
			return response.NewBadRequest(c)
		}
		result, totals, err := controller.service.FindOutstanding(tenantId, book.ID, invoiceType,
			c.Get("page").(uint), c.Get("perPage").(uint), orderBy, filtering)
		if errors.Is(err, services.ErrOutstandingInvoiceFilter) {
			return response.NewBadRequest(c, err)
		}
		if err != nil {
			return echo.NewHTTPError(http.StatusInternalServerError).SetInternal(err)
		}
		return c.JSON(http.StatusOK, struct {
			commons.ApiResponse
			Totals services.OutstandingInvoiceTotals `json:"totals"`
		}{
			ApiResponse: commons.ApiResponse{Data: result.Data, Pagination: result.Pagination, Filters: result.Filters, OrderBy: result.OrderBy, ResponseCode: commons.RESP_CODE_OK},
			Totals:      totals,
		})
	}

	ignorePagination := false

	if output != "" && (output == pdfFile || output == excelFile) {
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
	data := result.Data.(*[]models.Invoice)
	if len(*data) == 0 {
		message = controller.localization.LoadMessage(c, localization.ObjectListIsEmpty)
	}

	if output == "pdf" {

		filter := dtos.ReportFilter{}
		data := result.Data.(*[]models.Invoice)
		tenant := services.NewTenantService(controller.service.DB).FindById(uint(tenantId))
		var invoiceType models.InvoiceType
		for _, filter := range *filtering {
			if filter.FieldName == "invoice_type" {
				if filter.Value != nil {
					var x = filter.Value.(float64)
					invoiceType = models.InvoiceType(x)
				}
			}
		}

		result, err := invoice.GetInvoiceListPdfReport(data, tenant, filter, invoiceType)

		if err != nil {
			return response.NewConflictWithMessage(c, localization.ReportServerError, true, err)
		}
		writeContextBinaryHeaders(c, "invoices-list", pdfFile)
		c.Response().Write(result)
		return nil
	} else if output == excelFile {

		report, err := controller.service.GetListExcelReport(data)

		if err != nil {
			return response.NewConflictWithMessage(c, localization.ReportServerError, true, err)
		}
		writeContextBinaryHeaders(c, "invoices-list", xlsx)
		c.Response().Write(report)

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

func (controller *InvoiceController) getLedgerReport(c echo.Context) error {

	model := dtos.InvoiceLedgerInputDto{}
	tenantId, tIdErr := utils.ConvertInterfaceToInt(c.Get(tenantIdHeader))
	output := c.QueryParam("output")
	if err := c.Bind(&model); err != nil || (tIdErr != nil) {
		utils.Log("error", err)
		return c.JSON(
			http.StatusBadRequest,
			commons.ApiResponse{
				Message:      controller.localization.LoadMessage(c, localization.BadRequest),
				ResponseCode: commons.RESP_CODE_UNKNOWN_ERROR,
			})
	}

	book := c.Get("book")
	if book == nil {
		return response.NewNotFoundErrorWithMessage(c, commons.BOOK_NOT_FOUND, true)
	}

	if c.QueryParam("bookId") != "" {
		bookIdStr := c.QueryParam("bookId")

		bookId, err := utils.ConvertStringToInt(bookIdStr)

		if err != nil {
			return response.NewBadRequest(c, err)
		}

		model.BookId = uint64(bookId)
	} else {
		book := book.(*models.Book)
		if book.ID == 0 {
			return response.NewBadRequest(c)
		}
		model.BookId = book.ID
	}

	if output != "" && (output == pdfFile || output == excelFile) {

		model.IgnorePagination = true
	} else {
		model.IgnorePagination = false
	}

	model.TenantId = tenantId
	model.Page = c.Get("page").(uint)
	model.PerPage = c.Get("perPage").(uint)
	result, err := controller.service.GetLedgerReport(model)
	if err != nil {

	}

	if output != "" {

		if result != nil && result.Data != nil {
			data := result.Data.(dtos.InvoiceLedgerOutputDto)

			if output == excelFile {
				report, err := controller.service.GetLedgerExcelReport(data)

				if err != nil {
					return response.NewConflictWithMessage(c, localization.ReportServerError, true, err)
				}

				writeContextBinaryHeaders(c, "ledger", xlsx)
				c.Response().Write(report)
				return nil

			} else if output == pdfFile {

				if model.ProductId > 0 {
					product, _ := services.NewProductService(controller.service.DB).FindById(uint(model.ProductId), int(tenantId))
					if product != nil {
						model.ProductName = product.Title
					}
				}

				if model.PersonId > 0 {
					person := services.NewExtraAccountService(controller.service.DB).FindById(model.PersonId, int(tenantId))
					if person != nil {
						model.PersonName = person.Name
					}
				}

				if model.WarehouseId > 0 {
					warehouse, _ := services.NewWarehouseService(controller.service.DB).FindById(uint(model.WarehouseId), int(tenantId))
					if warehouse != nil {
						model.WarehouseName = warehouse.Name
					}
				}

				tenant := services.NewTenantService(controller.service.DB).FindById(uint(tenantId))

				report, err := ledgerReport.GetLedgerPdfReport(model, data, tenant)

				if err != nil {
					utils.Log("error", err.Error())
					return response.NewConflictWithMessage(c, localization.ReportServerError, true, err)
				}

				writeContextBinaryHeaders(c, "ledger", pdfFile)
				c.Response().Write(report)
				return nil
			}

		}
	}

	message := controller.localization.LoadMessage(c, localization.ObjectFound)
	return c.JSON(http.StatusOK, commons.ApiResponse{
		Data:         result.Data,
		Pagination:   result.Pagination,
		OrderBy:      result.OrderBy,
		Filters:      result.Filters,
		ResponseCode: commons.RESP_CODE_OK,
		Message:      message})
}

// enforceInvoiceLimits applies the business limits of the logged-in user (maximum discount percent, maximum
// invoice amount, how old an invoice may be to be edited). It returns true when it already answered 403.
// The figures are estimated from the lines the client sent, so the check is a guard rail, not an accounting
// calculation; a failure to read the limits is logged and does not block the user.
func (controller *InvoiceController) enforceInvoiceLimits(c echo.Context, tenantId int64, model *models.Invoice, stored *models.Invoice) bool {
	username, _ := c.Get("username").(string)
	if username == "" {
		return false
	}
	limits, err := controller.limitService.Get(tenantId, username)
	if err != nil {
		utils.Log("error", "member limits: "+err.Error())
		return false
	}
	if len(limits) == 0 {
		return false
	}
	gross, discount, net := services.InvoiceDraftTotals(model.Lines)
	input := services.InvoiceLimitInput{Gross: gross, Discount: discount, Net: net, Now: time.Now(), IsUpdate: stored != nil}
	if stored != nil {
		input.InvoiceDate = stored.DateTime
	}
	if err := services.EvaluateInvoiceLimits(limits, input); err != nil {
		_ = c.JSON(http.StatusForbidden, commons.ApiResponse{Message: err.Error(), ResponseCode: commons.RESP_CODE_UNKNOWN_ERROR})
		return true
	}
	return false
}

// auditInvoiceChange stores the before/after snapshot and the changed fields of an edited invoice.
func (controller *InvoiceController) auditInvoiceChange(c echo.Context, tenantId int64, id uint64, before, after *models.Invoice) {
	username, _ := c.Get("username").(string)
	var bookID uint64
	if book, ok := c.Get("book").(*models.Book); ok && book != nil {
		bookID = book.ID
	}
	if err := controller.auditService.RecordChange(tenantId, bookID, username, "UPDATE invoices", "invoices", id, before, after, c.RealIP()); err != nil {
		utils.Log("error", "audit: could not record invoice change: "+err.Error())
	}
}
