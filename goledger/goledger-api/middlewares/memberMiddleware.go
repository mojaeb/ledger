package middlewares

import (
	"fmt"
	"github.com/labstack/echo/v4"
	"goledger/commons"
	"goledger/goledger-api/localization"
	"goledger/goledger-core/services"
	"goledger/utils"
	"gorm.io/gorm"
	"net/http"
)

func MemberMiddleware(db *gorm.DB) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(context echo.Context) error {
			fmt.Println(context.Path())
			service := services.NewMemberService(db)
			loc := localization.NewLocalization()
			username := fmt.Sprintf("%s", context.Get(usernameStr))

			tenantStr := context.Get(tenantIdHeader)
			var tenantID int64
			tenantID, _ = utils.ConvertInterfaceToInt(tenantStr)

			member, err := service.FindByUsernameInTenant(username, uint64(tenantID))
			if err != nil {
				return context.JSON(
					http.StatusInternalServerError,
					&commons.ApiResponse{
						Message:      loc.LoadMessage(context, err.Error()),
						ResponseCode: commons.RESP_CODE_UNKNOWN_ERROR,
					})
			}
			if member == nil || member.Username != username {
				return context.JSON(
					http.StatusForbidden,
					&commons.ApiResponse{
						Message:      loc.LoadMessage(context, commons.ResponseText(commons.RESP_TENANT_ACCESS_DENIED)),
						ResponseCode: commons.RESP_TENANT_ACCESS_DENIED,
					})
			} else {

				context.Set("member", member)
				context.Set("role", member.Role)
				context.Set("username", member.Username)
				context.Set("authenticatedUser", member.Username)
			}

			return next(context)
		}
	}
}
