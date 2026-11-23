package middlewares

import (
	"crypto/subtle"
	"github.com/labstack/echo/v4"
	"goledger/utils"
)

func BasicAuthValidator(username, password string, c echo.Context) (bool, error) {
	user := utils.GetEnvProperty("ADMIN_USERNAME", nil)
	pass := utils.GetEnvProperty("ADMIN_PASSWORD", nil)
	// Be careful to use constant time comparison to prevent timing attacks
	if subtle.ConstantTimeCompare([]byte(username), []byte(user)) == 1 &&
		subtle.ConstantTimeCompare([]byte(password), []byte(pass)) == 1 {
		return true, nil
	}
	return false, nil
}
