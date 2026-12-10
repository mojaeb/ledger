package controllers

import (
	"encoding/json"
	"fmt"
	"github.com/pkg/errors"
	"gorm.io/gorm"
	"net/http"
	"reflect"
	"strconv"
	"time"

	"github.com/labstack/echo/v4"
	"goledger/commons"
	"goledger/config"
	"goledger/goledger-api/localization"
	"goledger/goledger-api/middlewares"
	"goledger/goledger-api/response"
	"goledger/goledger-core/dtos"
	"goledger/goledger-core/enums"
	"goledger/goledger-core/models"
	"goledger/goledger-core/services"
	"goledger/parsers"
	"goledger/utils"
)

type JournalsController struct {
	service      *services.JournalService
	logService   *services.UserLogService
	localization *localization.Localization
}

/*
* Initialize the Controller
* It will create new instance of AccountService and then
* will create routes for CRUD
 */
func (controller *JournalsController) Initialize(router *echo.Group, db *gorm.DB) {
	controller.service = services.NewJournalService(db)
	controller.logService = services.NewUserLogService(db)

	controller.localization = localization.NewLocalization()

	router.POST("", controller.create)
	router.GET("", controller.findAll, middlewares.PaginationMiddleware, middlewares.OrderingMiddleware, middlewares.FilteringMiddlerware)
	router.GET("/:id", controller.find)
	router.PUT("/:id", controller.update)
	router.DELETE("/:id", controller.delete)
	router.POST("/search", controller.findAll, middlewares.PaginationMiddleware, middlewares.OrderingMiddleware, middlewares.FilteringMiddlerware)
	router.POST("/template", controller.createByTemplate)
	router.POST("/template-group", controller.createByTemplateGroup)

}

// @Summary create journal
// @Tags Journal
// @Journal
// @Param X-TenantID header int true "X-TenantID"
// @Param Journal body Journal true "Journal"
// @Accept json
// @Produce json
// @Schema Journal
// @Success 200 {object} Journal
// @Router /journals [post]
// @Security OAuth2Password
func (controller *JournalsController) create(ctx echo.Context) error {
	journal := models.Journal{}

	tenantId, tIdErr := utils.ConvertInterfaceToInt(ctx.Get(tenantIdHeader))
	if err := ctx.Bind(&journal); err != nil || (tIdErr != nil) {
		utils.Log("error", err)
		return ctx.JSON(
			http.StatusBadRequest,
			commons.ApiResponse{
				Message:      controller.localization.LoadMessage(ctx, localization.BadRequest),
				ResponseCode: commons.RESP_CODE_UNKNOWN_ERROR,
			})
	}
	journal.TenantId = tenantId
	journal.IsAutomatic = false

	if ctx.QueryParam("datetime") != "" {
		datetime, err := time.Parse(config.DateTimeFormat, ctx.QueryParam("datetime"))
		if err != nil {
			utils.Log("error", err.Error())
			return ctx.JSON(
				http.StatusBadRequest,
				commons.ApiResponse{
					Message:      controller.localization.LoadMessage(ctx, localization.BadRequest),
					ResponseCode: commons.RESP_CODE_UNKNOWN_ERROR,
				})
		}
		journal.Datetime = &datetime
	}

	if journal.BookID == 0 {
		book := ctx.Get("book")
		if book == nil {
			return response.NewNotFoundErrorWithMessage(ctx, localization.BookNotFound, true)
		}

		if ctx.QueryParam("bookId") != "" {
			bookIdStr := ctx.QueryParam("bookId")

			bookId, err := utils.ConvertStringToInt(bookIdStr)

			if err != nil {
				return response.NewBadRequest(ctx, err)
			}

			journal.BookID = uint64(bookId)
		} else {
			book := book.(*models.Book)
			if book.ID == 0 {
				return response.NewBadRequest(ctx)
			}
			journal.BookID = book.ID
		}
	}
	isCodeStr := ctx.QueryParam("isCode")

	if isCodeStr != "" {
		isCode, isCodeErr := strconv.ParseBool(isCodeStr)

		if isCodeErr != nil {
			return response.NewBadRequest(ctx)
		}

		if isCode == true {
			result, err := controller.service.CreateByExternalCode(journal, nil)

			if err != nil {
				//	return response.NewBadRequestWithDatabaseLocalizeError(ctx, "journals_", err)

				return ctx.JSON(
					http.StatusBadRequest,
					commons.ApiResponse{
						Message:      controller.localization.LoadMessage(ctx, err.Error()),
						ResponseCode: commons.RESP_CODE_UNKNOWN_ERROR,
						Data:         nil,
					})
			}

			if result != nil && result.ID != 0 {
				go controller.logService.CreateLog(int(tenantId), ctx.Get(authenticatedUser), actionTypes.CREATE, "created journal .", result)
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

	}

	result, err := controller.service.Create(journal, nil)

	if err != nil {
		return ctx.JSON(
			http.StatusBadRequest,
			commons.ApiResponse{
				Message:      controller.localization.LoadMessage(ctx, err.Error()),
				ResponseCode: commons.RESP_CODE_UNKNOWN_ERROR,
			})
	}

	if result != nil && result.ID != 0 {
		go controller.logService.CreateLog(int(tenantId), ctx.Get(authenticatedUser), actionTypes.CREATE, "created journal .", result)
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

// @Summary create journal by template
// @Tags Journal
// @Journal
// @Accept json
// @Produce json
// @Param X-TenantID header int true "X-TenantID"
// @Param Template body Template true "Template"
// @Schema template
// @Success 200 {object} models.Journal
// @Router /journals/template [post]
// @Security OAuth2Password
func (controller *JournalsController) createByTemplate(c echo.Context) error {

	templateData := models.TemplateData{}
	templateService := services.NewTemplateService(controller.service.DB)

	tenantId, tIdErr := utils.ConvertInterfaceToInt(c.Get(tenantIdHeader))
	if err := json.NewDecoder(c.Request().Body).Decode(&templateData); err != nil || (tIdErr != nil) {
		utils.Log("error", utils.GetErrorMessages(err, tIdErr))
		return c.JSON(
			http.StatusBadRequest,
			commons.ApiResponse{
				Message:      utils.GetErrorMessages(err, tIdErr),
				ResponseCode: commons.RESP_CODE_UNKNOWN_ERROR,
			})
	}

	templateData.TenantId = int(tenantId)
	templateData.Datetime = templateData.Datetime.UTC()
	template := templateService.FindByName(templateData.TemplateName, int(tenantId))
	if template == nil || template.ID == 0 {
		msg := errors.New(fmt.Sprintf("%s|%s", localization.TemplateNotFound, templateData.TemplateName))
		return response.NewBadRequestWithDatabaseLocalizeError(
			c, "journals_", msg,
		)

	} else {

		if template.IsActive == false {
			return response.NewConflictWithMessage(
				c, localization.TemplateNotActiveError, true,
			)
		}

		templateParser := &parsers.TemplateParser{}
		templateParser.SetTemplate(template)

		fmt.Println("==============================")
		fmt.Println(template.Params)
		fmt.Println(template.Keys)
		fmt.Println(template.Name)
		fmt.Println("==============================")

		if templateData.BookID == 0 {
			book := c.Get("book")
			if book != nil {
				templateData.BookID = book.(*models.Book).ID
			}
		}

		journal, err := templateParser.Parse(&templateData, nil, controller.service.DB)

		if err != nil {
			return c.JSON(
				http.StatusBadRequest,
				commons.ApiResponse{
					Message:      err.Error(),
					ResponseCode: commons.RESP_TEMPLATE_PARSE_ERROR,
				})
		} else {
			//journal.BookID = book.(*models.Book).ID
			journal.TenantId = tenantId
			journal.IsAutomatic = false
			result, err := controller.service.Create(*journal, nil)
			if err != nil {
				return response.NewBadRequestWithDatabaseLocalizeError(c, "journals_", err)
			}
			if result != nil && result.ID != 0 {
				go controller.logService.CreateLog(int(tenantId), c.Get(authenticatedUser), actionTypes.CREATE, "create journal by template .", result)
				return response.NewSuccessResponseForCreate(c, result)

			} else {

				return c.JSON(
					http.StatusBadRequest,
					commons.ApiResponse{
						Message:      controller.localization.LoadMessage(c, localization.BadRequest),
						ResponseCode: commons.RESP_CODE_UNKNOWN_ERROR,
					})
			}

		}

	}

}

// @Summary create journal by templates group
// @Tags Journal
// @Journal
// @Accept json
// @Produce json
// @Param X-TenantID header int true "X-TenantID"
// @Param Template body []Template true "Template"
// @Schema template
// @Success 200 {object} models.Journal
// @Router /journals/template-group [post]
// @Security OAuth2Password
func (controller *JournalsController) createByTemplateGroup(context echo.Context) error {

	templateGroup := dtos.TemplateGroupDTO{}
	tenantStr := context.Get(tenantIdHeader)

	tenantId, err := utils.ConvertInterfaceToInt(tenantStr)

	if err != nil {
		return response.NewBadRequest(context, err)
	}

	if err := context.Bind(&templateGroup); err != nil {
		return response.NewBadRequest(context, err)
	}

	templateService := services.NewTemplateService(controller.service.DB)
	templateParser := &parsers.TemplateParser{}

	journalService := services.NewJournalService(controller.service.DB)

	journal := &models.Journal{

		Status:   enums.JournalStatuses().PENDING,
		Approved: true,
		Datetime: &templateGroup.Datetime,
		Memo:     templateGroup.Memo,
		BookID:   templateGroup.BookId,
		//Transactions: make([]models.Transaction, 0,99),
	}

	journal.TenantId = tenantId

	if journal.BookID == 0 {

		book := context.Get("book")
		if book != nil {
			journal.BookID = book.(*models.Book).ID
		}

	}

	errorFound := false
	var errorList []error

	for _, data := range templateGroup.TemplateDatas {
		tm := templateService.FindByName(data.TemplateName, int(tenantId))

		if tm.ID == 0 {
			errorFound = true
			msg := errors.New(fmt.Sprintf("%s|%s", localization.TemplateNotFound, data.TemplateName))
			errorList = append(errorList, msg)
		}

		templateParser.SetTemplate(tm)

		_, err := templateParser.Parse(data, journal, controller.service.DB)
		if err != nil {
			utils.Log("error", err.Error())
			return context.JSON(400, "err")
		}

	}

	if errorFound == true {
		return response.GetErrorsArrayLocalizedResponse(context, "journals_", errorList)
	}

	j, err := journalService.Create(*journal, nil)

	//return context.JSON(200, journal)

	if err != nil {
		return response.NewBadRequestWithDatabaseLocalizeError(context, "journals_", err)
	}

	return response.NewSuccessResponseWithData(context, j)
}

// @Summary find journal by id
// @Tags Journal
// @Journal
// @Accept json
// @Param X-TenantID header int true "X-TenantID"
// @Param Id path int true "Id"
// @Param output query string false "pdf"
// @Produce json
// @Schema template
// @Success 200 {object} Template
// @Router /journals/{id} [get]
// @Security OAuth2Password
func (controller *JournalsController) find(c echo.Context) error {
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
	journal := controller.service.FindById(uint64(id), int(tenantId))
	if journal.ID != uint64(id) {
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
			responseBytes, err := utils.GetJournalDetailsPdfReport(journal, tenant)

			if err != nil {
				return response.NewConflictWithMessage(c, localization.ReportServerError, true, err)
			}

			writeContextBinaryHeaders(c, fmt.Sprintf("journal-%d", id), pdfFile)
			c.Response().Write(responseBytes)
			return nil
		}
	}

	return c.JSON(
		http.StatusOK,
		commons.ApiResponse{
			Data:         journal,
			Message:      controller.localization.LoadMessage(c, localization.ObjectFound),
			ResponseCode: commons.RESP_CODE_OK,
		})
}

// @Summary update journal
// @Tags Journal
// @Journal
// @Accept json
// @Param X-TenantID header int true "X-TenantID"
// @Param Id path int true "Id"
// @Param Journal body Journal true "Journal"
// @Produce json
// @Schema template
// @Success 200 {object} Journal
// @Router /journals/{id} [put]
// @Security OAuth2Password
func (controller *JournalsController) update(c echo.Context) error {

	id, err := utils.ConvertStringToInt(c.Param("id"))

	tenantId, tenantIdParseErr := utils.ConvertInterfaceToInt(c.Get(tenantIdHeader))
	if err != nil || (tenantIdParseErr != nil) {
		return c.JSON(400, commons.ApiResponse{Data: nil,
			Message: controller.localization.LoadMessage(c, localization.BadRequest)})
	}

	j := controller.service.FindById(uint64(id), int(tenantId))

	if j == nil || j.ID == 0 {
		return response.NewNotFoundError(c)
	}

	journal := models.Journal{}
	journal.CreatedAt = j.CreatedAt
	tenantId, tIdErr := utils.ConvertInterfaceToInt(c.Get(tenantIdHeader))
	if err := c.Bind(&journal); err != nil || (tIdErr != nil) {
		utils.Log("error", err)
		return c.JSON(
			http.StatusBadRequest,
			commons.ApiResponse{
				Message:      controller.localization.LoadMessage(c, localization.BadRequest),
				ResponseCode: commons.RESP_CODE_UNKNOWN_ERROR,
			})
	}

	original := controller.service.FindById(uint64(id), int(tenantId))
	if original == nil {
		return c.JSON(http.StatusNotFound, commons.ApiResponse{Data: nil,
			Message: controller.localization.LoadMessage(c, localization.NotFound)})
	}

	if original.IsAutomatic == true {
		return c.JSON(http.StatusNotAcceptable, commons.ApiResponse{Data: nil,
			Message: controller.localization.LoadMessage(c, localization.UpdateNotAllowed)})
	}

	journal.TenantId = tenantId
	journal.Type = original.Type
	journal.IsAutomatic = original.IsAutomatic
	//if c.QueryParam("datetime") == "" || journal.Datetime.Year() == 0 {
	//	journal.Datetime = time.Now()
	//}
	if c.QueryParam("datetime") != "" {
		datetime, err := time.Parse(time.RFC3339, c.QueryParam("datetime"))
		if err != nil {
			utils.Log("error", err.Error())
			return c.JSON(
				http.StatusBadRequest,
				commons.ApiResponse{
					Message:      controller.localization.LoadMessage(c, localization.BadRequest),
					ResponseCode: commons.RESP_CODE_UNKNOWN_ERROR,
				})
		}
		journal.Datetime = &datetime
	}
	if journal.BookID == 0 {
		if c.QueryParam("bookId") != "" {
			bookIdStr := c.QueryParam("bookId")

			bookId, err := utils.ConvertStringToInt(bookIdStr)

			if err != nil {
				return response.NewBadRequest(c, err)
			}

			journal.BookID = uint64(bookId)
		} else {
			book := c.Get("book")
			if book == nil {
				return response.NewNotFoundErrorWithMessage(c, localization.BookNotFound, true)
			}
			journal.BookID = book.(*models.Book).ID
		}
	}
	journal.ID = uint64(id)
	result, err := controller.service.Update(&journal, nil, false)

	if err != nil {
		return c.JSON(
			http.StatusBadRequest,
			commons.ApiResponse{
				Message:      controller.localization.LoadMessage(c, err.Error()),
				ResponseCode: commons.RESP_CODE_UNKNOWN_ERROR,
			})
	}

	if result != nil && result.ID != 0 {
		go controller.logService.CreateLog(int(tenantId), c.Get(authenticatedUser), actionTypes.CREATE, "created journal .", result)
		return c.JSON(
			http.StatusCreated,
			commons.ApiResponse{
				Message:      controller.localization.LoadMessage(c, localization.SuccessCreated),
				ResponseCode: commons.RESP_CODE_OK,
				Data:         result,
			})

	} else {
		msg := localization.GetLocalizedDatabaseError(c, err, "journals_")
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
func (controller *JournalsController) delete(c echo.Context) error {
	id, err := utils.ConvertStringToInt(c.Param("id"))

	tenantId, tenantIdParseErr := utils.ConvertInterfaceToInt(c.Get(tenantIdHeader))
	if err != nil || (tenantIdParseErr != nil) {
		return c.JSON(400, commons.ApiResponse{Data: nil,
			Message: controller.localization.LoadMessage(c, localization.BadRequest)})
	}
	journal := controller.service.FindById(uint64(id), int(tenantId))
	if journal == nil {
		return c.JSON(http.StatusNotFound, commons.ApiResponse{Data: nil,
			Message: controller.localization.LoadMessage(c, localization.NotFound)})
	}

	if journal.IsAutomatic == true {
		return c.JSON(http.StatusNotAcceptable, commons.ApiResponse{Data: nil,
			Message: controller.localization.LoadMessage(c, localization.DeleteAutomaticJournalNotAllowed)})
	}
	deleted, err := controller.service.DeleteById(uint64(id), int(tenantId))
	if deleted == 1 {
		go controller.logService.CreateLog(int(tenantId), c.Get(authenticatedUser), actionTypes.DELETE, "delete journal", nil)
		return c.JSON(
			http.StatusOK,
			commons.ApiResponse{Data: deleted, Message: controller.localization.LoadMessage(c, localization.SuccessDeleted)})
	} else if err != nil {
		return c.JSON(
			http.StatusNotFound,
			commons.ApiResponse{
				Message: controller.localization.LoadMessage(c, err.Error()),
			})
	}
	return c.JSON(
		http.StatusNotFound,
		commons.ApiResponse{
			Message: controller.localization.LoadMessage(c, localization.NotFound),
		})
}

// @Summary get all journal
// @Tags Journal
// @Journal
// @Accept json
// @Produce json
// @Schema Journal
// @Param X-TenantID header int true "X-TenantID"
// @Param page query int false "page"
// @Param perPage query int false "perPage"
// @Param orderBy query string false "orderBy"
// @Param filters query string false "filters"
// @Param output query string false "pdf"
// @Success 200 {array} Journal
// @Router /journals [get]
// @Security OAuth2Password
func (controller *JournalsController) findAll(c echo.Context) error {

	searchMode := false
	if c.Request().Method == http.MethodPost {
		searchMode = true
	}

	tenantId, err := utils.ConvertInterfaceToInt(c.Get(tenantIdHeader))
	if err != nil {
		return c.JSON(400, commons.ApiResponse{Data: nil,
			Message: controller.localization.LoadMessage(c, localization.BadRequest)})
	}

	tenant := services.NewTenantService(controller.service.DB).FindById(uint(tenantId))
	orderBy := c.Get("orderBy").(*commons.Ordering)
	filtering := c.Get("filters").(*[]commons.Filtering)

	result := controller.service.FindAll(
		int(tenantId),
		c.Get("page").(uint),
		c.Get("perPage").(uint),
		orderBy,
		filtering,
		searchMode,
		c.QueryParam("output"),
	)

	message := controller.localization.LoadMessage(c, localization.ObjectFound)
	data := result.Data.(*[]models.Journal)
	if len(*data) == 0 {
		message = controller.localization.LoadMessage(c, localization.ObjectListIsEmpty)
	}

	output := c.QueryParam("output")

	if output != "" {

		jDto := dtos.JournalsListReportDTO{
			Journals:    *data,
			CompanyName: tenant.Name,
		}

		for _, filter := range *filtering {
			fmt.Println(filter)
			if filter.FieldName == "code" {
				if reflect.TypeOf(filter.Value).Kind() == reflect.Slice {
					value := filter.Value.([]interface{})
					if len(value) > 1 {
						jDto.FromCode = fmt.Sprintf("%s", value[0])
						jDto.ToCode = fmt.Sprintf("%s", value[1])
					}
				}
			}
			if filter.FieldName == "journals.datetime" {

				if reflect.TypeOf(filter.Value).Kind() == reflect.Slice {
					value := filter.Value.([]interface{})
					if len(value) > 1 {
						jDto.FromDate = fmt.Sprintf("%s", value[0])
						jDto.ToDate = fmt.Sprintf("%s", value[1])
					}
				}
			}

			if filter.FieldName == "journals.id" {

				if reflect.TypeOf(filter.Value).Kind() == reflect.Slice {
					value := filter.Value.([]interface{})
					if len(value) > 1 {
						jDto.FromCode = fmt.Sprintf("%s", value[0])
						jDto.ToCode = fmt.Sprintf("%s", value[1])
					}
				}
			}

			if filter.FieldName == "transactions.default_account_id" {
				dfId, err := utils.ConvertStringToInt(filter.Value.(string))
				if err == nil {
					account := services.NewAccountService(controller.service.DB).FindById(uint64(dfId), int(tenantId))
					jDto.AccountName = account.Name
					fmt.Println(jDto.AccountName)
				}
			}
		}
		if output == pdfFile {
			result, err := utils.GetJournlasListPdfReport(jDto, *tenant)
			if err != nil {
				return response.NewConflictWithMessage(c, localization.ReportServerError, true, err)
			}
			writeContextBinaryHeaders(c, "journals-list", pdfFile)
			c.Response().Write(result)
			return nil
		}
		//else if output == excelFile {
		//	result, err := controller.service.GetGeneralJournalsExcelReport(data)
		//	if err != nil {
		//	}
		//	writeContextBinaryHeaders(c, "journals-list", xlsx)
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
