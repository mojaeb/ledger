package middlewares

import (
	"encoding/json"
	"fmt"
	"github.com/labstack/echo/v4"
	"goledger/config"
	"goledger/goledger-api/response"
	"goledger/goledger-core/models"
	"goledger/goledger-core/services"
	"goledger/utils"
	"gorm.io/gorm"
	"net/http"
	"time"
)

const (
	tenantIdHeader = "tenantId"
)

// ResolveBook returns the book from middleware context, or loads it by explicit bookId.
func ResolveBook(context echo.Context, db *gorm.DB, tenantId int64, bookId uint64) (*models.Book, error) {
	if book := context.Get("book"); book != nil {
		if resolved, ok := book.(*models.Book); ok && resolved.ID != 0 {
			return resolved, nil
		}
	}

	if bookId == 0 {
		return nil, fmt.Errorf("book not found")
	}

	bookService := services.NewBookService(db)
	found := bookService.FindById(bookId, tenantId)
	if found == nil || found.ID == 0 {
		return nil, fmt.Errorf("book not found")
	}

	return found, nil
}

func BookMiddleware(db *gorm.DB) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(context echo.Context) error {

			bookService := services.NewBookService(db)

			bookIdStr := context.QueryParam("bookId")
			if bookIdStr == "" {
				bookIdStr = context.QueryParam("book_id")
			}
			tenantIdStr := fmt.Sprintf("%d", context.Get(tenantIdHeader))
			tenantId, tenantIdParseError := utils.ConvertStringToInt(tenantIdStr)
			booksTbl := utils.GetTableSchema(tenantId, tables.Books)
			if bookIdStr != "" {
				bookId, err := utils.ConvertStringToInt(bookIdStr)
				if err != nil || tenantIdParseError != nil {
					return echo.NewHTTPError(http.StatusBadRequest, response.NewBadRequest(context))
				}

				if bookId != 0 {
					book := bookService.FindById(uint64(bookId), tenantId)
					if book.ID == 0 {
						return echo.NewHTTPError(http.StatusNotFound,
							response.NewNotFoundErrorWithMessage(context, "BookNotFound", true))
					}
					context.Set("book", book)

					return next(context)
				}

			} else {

				var books []models.Book
				datetime := time.Now()
				//var request request

				if context.QueryParam("datetime") != "" {
					t, err := time.Parse(config.DateTimeFormat, context.QueryParam("datetime"))
					if err != nil {
						datetime = time.Now()
					} else {
						datetime = t
					}
				}
				// find book with given tenant id and datetime between given datetime or now datetime
				bookService.DB.Table(booksTbl).Where("start_date::date  <=  ? AND  end_date::date   >=  ?",
					datetime, datetime).Find(&books)
				if len(books) > 0 {
					bookJson, _ := json.Marshal(books[0])
					book := models.Book{}
					json.Unmarshal(bookJson, &book)
					fmt.Println(book)
					context.Set("book", &book)
				}

			}

			return next(context)

		}
	}
}

type request struct {
	Datetime string `json:"datetime"`
}
