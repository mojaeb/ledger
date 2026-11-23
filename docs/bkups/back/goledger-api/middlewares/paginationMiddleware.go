package middlewares

import (
	"github.com/labstack/echo/v4"
	"goledger/commons"
	"goledger/utils"
)

func PaginationMiddleware(next echo.HandlerFunc) echo.HandlerFunc {
	return func(context echo.Context) error {
		page := uint(1)
		tmpPage, err := utils.ConvertStringToInt(context.QueryParam("page"))
		if err == nil {
			page = uint(tmpPage)
		}
		perPage := uint(commons.PaginationDefaultPageSize)
		perPageTmp, err := utils.ConvertStringToInt(context.QueryParam("perPage"))
		if err == nil {
			perPage = uint(perPageTmp)
		}
		context.Set("page", page)
		context.Set("perPage", perPage)
		return next(context)
	}
}
