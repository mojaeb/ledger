package middlewares

import (
	"fmt"
	"strings"

	"github.com/dgrijalva/jwt-go"
	"github.com/labstack/echo/v4"
	"goledger/utils"
)

func JWTMiddleware(next echo.HandlerFunc) echo.HandlerFunc {
	return func(context echo.Context) error {
		ignoreAuth := strings.ToLower(utils.GetEnvProperty("IGNORE_AUTH", nil))
		if ignoreAuth == "true" {
			return next(context)
		}

		headerAuthorization := context.Request().Header.Get("Authorization")
		if !strings.HasPrefix(strings.ToLower(headerAuthorization), "bearer ") {
			return echo.NewHTTPError(401, map[string]string{"Message": "No Token Provided"})
		}
		tokenString := strings.TrimSpace(headerAuthorization[7:])
		if tokenString == "" {
			return echo.NewHTTPError(401, map[string]string{"Message": "No Token Provided"})
		}

		token, err := jwt.Parse(tokenString, utils.LocalJWTKey)
		if err != nil || token == nil || !token.Valid {
			return echo.NewHTTPError(401, map[string]string{"Message": "InValid Token"})
		}

		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			return echo.NewHTTPError(401, map[string]string{"Message": "InValid Token"})
		}

		iss := utils.JWTIssuer()
		if !claims.VerifyIssuer(iss, true) {
			return echo.NewHTTPError(401, map[string]string{"Message": " Invalid issuer"})
		}

		context.Set("token", token)

		usernameClaims := claims["name"]
		if usernameClaims == nil {
			usernameClaims = claims["preferred_username"]
		}
		if usernameClaims == nil {
			usernameClaims = claims["sub"]
		}
		username := strings.Trim(strings.ToLower(fmt.Sprintf("%s", usernameClaims)), " ")
		context.Set(usernameStr, username)

		return next(context)
	}
}
