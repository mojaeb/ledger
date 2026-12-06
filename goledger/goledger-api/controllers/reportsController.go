package controllers

import (
	"fmt"
	"github.com/labstack/echo/v4"
	"goledger/commons"
	"goledger/config"
	"goledger/goledger-api/localization"
	"goledger/goledger-api/middlewares"
	"goledger/goledger-api/response"
	"goledger/goledger-core/dtos"
	"goledger/goledger-core/error_messages"
	"goledger/goledger-core/services"
	summaryJournal "goledger/grpc_reports/journal"
	"goledger/grpc_reports/summaryExtraAccount"
	"goledger/utils"
	"gorm.io/gorm"
	"net/http"
	"strconv"
	"strings"
	"time"
)

type ReportsController struct {
	service         *services.ReportService
	overviewService *services.OverviewService
	localization    *localization.Localization
}

func (controller *ReportsController) Initialize(router *echo.Group, db *gorm.DB) {
	controller.service = services.NewReportService(db)
	controller.overviewService = services.NewOverviewService(db)

	controller.localization = localization.NewLocalization()
	router.GET("/trial-balance", controller.trialBalanceReport)
	router.GET("/six-column-trial-balance", controller.sixColumnTrialBalance)
	router.GET("/account-overview", controller.getAccountOverView)
	router.GET("/profit-and-loss", controller.profitAndLossHandler)
	//router.GET("/transactions-and-balance", controller.transactionsAndBalanceHandler)
	router.GET("/general-journal", controller.generalGournalHandler, middlewares.PaginationMiddleware, middlewares.OrderingMiddleware)
	router.GET("/turnover", controller.turnover, middlewares.PaginationMiddleware, middlewares.OrderingMiddleware)
	router.GET("/balance-sheet", controller.balanceSheetReport, middlewares.PaginationMiddleware)
	router.GET("/summary-journal", controller.SummaryJournal)
	router.GET("/extra-account-summary", controller.ExtraAccountSummary)
}

func (controller *ReportsController) trialBalanceHandler(c echo.Context) error {
	level, err := utils.ConvertStringToInt(c.QueryParam("level"))

	tenantId, tenantIdParseError := utils.ConvertInterfaceToInt(c.Get(tenantIdHeader))
	if err != nil || (tenantIdParseError != nil) {
		return c.JSON(400, commons.ApiResponse{Data: nil,
			Message: controller.localization.LoadMessage(c, localization.BadRequest)})
	}

	bookId, bookErr := utils.ConvertStringToInt(c.QueryParam("bookId"))
	if bookErr != nil {
		return c.JSON(http.StatusBadRequest, commons.ApiResponse{Data: nil, Message: bookErr.Error()})
	}
	from := c.QueryParam("from")
	to := c.QueryParam("to")
	result, err := controller.service.TrialBalance(int(tenantId), uint(bookId), uint(level), from, to)
	if err != nil {
		return c.JSON(http.StatusBadRequest, commons.ApiResponse{Data: nil, Message: err.Error()})
	} else {
		return c.JSON(http.StatusOK, commons.ApiResponse{Data: result})
	}

}

// @Tags Reports
// @ID
// @Accept json
// @Produce json
// @Param X-TenantID header int true "X-TenantID"
// @Param bookId query int true "bookId"
// @Param output query string false "pdf"
// @Success 200 {array} ProfitAndLossDTO
// @Router /reports/profit-and-loss [get]
// @Security OAuth2Password
func (controller *ReportsController) profitAndLossHandler(context echo.Context) error {

	bookIdStr := context.QueryParam("bookId")
	tenantIdStr := context.Get(tenantIdHeader)

	tenantId, tenantIdError := utils.ConvertInterfaceToInt(tenantIdStr)
	bookId, bookIdErr := utils.ConvertStringToInt(bookIdStr)

	if bookIdErr != nil || tenantIdError != nil {
		return response.NewBadRequest(context, tenantIdError, bookIdErr)
	}

	report := controller.service.ProfitAndLossReportManager.GetReport(uint64(tenantId), uint64(bookId))

	output := context.QueryParam("output")
	if output != "" {
		tenantService := services.NewTenantService(controller.service.DB)
		tenant := tenantService.FindById(uint(tenantId))
		book := services.NewBookService(controller.service.DB).FindById(uint64(bookId), tenantId)
		if output == pdfFile {
			res, err := utils.GetProfitAndLossPdfReport(*report, *tenant, book)

			if err != nil {
				return response.NewConflictWithMessage(context, localization.ReportServerError, true, err)
			}

			writeContextBinaryHeaders(context, "profit-and-loss", pdfFile)
			context.Response().Write(res)

			return nil
		}
	}

	return response.NewSuccessResponseWithData(context, report)
}

func (controller *ReportsController) journalReportsManager(context echo.Context) error {

	page := context.Get("page").(uint)
	perPage := context.Get("perPage").(uint)
	orderBy := context.Get("orderBy").(*commons.Ordering)

	requestHasPaginationParam := false

	if context.QueryParam("page") != "" && context.QueryParam("perPage") != "" {
		requestHasPaginationParam = true
	}

	bookId, bookError := utils.ConvertStringToInt(context.QueryParam("bookId"))

	tenantId, err := utils.ConvertInterfaceToInt(context.Get(tenantIdHeader))
	if err != nil {
		return response.NewBadRequestWithMessage(context, localization.BadRequest, true)
	}
	if bookError != nil {
		return context.JSON(http.StatusBadRequest,
			commons.ApiResponse{Data: nil, Message: controller.localization.LoadMessage(context, localization.BadRequest)})
	}
	output := context.QueryParam("output")
	from := context.QueryParam("from")
	to := context.QueryParam("to")
	memoFilerStr := context.QueryParam("memo")

	accountId := 0
	if context.QueryParam("accountId") != "" {
		accountIdParam, e := utils.ConvertStringToInt(context.QueryParam("accountId"))
		if e != nil {
			return response.NewBadRequest(context, e)
		}
		accountId = int(accountIdParam)
	}

	if accountId != 0 {
		ac := services.NewAccountService(controller.service.DB).FindById(uint64(accountId), int(tenantId))
		if ac.ID == 0 {
			return response.NewNotFoundError(context)
		}
	}

	fromCode := 0
	toCode := 0

	extraAccountId := 0

	if context.QueryParam("fromCode") != "" {
		startCode, err1 := utils.ConvertStringToInt(context.QueryParam("fromCode"))
		if err1 != nil {
			return response.NewBadRequest(context, err1)
		}
		fromCode = int(startCode)
	}

	tenant := services.NewTenantService(controller.service.DB).FindById(uint(tenantId))
	if context.QueryParam("toCode") != "" {
		endCode, err2 := utils.ConvertStringToInt(context.QueryParam("toCode"))
		if err2 != nil {
			return response.NewBadRequest(context, err2)
		}
		toCode = int(endCode)
	}

	if context.QueryParam("extraAccountId") != "" {
		exId, exIdErr := utils.ConvertStringToInt(context.QueryParam("extraAccountId"))
		if exIdErr != nil {
			return response.NewBadRequest(context, exIdErr)
		}
		extraAccountId = int(exId)
	}
	account := services.NewAccountService(controller.service.DB).FindById(uint64(accountId), int(tenantId))
	result := controller.service.GeneralJournal(int(tenantId), uint(bookId), from, to, page, perPage, fromCode, toCode, accountId, extraAccountId, context.QueryParam("ordering"), *orderBy, true, requestHasPaginationParam, memoFilerStr)
	if strings.ToLower(strings.TrimSpace(output)) == excelFile {
		if strings.Contains(context.Path(), "general-journal") {

			writeContextBinaryHeaders(context, "general-journal", xlsx)

			buffer, err := controller.service.GetGeneralJournalExcelReport(result.Data.(*dtos.GeneralJournalDto))
			if err != nil {
				return context.JSON(http.StatusInternalServerError,
					commons.ApiResponse{Data: nil, Message: err.Error()})
			}
			context.Response().Write(buffer)
			return nil

		} else if strings.Contains(context.Path(), "turnover") {

			writeContextBinaryHeaders(context, "turnover", xlsx)
			resultBytes, err := controller.service.GetTurnoverExcelReport(result.Data.(*dtos.GeneralJournalDto))
			if err != nil {
				return context.JSON(http.StatusInternalServerError,
					commons.ApiResponse{Message: controller.localization.LoadMessage(context, error_messages.ReportServerError)})
			}

			context.Response().Write(resultBytes)
			return nil

		}

	} else if strings.ToLower(strings.TrimSpace(output)) == pdfFile {

		if strings.Contains(context.Path(), "general-journal") {

			report, err := utils.GetGneralJournalPdfReport(result.Data.(*dtos.GeneralJournalDto), *tenant, *account, from, to, fromCode, toCode)
			if err != nil {
				utils.Log("error", err.Error())
				return response.NewConflictWithMessage(context, localization.ReportServerError, true, err)
			}

			writeContextBinaryHeaders(context, "general-journal", pdfFile)
			context.Response().Write(report)

		} else if strings.Contains(context.Path(), "turnover") {
			extraAccount := &ExtraAccount{}
			if extraAccountId != 0 {
				extraAccount = services.NewExtraAccountService(controller.service.DB).FindById(uint64(extraAccountId), int(tenantId))
			}

			report, err := utils.GetTurnoverPdfReport(result.Data.(*dtos.GeneralJournalDto), *tenant, *account, extraAccount, from, to, fromCode, toCode)
			if err != nil {
				utils.Log("error", err.Error())
				return response.NewConflictWithMessage(context, localization.ReportServerError, true, err)
			}

			writeContextBinaryHeaders(context, "turnover", pdfFile)
			context.Response().Write(report)
		}

		return nil

	}
	data := controller.service.GeneralJournal(int(tenantId), uint(bookId), from, to, page, perPage, fromCode, toCode, accountId, extraAccountId, context.QueryParam("ordering"), *orderBy, false, requestHasPaginationParam, memoFilerStr)
	return context.JSON(http.StatusOK, commons.ApiResponse{
		Data:         data.Data,
		Pagination:   result.Pagination,
		ResponseCode: commons.RESP_CODE_OK,
	})

}

// @Tags Reports
// @Accept json
// @Produce json
// @Param X-TenantID header int true "X-TenantID"
// @Param bookId query int true "bookId"
// @Param output query string false "pdf"
// @Param from query string false "from"
// @Param to query string false "to"
// @Param fromCode query int false "fromCode"
// @Param toCode query int false "toCode"
// @Success 200 {array} GeneralJournalDto
// @Router /reports/general-journal [get]
// @Security OAuth2Password
func (controller *ReportsController) generalGournalHandler(ctx echo.Context) error {
	return controller.journalReportsManager(ctx)
}

// @Tags Reports
// @Accept json
// @Produce json
// @Param X-TenantID header int true "X-TenantID"
// @Param bookId query int true "bookId"
// @Param output query string false "output"
// @Param from query string false "from"
// @Param to query string false "to"
// @Param fromCode query int false "fromCode"
// @Param toCode query int false "toCode"
// @Param output query string false "pdf"
// @Success 200 {array} GeneralJournalDto
// @Router /reports/turnover [get]
// @Security OAuth2Password
func (controller *ReportsController) turnover(ctx echo.Context) error {
	return controller.journalReportsManager(ctx)
}

// @Tags Reports
// @Accept json
// @Produce json
// @Param X-TenantID header int true "X-TenantID"
// @Param bookId query int true "bookId"
// @Param level query int true "level"
// @Param fromDate query string false "fromDate"
// @Param toDate query string false "toDate"
// @Param output query string false "pdf"
// @Success 200 {object} BalanceSheet
// @Router /reports/balance-sheet [get]
// @Security OAuth2Password
func (controller *ReportsController) balanceSheetReport(context echo.Context) error {
	se := controller.service.BalanceSheetReportManager
	bookStr := context.QueryParam("bookId")
	bookId := 0
	if bookStr != "" {
		id, err := utils.ConvertStringToInt(bookStr)
		if err != nil {
			return response.NewBadRequest(context, err)
		}
		bookId = int(id)
	}
	tenantStr := context.Get(tenantIdHeader)
	tenantId := 0
	if tenantStr != nil {
		id, err := utils.ConvertInterfaceToInt(tenantStr)
		if err != nil {
			return response.NewBadRequest(context, err)
		}
		tenantId = int(id)
	}

	level := 0
	levelStr := context.QueryParam("level")
	if levelStr != "" {
		levelValue, _ := utils.ConvertStringToInt(levelStr)
		level = int(levelValue)
	}

	result := se.GetBalanceSheetReport(tenantId, bookId, level, context.QueryParam("fromDate"), context.QueryParam("toDate"))
	tenant := services.NewTenantService(controller.service.DB).FindById(uint(tenantId))
	result.Tenant = tenant
	output := context.QueryParam("output")
	if output != "" {
		switch output {
		case pdfFile:
			report, err := utils.GetBalanceSheetPdfReport(result)
			if err != nil {
				utils.Log("error", err.Error())
				return response.NewConflictWithMessage(context, localization.ReportServerError, true, err)
			}
			writeContextBinaryHeaders(context, "balance-sheet", pdfFile)
			context.Response().Write(report)
			return nil

		case excelFile:
			report, err := utils.GenerateBalanceSheetExcelReport(result)
			if err != nil {
				utils.Log("error", err.Error())
				return response.NewBadRequest(context, err)
			}
			writeContextBinaryHeaders(context, "balance-sheet", xlsx)
			context.Response().Write(report)
			return nil
		}
	}
	return response.NewSuccessResponseWithData(context, result)
}

// @Tags Reports
// @Accept json
// @Produce json
// @Param X-TenantID header int true "X-TenantID"
// @Param bookId query int true "bookId"
// @Param level query int true "level"
// @Param id query int false "id"
// @Param fromDate query string false "fromDate"
// @Param toDate query string false "toDate"
// @Param showAllAccountsBalance query boolean false "showAllAccountsBalance"
// @Param output query string false "pdf"
// @Success 200 {object} TrialBalance
// @Router /reports/trial-balance [get]
// @Security OAuth2Password
func (controller *ReportsController) trialBalanceReport(context echo.Context) error {

	reportManager := controller.service.TrialBalanceReportManager
	fromAccountCodeStr := context.QueryParam("fromAccountCode")
	toAccountCodeStr := context.QueryParam("toAccountCode")
	input := dtos.TrialBalanceReportInput{}

	if fromAccountCodeStr != "" {
		fromCode, err := utils.ConvertStringToInt(fromAccountCodeStr)
		if err != nil {
			return response.NewBadRequest(context, err)
		}
		code := int(fromCode)
		input.FromAccountCode = &code
	}

	if toAccountCodeStr != "" {
		fromCode, err := utils.ConvertStringToInt(toAccountCodeStr)
		if err != nil {
			return response.NewBadRequest(context, err)
		}
		code := int(fromCode)
		input.ToAccountCode = &code
	}

	tenantIdStr := context.Get(tenantIdHeader)
	if tenantIdStr != "" {
		tenantId, err := utils.ConvertInterfaceToInt(tenantIdStr)
		if err != nil {
			return response.NewBadRequest(context, err)
		}
		input.TenantId = int(tenantId)
	}

	bookIdStr := context.QueryParam("bookId")
	if bookIdStr != "" {
		bookId, err := utils.ConvertStringToInt(bookIdStr)
		if err != nil {
			return response.NewBadRequest(context, err)
		}
		input.BookId = int(bookId)
	}

	levelStr := context.QueryParam("level")
	if levelStr != "" {
		level, err := utils.ConvertStringToInt(levelStr)
		if err != nil {
			return response.NewBadRequest(context, err)
		}
		input.Level = int(level)
	}

	idStr := context.QueryParam("id")
	if idStr != "" {
		id, err := utils.ConvertStringToInt(idStr)
		if err != nil {
			return response.NewBadRequest(context, err)
		}
		input.Id = int(id)
	}

	fromDateStr := context.QueryParam("fromDate")

	if fromDateStr != "" {
		date, err := time.Parse(config.DateTimeFormat, fromDateStr)

		if err != nil {
			return response.NewBadRequest(context, err)
		}

		input.FromDate = &date
	}

	toDateStr := context.QueryParam("toDate")
	if toDateStr != "" {
		date, err := time.Parse(config.DateTimeFormat, toDateStr)

		if err != nil {
			return response.NewBadRequest(context, err)
		}

		input.ToDate = &date
	}

	allAccountsBalanceStr := context.QueryParam("showAllAccountsBalance")
	if allAccountsBalanceStr != "" {
		show, err := strconv.ParseBool(allAccountsBalanceStr)
		if err != nil {
			return response.NewBadRequest(context, err)
		}
		input.ShowAllAccountsBalance = show
	}

	isSixColumnStr := context.QueryParam("isSixColumn")

	if strings.TrimSpace(isSixColumnStr) != "" {
		isSixColumn, err := strconv.ParseBool(isSixColumnStr)

		if err != nil {
			return response.NewBadRequest(context, err)
		}

		input.IsSixColumnReport = isSixColumn
	}

	report, err := reportManager.GetTrialBalanceReport(input)

	if err != nil {

		utils.Log("error", err.Error())

		return context.JSON(http.StatusInternalServerError, &commons.ApiResponse{
			Data:    nil,
			Message: controller.localization.LoadMessage(context, err.Error()),
		})
	}

	report.Tenant = services.NewTenantService(controller.service.DB).FindById(uint(input.TenantId))

	if input.Level == 1 {
		report.AccountGroupName = services.NewAccountGroupService(controller.service.DB).FindById(uint(input.Id), input.TenantId).Name
	} else if input.Level == 2 || input.Level == 3 {
		ac := services.NewAccountService(controller.service.DB).FindById(uint64(input.Id), input.TenantId)
		if input.Level == 2 {
			report.RootAccountName = ac.Name
		} else if input.Level == 3 {
			report.DefiniteAccountName = ac.Name
		}
	}

	output := context.QueryParam("output")
	if output != "" {
		tenant := services.NewTenantService(controller.service.DB).FindById(uint(input.TenantId))
		if output == pdfFile {
			pdfResponse, err := utils.GetTrialBalancePdfReport(*report, input.Level, input.Id, *tenant)

			if err != nil {
				return response.NewConflictWithMessage(context, localization.ReportServerError, true, err)
			}

			writeContextBinaryHeaders(context, "trial-balance", pdfFile)
			context.Response().Write(pdfResponse)
			return nil
		} else if output == excelFile {
			writeContextBinaryHeaders(context, "trial-balance", xlsx)
			excelResponse, _ := controller.service.GenerateTrialBalanceExcelReport(*report, input.Level, input.Id)
			writeContextBinaryHeaders(context, "trial-balance", pdfFile)
			context.Response().Write(excelResponse)
			return nil
		}
	}

	return response.NewSuccessResponseWithData(context, report)

}

// @Tags Reports
// @Accept json
// @Produce json
// @Param X-TenantID header int true "X-TenantID"
// @Param id query int true "id"
// @Param level query int true "level"
// @Success 200 {object} dtos.AccountOverviewDTO
// @Router /reports/account-overview [get]
// @Security OAuth2Password
func (controller *ReportsController) getAccountOverView(ctx echo.Context) error {
	extraAccountId := 0
	accountId := 0
	extraAccountIdStr := ctx.QueryParam("extraAccountId")
	accountIdStr := ctx.QueryParam("accountId")

	if accountIdStr != "" {
		acId, err := utils.ConvertStringToInt(accountIdStr)
		if err != nil {
			return response.NewBadRequest(ctx)
		}
		accountId = int(acId)
	}

	if extraAccountIdStr != "" {
		exId, err := utils.ConvertStringToInt(extraAccountIdStr)
		if err != nil {
			return response.NewBadRequest(ctx)
		}
		extraAccountId = int(exId)
	}

	tenantStr, tenantParseError := utils.ConvertInterfaceToInt(ctx.Get(tenantIdHeader))

	if tenantParseError != nil {
		return response.NewBadRequest(ctx, tenantParseError)
	}

	tenantId, _ := utils.ConvertInterfaceToInt(tenantStr)

	var bookId int
	bId, bidErr := utils.ConvertStringToInt(ctx.QueryParam("bookId"))

	if bidErr != nil {
		return response.NewBadRequest(ctx)
	}

	bookId = int(bId)

	details := controller.overviewService.GetAccountOverview(int64(accountId), int64(extraAccountId), tenantId, bookId)

	return response.NewSuccessResponseWithData(ctx, details)
}

func (controller *ReportsController) SummaryJournal(ctx echo.Context) error {

	var input dtos.SummaryJournalInput

	bookId, err := strconv.Atoi(ctx.QueryParam("book_id"))
	if err != nil {
		return ctx.JSON(http.StatusInternalServerError, &commons.ApiResponse{
			Data:    nil,
			Message: controller.localization.LoadMessage(ctx, err.Error()),
		})
	}

	input.BookId = bookId

	fromDate, err := time.Parse("2006-01-02", ctx.QueryParam("from_date"))
	if err != nil {
		return ctx.JSON(http.StatusInternalServerError, &commons.ApiResponse{
			Data:    nil,
			Message: controller.localization.LoadMessage(ctx, err.Error()),
		})
	}

	input.FromDate = &fromDate

	toDate, err := time.Parse("2006-01-02", ctx.QueryParam("to_date"))
	if err != nil {
		return ctx.JSON(http.StatusInternalServerError, &commons.ApiResponse{
			Data:    nil,
			Message: controller.localization.LoadMessage(ctx, err.Error()),
		})
	}

	input.ToDate = &toDate

	tenantStr, tenantParseError := utils.ConvertInterfaceToInt(ctx.Get(tenantIdHeader))

	if tenantParseError != nil {
		return ctx.JSON(http.StatusBadRequest, &commons.ApiResponse{
			Data:    nil,
			Message: controller.localization.LoadMessage(ctx, tenantParseError.Error()),
		})
	}

	tenantId, _ := utils.ConvertInterfaceToInt(tenantStr)

	input.TenantId = uint64(tenantId)
	result, err := controller.service.SummaryJournalReport(input)
	if err != nil {
		return ctx.JSON(http.StatusInternalServerError, &commons.ApiResponse{
			Data:    nil,
			Message: controller.localization.LoadMessage(ctx, err.Error()),
		})
	}

	if ctx.QueryParam("output") == pdfFile {
		fromDateStr := ctx.QueryParam("from_date")
		toDateStr := ctx.QueryParam("to_date")
		tenant := services.NewTenantService(controller.service.DB).FindById(uint(tenantId))
		pdfReport, err := summaryJournal.GetPdfReport(*result, tenant, &fromDateStr, &toDateStr)

		if err != nil {
			return response.NewConflictWithMessage(ctx, localization.ReportServerError, true, err)
		}
		writeContextBinaryHeaders(ctx, "summary-journal", pdfFile)
		ctx.Response().Write(pdfReport)
		return nil
	}

	return ctx.JSON(http.StatusOK, &commons.ApiResponse{
		Data: result,
	})
}

func (controller *ReportsController) ExtraAccountSummary(ctx echo.Context) error {

	var input dtos.ExtraAccountSummaryReportInput

	bookId, err := strconv.Atoi(ctx.QueryParam("book_id"))
	if err != nil {
		return ctx.JSON(http.StatusInternalServerError, &commons.ApiResponse{
			Data:    nil,
			Message: controller.localization.LoadMessage(ctx, err.Error()),
		})
	}

	input.BookId = bookId

	extraAccountId, err := strconv.Atoi(ctx.QueryParam("extra_account_id"))
	if err != nil {
		return ctx.JSON(http.StatusInternalServerError, &commons.ApiResponse{
			Data:    nil,
			Message: controller.localization.LoadMessage(ctx, err.Error()),
		})
	}

	input.ExtraAccountId = extraAccountId

	fromDate, err := time.Parse("2006-01-02", ctx.QueryParam("from_date"))
	if err == nil {
		input.FromDate = &fromDate
	}

	toDate, err := time.Parse("2006-01-02", ctx.QueryParam("to_date"))
	if err == nil {
		input.ToDate = &toDate
	}

	tenantStr, tenantParseError := utils.ConvertInterfaceToInt(ctx.Get(tenantIdHeader))

	if tenantParseError != nil {
		return ctx.JSON(http.StatusBadRequest, &commons.ApiResponse{
			Data:    nil,
			Message: controller.localization.LoadMessage(ctx, tenantParseError.Error()),
		})
	}

	tenantId, _ := utils.ConvertInterfaceToInt(tenantStr)

	input.TenantId = uint64(tenantId)
	result, err := controller.service.ExtraAccountSummaryReport(input)
	if err != nil {
		return ctx.JSON(http.StatusInternalServerError, &commons.ApiResponse{
			Data:    nil,
			Message: controller.localization.LoadMessage(ctx, err.Error()),
		})
	}

	var output = ctx.QueryParam("output")
	output = strings.TrimSpace(output)
	if output != "" {

		if output == pdfFile {
			tenant := services.NewTenantService(controller.service.DB).FindById(uint(tenantId))
			extraAccount := services.NewExtraAccountService(controller.service.DB).FindById(uint64(extraAccountId), int(tenantId))
			accountName := ""
			if extraAccount != nil && extraAccount.ID > 0 {
				accountName = fmt.Sprintf("%d %s", extraAccount.Code, extraAccount.Name)
			}

			fromDateStr := ctx.QueryParam("from_date")
			toDateStr := ctx.QueryParam("to_date")

			pdfReport, err := summaryExtraAccount.GetPdfReport(*result, tenant, &fromDateStr, &toDateStr, accountName)

			if err != nil {
				return response.NewConflictWithMessage(ctx, localization.ReportServerError, true, err)
			}
			writeContextBinaryHeaders(ctx, "extra-account-summary", pdfFile)
			ctx.Response().Write(pdfReport)
			return nil
		} else if output == excelFile {
			excelReport, err := controller.service.GetExtraAccountSummaryExcelReport(result)

			if err == nil {
				writeContextBinaryHeaders(ctx, "extra-account-summary", xlsx)
				ctx.Response().Write(excelReport)
				return nil
			}
		}
	}

	return ctx.JSON(http.StatusOK, &commons.ApiResponse{
		Data: result,
	})
}

// @Summary Six-column trial balance with opening and movement totals
// @Tags Reports
// @Accept json
// @Produce json
// @Param X-TenantID header int true "X-TenantID"
// @Param bookId query int true "bookId"
// @Param level query int true "level"
// @Param fromDate query string false "fromDate"
// @Param toDate query string false "toDate"
// @Param showAllAccountsBalance query boolean false "showAllAccountsBalance"
// @Param output query string false "pdf or excel"
// @Success 200 {object} TrialBalance
// @Router /reports/six-column-trial-balance [get]
// @Security OAuth2Password
func (controller *ReportsController) sixColumnTrialBalance(context echo.Context) error {

	reportManager := controller.service.TrialBalanceReportManager

	input := dtos.TrialBalanceReportInput{}

	tenantIdStr := context.Get(tenantIdHeader)
	if tenantIdStr != "" {
		tenantId, err := utils.ConvertInterfaceToInt(tenantIdStr)
		if err != nil {
			return response.NewBadRequest(context, err)
		}
		input.TenantId = int(tenantId)
	}

	bookIdStr := context.QueryParam("bookId")
	if bookIdStr != "" {
		bookId, err := utils.ConvertStringToInt(bookIdStr)
		if err != nil {
			return response.NewBadRequest(context, err)
		}
		input.BookId = int(bookId)
	}

	levelStr := context.QueryParam("level")
	if levelStr != "" {
		level, err := utils.ConvertStringToInt(levelStr)
		if err != nil {
			return response.NewBadRequest(context, err)
		}
		input.Level = int(level)
	}

	fromDateStr := context.QueryParam("fromDate")
	if fromDateStr != "" {
		date, err := time.Parse(config.DateTimeFormat, fromDateStr)
		if err != nil {
			return response.NewBadRequest(context, err)
		}
		input.FromDate = &date
	}

	toDateStr := context.QueryParam("toDate")
	if toDateStr != "" {
		date, err := time.Parse(config.DateTimeFormat, toDateStr)
		if err != nil {
			return response.NewBadRequest(context, err)
		}
		input.ToDate = &date
	}

	allAccountsBalanceStr := context.QueryParam("showAllAccountsBalance")
	if allAccountsBalanceStr != "" {
		show, err := strconv.ParseBool(allAccountsBalanceStr)
		if err != nil {
			return response.NewBadRequest(context, err)
		}
		input.ShowAllAccountsBalance = show
	}

	input.IsSixColumnReport = true

	report, err := reportManager.GetTrialBalanceReport(input)

	if err != nil {

		utils.Log("error", err.Error())

		return context.JSON(http.StatusInternalServerError, &commons.ApiResponse{
			Data:    nil,
			Message: controller.localization.LoadMessage(context, err.Error()),
		})
	}

	report.Tenant = services.NewTenantService(controller.service.DB).FindById(uint(input.TenantId))

	if input.Level == 1 {
		report.AccountGroupName = services.NewAccountGroupService(controller.service.DB).FindById(uint(input.Id), input.TenantId).Name
	} else if input.Level == 2 || input.Level == 3 {
		ac := services.NewAccountService(controller.service.DB).FindById(uint64(input.Id), input.TenantId)
		if input.Level == 2 {
			report.RootAccountName = ac.Name
		} else if input.Level == 3 {
			report.DefiniteAccountName = ac.Name
		}
	}

	output := context.QueryParam("output")
	if output != "" {
		tenant := services.NewTenantService(controller.service.DB).FindById(uint(input.TenantId))
		if output == pdfFile {
			pdfResponse, err := utils.GetTrialBalancePdfReport(*report, input.Level, input.Id, *tenant)

			if err != nil {
				return response.NewConflictWithMessage(context, localization.ReportServerError, true, err)
			}

			writeContextBinaryHeaders(context, "trial-balance", pdfFile)
			context.Response().Write(pdfResponse)
			return nil
		} else if output == excelFile {
			writeContextBinaryHeaders(context, "trial-balance", xlsx)
			excelResponse, _ := controller.service.GenerateTrialBalanceExcelReport(*report, input.Level, input.Id)
			writeContextBinaryHeaders(context, "trial-balance", pdfFile)
			context.Response().Write(excelResponse)
			return nil
		}
	}

	return response.NewSuccessResponseWithData(context, report)

}
