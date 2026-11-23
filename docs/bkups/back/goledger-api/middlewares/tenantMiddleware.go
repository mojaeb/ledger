package middlewares

import (
	"github.com/labstack/echo/v4"
	"goledger/goledger-api/response"
	"goledger/goledger-core/error_messages"
	"goledger/goledger-core/services"
	"gorm.io/gorm"
	"net/http"
	"time"
)

const (
	tenantHeader = "X-TenantID"
)

// read tenant id from request header and add to echo context to use in all routes .
func TenantMiddleWare(db *gorm.DB) echo.MiddlewareFunc {

	return func(next echo.HandlerFunc) echo.HandlerFunc {

		return func(context echo.Context) error {

			// check if user sends tenant id in http request's header
			if len(context.Request().Header.Get(tenantHeader)) > 0 {
				tenantId := context.Request().Header.Get("X-TenantID")
				//tenantId, err := strconv.ParseInt(context.Request().Header.Get("X-TenantID"), 10, 64)
				//if err == nil {
				//		// set tenant id to context
				//		context.Set("tenantId", tenantId)
				//	} else {
				//		e := fmt.Sprintf("error in tenant middleware %s", err.Error())
				//		utils.Log("error", e)
				//		return echo.NewHTTPError(http.StatusBadRequest, response.GetLocalizedMessages(context, http.StatusBadRequest, "TenantIDError"))

				//	}
				tenantService := services.NewTenantService(db)

				tenant := tenantService.FindByHash(tenantId)

				if tenant == nil || tenant.ID == 0 {
					return echo.NewHTTPError(http.StatusNotFound, response.GetLocalizedMessages(context, http.StatusNotFound, "TenantNotFound"))
				} else {
					settingService := services.NewSettingService(db)
					setting, err := settingService.FindByTenantId(uint(tenant.TenantId))
					if err != nil {
						return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
					}
					if setting == nil {
						return echo.NewHTTPError(http.StatusBadRequest, response.GetLocalizedMessages(context, http.StatusBadRequest, error_messages.SettingsIsNull))
					} else {
						if setting.ExpireDate != nil && setting.ExpireDate.Before(time.Now()) {
							return echo.NewHTTPError(http.StatusNotAcceptable, response.GetLocalizedMessages(context, http.StatusNotAcceptable, error_messages.TenantExpired))
						}
					}
					context.Set("tenantId", tenant.TenantId)
				}

			} else {
				return echo.NewHTTPError(http.StatusBadRequest, response.GetLocalizedMessages(context, http.StatusBadRequest, "9000"))
			}
			return next(context)
		}
	}
}
