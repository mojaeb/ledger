package controllers

import (
	"errors"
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
	"goledger/goledger-core/validators"
	"goledger/utils"
	"gorm.io/gorm"
	"net/http"
)

type BooksController struct {
	bookService   *services.BookService
	fiscalService *services.FiscalService
	logService    *services.UserLogService
	localization  *localization.Localization
}

func (bc *BooksController) Initialize(router *echo.Group, db *gorm.DB) {
	bc.bookService = services.NewBookService(db)
	bc.logService = services.NewUserLogService(db)
	bc.localization = localization.NewLocalization()
	bc.fiscalService = services.NewFiscalService(db)
	router.POST("", bc.create)
	router.GET("", bc.findAll, middlewares.PaginationMiddleware, middlewares.OrderingMiddleware, middlewares.FilteringMiddlerware)
	router.GET("/:id", bc.find)
	router.PUT("/:id", bc.update)
	router.DELETE("/:id", bc.delete)
	router.POST("/search", bc.findAll, middlewares.PaginationMiddleware, middlewares.OrderingMiddleware, middlewares.FilteringMiddlerware)
	router.POST("/close/all", bc.closeFiscalYear)
	router.POST("/close/temps", bc.closeTemporaryAccounts)
	router.POST("/close/permanents", bc.closePermanentAccounts)
	//loc = localization.NewLocalization()
}

// @Summary create new book
// @Tags Book
// @Accept json
// @Produce json
// @Param X-TenantID header int true "X-TenantID"
// @Param Book body Book true "Account"
// @Success 200 {object} Book
// @Router /books [post]
// @Security OAuth2Password
func (bc *BooksController) create(c echo.Context) error {
	book := models.Book{}
	validator := validators.BookValidator{}
	tenantId, tIdErr := utils.ConvertInterfaceToInt(c.Get(tenantIdHeader))

	if err := c.Bind(&book); err != nil || (tIdErr != nil) {
		utils.Log("error", err)
		return c.JSON(
			http.StatusBadRequest,
			commons.ApiResponse{
				Message:      bc.localization.LoadMessage(c, localization.BadRequest),
				ResponseCode: commons.RESP_CODE_UNKNOWN_ERROR,
			})
	}

	book.TenantId = tenantId

	isValid, messages := validator.ValidateBook(&book)
	if !isValid {
		return response.NewBadRequestForValidation(c, messages)
	}

	if book.StartDate.After(book.EndDate) {
		return response.NewBadRequestWithMessage(c, localization.StartDateBiggerThanEndDate, true)
	}

	result, err := bc.bookService.Create(book, tenantId)

	if result != nil && result.ID != 0 && err == nil {
		go bc.logService.CreateLog(int(tenantId), c.Get(authenticatedUser), actionTypes.CREATE, "created book.", result)
		return c.JSON(
			http.StatusCreated,
			commons.ApiResponse{
				Message:      bc.localization.LoadMessage(c, localization.SuccessCreated),
				ResponseCode: commons.RESP_CODE_OK,
				Data:         result,
			})

	} else {
		msg := localization.GetLocalizedDatabaseError(c, err, "books_")
		return c.JSON(
			http.StatusBadRequest,
			commons.ApiResponse{
				Message:      bc.localization.LoadMessage(c, localization.BadRequest),
				ResponseCode: commons.RESP_CODE_UNKNOWN_ERROR,
				Data:         msg,
			})
	}
}

// @Summary find book by id
// @Tags Book
// @Accept json
// @Produce json
// @Param X-TenantID header int true "X-TenantID"
// @Param Id path int true "id"
// @Success 200 {object} Book
// @Router /books/{id} [get]
// @Security OAuth2Password
func (bc *BooksController) find(c echo.Context) error {
	id, err := utils.ConvertStringToInt(c.Param("id"))

	tenantId, tIdErr := utils.ConvertInterfaceToInt(c.Get(tenantIdHeader))

	if err != nil || (tIdErr != nil) {

		return c.JSON(
			http.StatusBadRequest,
			commons.ApiResponse{
				Data:         nil,
				Message:      bc.localization.LoadMessage(c, localization.BadRequest),
				ResponseCode: commons.RESP_CODE_UNKNOWN_ERROR,
			})
	}
	book := bc.bookService.FindById(uint64(id), tenantId)
	if book.ID != uint64(id) {
		return c.JSON(
			http.StatusNotFound,
			commons.ApiResponse{
				Data:         nil,
				Message:      bc.localization.LoadMessage(c, localization.NotFound),
				ResponseCode: commons.RESP_CODE_NOTFOUND,
			})
	}
	return c.JSON(
		http.StatusOK,
		commons.ApiResponse{
			Data:         book,
			Message:      bc.localization.LoadMessage(c, localization.ObjectFound),
			ResponseCode: commons.RESP_CODE_OK,
		})
}

// @Summary update book
// @Tags Book
// @Accept json
// @Produce json
// @Param X-TenantID header int true "X-TenantID"
// @Param Id path int true "Id"
// @Param Book body Book true "Book"
// @Success 200 {object} Book
// @Router /books/{id} [put]
// @Security OAuth2Password
func (bc *BooksController) update(c echo.Context) error {
	id, err := utils.ConvertStringToInt(c.Param("id"))
	tId := fmt.Sprintf("%d", c.Get(tenantIdHeader))
	tenantId, tIdErr := utils.ConvertStringToInt(tId)

	validator := validators.BookValidator{}

	if err != nil || (tIdErr != nil) {
		return c.JSON(http.StatusBadRequest, commons.ApiResponse{Data: nil,
			Message: bc.localization.LoadMessage(c, localization.BadRequest)})
	}
	book := bc.bookService.FindById(uint64(id), tenantId)
	if book.ID == 0 {
		return c.JSON(http.StatusNotFound, commons.ApiResponse{
			Message: bc.localization.LoadMessage(c, localization.NotFound),
		})
	}
	if err = c.Bind(book); err != nil {
		utils.Log("error", err.Error())
		return c.JSON(http.StatusBadRequest, commons.ApiResponse{
			Message: bc.localization.LoadMessage(c, localization.BadRequest),
		})
	}

	isValid, messages := validator.ValidateBook(book)
	if !isValid {
		return response.NewBadRequestForValidation(c, messages)
	}

	result, err := bc.bookService.Update(book, tenantId)
	if result != nil && result.ID != 0 && err == nil {
		go bc.logService.CreateLog(int(tenantId), c.Get(authenticatedUser), actionTypes.UPDATE, "updated book .", result)
		return response.NewSuccessResponseForUpdate(c, result)
	}
	msg := localization.GetLocalizedDatabaseError(c, err, "books_")

	return c.JSON(http.StatusBadRequest, commons.ApiResponse{
		Message: bc.localization.LoadMessage(c, localization.BadRequest),
		Data:    msg,
	})
}

// @Summary delete book
// @Tags Book
// @Accept json
// @Produce json
// @Param X-TenantID header int true "X-TenantID"
// @Param Id path int true "Id"
// @Success 200 {object} Book
// @Router /books/{id} [delete]
// @Security OAuth2Password
func (bc *BooksController) delete(c echo.Context) error {
	id, err := utils.ConvertStringToInt(c.Param("id"))

	tenantId, tError := utils.ConvertInterfaceToInt(c.Get(tenantIdHeader))
	if err != nil || (tError != nil) {
		return c.JSON(http.StatusBadRequest, commons.ApiResponse{Data: nil,
			Message: bc.localization.LoadMessage(c, localization.BadRequest)})
	}
	book := bc.bookService.DeleteById(uint(id), int(tenantId))
	if book == 1 {
		go bc.logService.CreateLog(int(tenantId), c.Get(authenticatedUser), actionTypes.DELETE, "deleted book .", book)
		return c.JSON(http.StatusOK, commons.ApiResponse{Data: book, Message: bc.localization.LoadMessage(c, localization.SuccessDeleted)})
	}
	return c.JSON(http.StatusNotFound, commons.ApiResponse{Message: bc.localization.LoadMessage(c, localization.NotFound)})
}

// @Summary get all books
// @Tags Book
// @Accept json
// @Produce json
// @Param X-TenantID header int true "X-TenantID"
// @Param page query int false "page"
// @Param perPage query int false "perPage"
// @Param orderBy query string false "orderBy"
// @Param filters query string false "filters"
// @Success 200 {array} Book
// @Router /books [get]
// @Security OAuth2Password
func (bc *BooksController) findAll(c echo.Context) error {

	tenantId, err := utils.ConvertInterfaceToInt(c.Get(tenantIdHeader))
	if err != nil {
		return c.JSON(http.StatusBadRequest, commons.ApiResponse{Data: nil,
			Message: bc.localization.LoadMessage(c, localization.BadRequest)})
	}
	orderBy := c.Get("orderBy").(*commons.Ordering)
	filtering := c.Get("filters").(*[]commons.Filtering)

	result := bc.bookService.FindAll(
		int(tenantId),
		c.Get("page").(uint),
		c.Get("perPage").(uint),
		orderBy,
		filtering)
	data := result.Data.(*[]*models.Book)
	message := ""

	if len(*data) == 0 {
		message = bc.localization.LoadMessage(c, localization.ObjectListIsEmpty)
	} else {
		message = bc.localization.LoadMessage(c, localization.ObjectFound)
	}
	return c.JSON(http.StatusOK, commons.ApiResponse{
		Data:         result.Data,
		Pagination:   result.Pagination,
		OrderBy:      result.OrderBy,
		Filters:      result.Filters,
		ResponseCode: commons.RESP_CODE_OK,
		Message:      message})
}

func (bc *BooksController) closePermanentAccounts(c echo.Context) error {
	tenantId, err := utils.ConvertInterfaceToInt(c.Get(tenantIdHeader))
	if err != nil {
		return c.JSON(http.StatusBadRequest, commons.ApiResponse{Data: nil,
			Message: bc.localization.LoadMessage(c, localization.BadRequest)})
	}
	var model dtos.EndingOperationDto
	if err = c.Bind(&model); err != nil {
		utils.Log("error", err.Error())
		return c.JSON(http.StatusBadRequest, commons.ApiResponse{
			Message: bc.localization.LoadMessage(c, localization.BadRequest),
		})
	}
	model.TenantId = uint64(tenantId)

	book := bc.bookService.FindById(model.BookId, int64(model.TenantId))
	if book == nil {
		err = errors.New(error_messages.BookNotFound)
		return err
	}

	if book.ID == 0 {
		err = errors.New(error_messages.BookNotFound)
		return err

	}

	err = bc.fiscalService.CloseBalanceSheetAccounts(model, nil, nil)
	if err != nil {
		return c.JSON(http.StatusBadRequest, commons.ApiResponse{
			Message: bc.localization.LoadMessage(c, err.Error()),
		})
	}

	return c.JSON(http.StatusOK, commons.ApiResponse{
		Message: bc.localization.LoadMessage(c, localization.OK),
	})
}

func (bc *BooksController) closeTemporaryAccounts(c echo.Context) error {
	tenantId, err := utils.ConvertInterfaceToInt(c.Get(tenantIdHeader))
	if err != nil {
		return c.JSON(http.StatusBadRequest, commons.ApiResponse{Data: nil,
			Message: bc.localization.LoadMessage(c, localization.BadRequest)})
	}
	var model dtos.EndingOperationDto
	if err = c.Bind(&model); err != nil {
		utils.Log("error", err.Error())
		return c.JSON(http.StatusBadRequest, commons.ApiResponse{
			Message: bc.localization.LoadMessage(c, localization.BadRequest),
		})
	}
	model.TenantId = uint64(tenantId)

	book := bc.bookService.FindById(model.BookId, int64(model.TenantId))
	if book == nil {
		err = errors.New(error_messages.BookNotFound)
		return err
	}

	if book.ID == 0 {
		err = errors.New(error_messages.BookNotFound)
		return err

	}

	err = bc.fiscalService.CloseTemporaryAccounts(model, nil, nil)
	if err != nil {
		return c.JSON(http.StatusBadRequest, commons.ApiResponse{
			Message: bc.localization.LoadMessage(c, err.Error()),
		})
	}

	return c.JSON(http.StatusOK, commons.ApiResponse{
		Message: bc.localization.LoadMessage(c, localization.OK),
	})
}

func (bc *BooksController) closeFiscalYear(c echo.Context) error {
	tenantId, err := utils.ConvertInterfaceToInt(c.Get(tenantIdHeader))
	if err != nil {
		return c.JSON(http.StatusBadRequest, commons.ApiResponse{Data: nil,
			Message: bc.localization.LoadMessage(c, localization.BadRequest)})
	}
	var model dtos.EndingOperationDto
	if err = c.Bind(&model); err != nil {
		utils.Log("error", err.Error())
		return c.JSON(http.StatusBadRequest, commons.ApiResponse{
			Message: bc.localization.LoadMessage(c, localization.BadRequest),
		})
	}
	model.TenantId = uint64(tenantId)

	book := bc.bookService.FindById(model.BookId, int64(model.TenantId))
	if book == nil {
		err = errors.New(error_messages.BookNotFound)
		return err
	}

	if book.ID == 0 {
		err = errors.New(error_messages.BookNotFound)
		return err

	}

	err = bc.fiscalService.CloseFiscalYear(model)
	if err != nil {
		return c.JSON(http.StatusBadRequest, commons.ApiResponse{
			Message: bc.localization.LoadMessage(c, err.Error()),
		})
	}

	return c.JSON(http.StatusOK, commons.ApiResponse{
		Message: bc.localization.LoadMessage(c, localization.OK),
	})
}
