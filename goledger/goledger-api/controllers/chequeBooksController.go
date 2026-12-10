package controllers

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/labstack/echo/v4"
	"goledger/goledger-core/models"
	"goledger/goledger-core/services"
	"goledger/utils"
	"gorm.io/gorm"
)

type ChequeBooksController struct {
	service *services.ChequeBookService
}

func (c *ChequeBooksController) Initialize(router *echo.Group, db *gorm.DB) {
	c.service = services.NewChequeBookService(db)
	router.GET("", c.list)
	router.POST("", c.create)
	router.PUT("/:id", c.update)
	router.GET("/:id/leaves", c.leaves)
	router.POST("/:id/void-leaf", c.voidLeaf)
	router.POST("/:id/issue-leaf", c.issueLeaf)
	router.DELETE("/:id", c.delete)
}

// @Summary Update a cheque book
// @Tags ChequeBook
// @Accept json
// @Param X-TenantID header int true "Tenant ID"
// @Param id path int true "Cheque book ID"
// @Param book body models.ChequeBook true "Cheque book"
// @Success 200 {object} models.ChequeBook
// @Router /cheque-books/{id} [put]
// @Security OAuth2Password
func (c *ChequeBooksController) update(ctx echo.Context) error {
	tenantID, bookID, err := c.ids(ctx)
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": "invalid tenant or cheque book id"})
	}
	var book models.ChequeBook
	if err := ctx.Bind(&book); err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": "invalid cheque book"})
	}
	book.ID = bookID
	if err := c.service.Update(tenantID, &book); err != nil {
		return c.chequeBookError(ctx, err)
	}
	return ctx.JSON(http.StatusOK, book)
}

// @Summary List cheque books
// @Tags ChequeBook
// @Param X-TenantID header int true "Tenant ID"
// @Success 200 {array} models.ChequeBook
// @Router /cheque-books [get]
// @Security OAuth2Password
func (c *ChequeBooksController) list(ctx echo.Context) error {
	tenantID, err := utils.ConvertInterfaceToInt(ctx.Get(tenantIdHeader))
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": "invalid tenant"})
	}
	books, err := c.service.List(tenantID)
	if err != nil {
		return ctx.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	return ctx.JSON(http.StatusOK, books)
}

// @Summary Create a cheque book and its leaves
// @Tags ChequeBook
// @Accept json
// @Param X-TenantID header int true "Tenant ID"
// @Param book body models.ChequeBook true "Cheque book"
// @Success 201 {object} models.ChequeBook
// @Router /cheque-books [post]
// @Security OAuth2Password
func (c *ChequeBooksController) create(ctx echo.Context) error {
	tenantID, err := utils.ConvertInterfaceToInt(ctx.Get(tenantIdHeader))
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": "invalid tenant"})
	}
	var book models.ChequeBook
	if err := ctx.Bind(&book); err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": "invalid cheque book"})
	}
	book.ID = 0
	if err := c.service.Create(tenantID, &book); err != nil {
		return c.chequeBookError(ctx, err)
	}
	return ctx.JSON(http.StatusCreated, book)
}

// @Summary List leaves in a cheque book
// @Tags ChequeBook
// @Param X-TenantID header int true "Tenant ID"
// @Param id path int true "Cheque book ID"
// @Success 200 {array} models.ChequeLeaf
// @Router /cheque-books/{id}/leaves [get]
// @Security OAuth2Password
func (c *ChequeBooksController) leaves(ctx echo.Context) error {
	tenantID, bookID, err := c.ids(ctx)
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": "invalid tenant or cheque book id"})
	}
	leaves, err := c.service.Leaves(tenantID, bookID)
	if err != nil {
		return ctx.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	return ctx.JSON(http.StatusOK, leaves)
}

// @Summary Void an unused cheque leaf
// @Tags ChequeBook
// @Accept json
// @Param X-TenantID header int true "Tenant ID"
// @Param id path int true "Cheque book ID"
// @Param number body map[string]int64 true "Leaf number"
// @Success 204
// @Router /cheque-books/{id}/void-leaf [post]
// @Security OAuth2Password
func (c *ChequeBooksController) voidLeaf(ctx echo.Context) error {
	tenantID, bookID, err := c.ids(ctx)
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": "invalid tenant or cheque book id"})
	}
	var request struct {
		Number int64 `json:"number"`
	}
	if err := ctx.Bind(&request); err != nil || request.Number <= 0 {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": "invalid leaf number"})
	}
	if err := c.service.VoidLeaf(tenantID, bookID, request.Number); err != nil {
		return c.chequeBookError(ctx, err)
	}
	return ctx.NoContent(http.StatusNoContent)
}

// @Summary Issue an unused cheque leaf to a cheque
// @Tags ChequeBook
// @Accept json
// @Param X-TenantID header int true "Tenant ID"
// @Param id path int true "Cheque book ID"
// @Param request body map[string]int64 true "Leaf number and cheque ID"
// @Success 204
// @Router /cheque-books/{id}/issue-leaf [post]
// @Security OAuth2Password
func (c *ChequeBooksController) issueLeaf(ctx echo.Context) error {
	tenantID, bookID, err := c.ids(ctx)
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": "invalid tenant or cheque book id"})
	}
	var request struct {
		Number   int64  `json:"number"`
		ChequeID uint64 `json:"cheque_id"`
	}
	if err := ctx.Bind(&request); err != nil || request.Number <= 0 || request.ChequeID == 0 {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": "invalid leaf number or cheque id"})
	}
	if err := c.service.IssueLeaf(tenantID, bookID, request.Number, request.ChequeID); err != nil {
		return c.chequeBookError(ctx, err)
	}
	return ctx.NoContent(http.StatusNoContent)
}

// @Summary Delete a cheque book without issued leaves
// @Tags ChequeBook
// @Param X-TenantID header int true "Tenant ID"
// @Param id path int true "Cheque book ID"
// @Success 204
// @Router /cheque-books/{id} [delete]
// @Security OAuth2Password
func (c *ChequeBooksController) delete(ctx echo.Context) error {
	tenantID, bookID, err := c.ids(ctx)
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": "invalid tenant or cheque book id"})
	}
	if err := c.service.Delete(tenantID, bookID); err != nil {
		return c.chequeBookError(ctx, err)
	}
	return ctx.NoContent(http.StatusNoContent)
}

func (c *ChequeBooksController) ids(ctx echo.Context) (int64, uint64, error) {
	tenantID, err := utils.ConvertInterfaceToInt(ctx.Get(tenantIdHeader))
	if err != nil {
		return 0, 0, err
	}
	bookID, err := strconv.ParseUint(ctx.Param("id"), 10, 64)
	if err != nil || bookID == 0 {
		return 0, 0, errors.New("invalid cheque book id")
	}
	return tenantID, bookID, nil
}

func (c *ChequeBooksController) chequeBookError(ctx echo.Context, err error) error {
	if errors.Is(err, services.ErrInvalidChequeBook) || errors.Is(err, services.ErrInvalidChequeLeaf) || errors.Is(err, services.ErrChequeLeafNotAvailable) || errors.Is(err, services.ErrChequeBookInUse) || errors.Is(err, services.ErrChequeRangeOverlap) {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return ctx.JSON(http.StatusNotFound, map[string]string{"error": err.Error()})
	}
	return ctx.JSON(http.StatusConflict, map[string]string{"error": err.Error()})
}
