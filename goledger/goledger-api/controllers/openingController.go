package controllers

import (
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/labstack/echo/v4"
	"goledger/goledger-core/services"
	"goledger/utils"
	"gorm.io/gorm"
)

type OpeningController struct {
	service *services.OpeningService
}

func (c *OpeningController) Initialize(router *echo.Group, db *gorm.DB) {
	c.service = services.NewOpeningService(db)
	router.GET("/summary", c.summary)
	router.POST("/finalize", c.finalize)
}

// @Summary Get opening-period summary for a book
// @Tags Opening
// @Param X-TenantID header int true "Tenant ID"
// @Param book_id query int true "Book ID"
// @Success 200 {object} services.OpeningSummary
// @Router /opening/summary [get]
// @Security OAuth2Password
func (c *OpeningController) summary(ctx echo.Context) error {
	tenantID, err := utils.ConvertInterfaceToInt(ctx.Get(tenantIdHeader))
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"message": "invalid tenant"})
	}
	bookID, err := strconv.ParseUint(ctx.QueryParam("book_id"), 10, 64)
	if err != nil || bookID == 0 {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"message": "invalid book id"})
	}
	summary, err := c.service.Summary(tenantID, bookID)
	if err != nil {
		return c.openingError(ctx, err)
	}
	return ctx.JSON(http.StatusOK, summary)
}

// @Summary Finalize the opening period after its journal balances
// @Tags Opening
// @Accept json
// @Param X-TenantID header int true "Tenant ID"
// @Param request body map[string]interface{} true "Book ID and optional opening date"
// @Success 200 {object} services.OpeningSummary
// @Router /opening/finalize [post]
// @Security OAuth2Password
func (c *OpeningController) finalize(ctx echo.Context) error {
	tenantID, err := utils.ConvertInterfaceToInt(ctx.Get(tenantIdHeader))
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"message": "invalid tenant"})
	}
	var request struct {
		BookID      uint64     `json:"book_id"`
		OpeningDate *time.Time `json:"opening_date"`
	}
	if err := ctx.Bind(&request); err != nil || request.BookID == 0 {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"message": "invalid book id or opening date"})
	}
	summary, err := c.service.Finalize(tenantID, request.BookID, request.OpeningDate)
	if err != nil {
		return c.openingError(ctx, err)
	}
	return ctx.JSON(http.StatusOK, summary)
}

func (c *OpeningController) openingError(ctx echo.Context, err error) error {
	if errors.Is(err, gorm.ErrRecordNotFound) || errors.Is(err, services.ErrOpeningJournalNotFound) {
		return ctx.JSON(http.StatusNotFound, map[string]string{"message": err.Error()})
	}
	if errors.Is(err, services.ErrOpeningJournalUnbalanced) || errors.Is(err, services.ErrInvalidOpeningDate) || errors.Is(err, services.ErrOpeningPeriodNotFinalized) || errors.Is(err, services.ErrBookNotInOpeningPeriod) {
		return ctx.JSON(http.StatusConflict, map[string]string{"message": err.Error()})
	}
	return ctx.JSON(http.StatusInternalServerError, map[string]string{"message": err.Error()})
}
