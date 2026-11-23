package middlewares

import (
	"github.com/labstack/echo/v4"
	"goledger/commons"
	"strings"
)

func OrderingMiddleware(next echo.HandlerFunc) echo.HandlerFunc {
	return func(context echo.Context) error {
		orderingString := context.QueryParam("orderBy")
		ordering := &commons.Ordering{}
		if orderingString != "" {
			arr := strings.Split(orderingString, ":")
			if len(arr) == 2 {

				ordering.FieldName = arr[0]
				ordering.Sort = arr[1]

			}
		}
		context.Set("orderBy", ordering)
		return next(context)
	}
}
