package middlewares

import (
	"fmt"
	"github.com/labstack/echo/v4"
	"goledger/commons"
	"goledger/goledger-api/globals"
	"goledger/goledger-api/localization"
	"goledger/goledger-core/error_messages"
	"goledger/utils"
	"net/http"
	"strings"
)

func PolicyMiddleware(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		user := c.Get("username")
		//role := c.Get("role")
		tenantId := fmt.Sprintf("%d", c.Get("tenantId"))
		method := strings.ToLower(c.Request().Method)
		path := strings.ToLower(c.Request().URL.Path)
		result := false
		var err error

		for _, permission := range commons.TrustedPermissions {
			if path == permission[0] && (method == permission[1] || permission[1] == "*") {
				result = true
				break
			}
		}
		if !result {
			result, err = globals.CasbinEnforcer.Enforce(user, tenantId, path, method)
			if err != nil {
				utils.Log("error", err.Error())
				return echo.ErrInternalServerError
			}
		}

		if result {
			return next(c)
		} else {
			loc := localization.NewLocalization()
			return c.JSON(
				http.StatusForbidden,
				&commons.ApiResponse{
					Data:    nil,
					Message: loc.LoadMessage(c, error_messages.Forbidden),
				})
		}
	}
}
