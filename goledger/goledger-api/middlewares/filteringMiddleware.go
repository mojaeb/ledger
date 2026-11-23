package middlewares

import (
	"github.com/labstack/echo/v4"
	"goledger/commons"
	"goledger/utils"
	"strings"
)

type filteringDTO struct {
	Filters []commons.Filtering `json:"filters"`
}

func FilteringMiddlerware(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {

		ignoreParameters := []string{"perPage", "page", "sort", "orderBy", "output"}
		var filteringArray []commons.Filtering
		filteringArray = make([]commons.Filtering, 0)

		switch strings.ToLower(c.Request().Method) {
		case "get":
			for key, value := range c.QueryParams() {
				if key == "bookId" || key == "BookID" || key == "bookid" || key == "BookId" {
					key = "book_id"
				}
				ignore := utils.StringExists(ignoreParameters, key) || strings.HasPrefix(key, "custom_")
				if ignore == true {
					continue
				} else {
					filter := commons.Filtering{
						FieldName: key,
						Operator:  "eq",
						Value:     value[0],
					}

					filteringArray = append(filteringArray, filter)
				}
			}
			break
		case "post":
			filtering := &filteringDTO{}
			if err := c.Bind(filtering); err != nil {
				return err
			}
			bookId := c.QueryParam("book_id")
			if bookId == "" {
				bookId = c.QueryParam("bookId")
			}
			if bookId == "" {
				bookId = c.QueryParam("BookId")
			}
			if bookId == "" {
				bookId = c.QueryParam("BookID")
			}
			if bookId == "" {
				bookId = c.QueryParam("bookid")
			}
			if strings.Trim(bookId, " ") != "" {
				filter := commons.Filtering{
					FieldName: "book_id",
					Operator:  "eq",
					Value:     bookId,
				}
				filteringArray = append(filteringArray, filter)
			}
			for _, filter := range filtering.Filters {
				ignore := utils.StringExists(ignoreParameters, filter.FieldName) || strings.HasPrefix(filter.FieldName, "custom_")
				if ignore != true {
					filteringArray = append(filteringArray, filter)
				}
			}

			break
		default:
			break
		}

		//book := c.Get("book").(*models.Book)
		//if book != nil && book.ID > 0  {
		//	filter := commons.Filtering{
		//		FieldName: "book_id",
		//		Operator: "eq",
		//		Value: book.ID,
		//	}
		//	filteringArray = append(filteringArray, filter)
		//}
		c.Set("filters", &filteringArray)
		return next(c)
	}
}
