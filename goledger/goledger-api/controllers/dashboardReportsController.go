package controllers

import (
	"github.com/labstack/echo/v4"
	"goledger/config"
	"goledger/goledger-api/localization"
	"goledger/goledger-api/response"
	"goledger/goledger-core/dtos"
	"goledger/goledger-core/services"
	"goledger/utils"
	"gorm.io/gorm"
	"time"
)

type DashboardReportsController struct {
	reportService *services.ReportService
	localization  *localization.Localization
}

func (drc *DashboardReportsController) Initialize(router *echo.Group, db *gorm.DB) {
	drc.reportService = services.NewReportService(db)
	drc.localization = localization.NewLocalization()

	router.GET("", drc.getReport)
}

// @Summary get dashboard reports
// @Tags DashboardReports
// @Accept json
// @Produce json
// @Param X-TenantID header int true "X-TenantID"
// @Param bookId query int true "bookId"
// @Param fromDate query int true "fromDate"
// @Param toDate query int true "toDate"
// @Success 200 {array} dtos.InComeExpenseReportDTO
// @Router / [get]
// @Security OAuth2Password
func (drc *DashboardReportsController) getReport(ctx echo.Context) error {

	input := dtos.IncomeReportInput{}

	tenantIdStr := ctx.Get(tenantIdHeader)
	bookIdStr := ctx.QueryParam("bookId")

	if bookIdStr != "" {
		id, err := utils.ConvertStringToInt(bookIdStr)
		if err != nil {
			return response.NewBadRequest(ctx, err)
		}
		input.BookId = int(id)
	}

	fromDateStr := ctx.QueryParam("fromDate")
	toDateStr := ctx.QueryParam("toDate")

	if fromDateStr != "" {
		fromDate, err := time.Parse(config.DateTimeFormat, fromDateStr)
		if err != nil {
			return response.NewBadRequest(ctx, err)
		}
		input.FromDate = fromDate.UTC()
	}

	if toDateStr != "" {
		toDate, err := time.Parse(config.DateTimeFormat, toDateStr)
		if err != nil {
			return response.NewBadRequest(ctx, err)
		}
		input.ToDate = toDate.UTC()
	}

	tenantId, tenantIdErr := utils.ConvertInterfaceToInt(tenantIdStr)

	if tenantIdErr != nil {
		return response.NewBadRequest(ctx, tenantIdErr)
	}

	input.TenantId = int(tenantId)

	return response.NewSuccessResponseWithData(ctx, drc.reportService.IncomeReportManager.GetReport(&input))
}
