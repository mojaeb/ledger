package middlewares

import (
	"errors"
	"fmt"
	"goledger/utils"
	"net/url"
	"path"
	"strings"
	"time"

	"github.com/dgrijalva/jwt-go"
	"github.com/labstack/echo/v4"
	"github.com/lestrrat-go/jwx/jwk"
)

// var pubKeyCache *interface{}
var refreshKeySignal chan string
var keys map[string]interface{}

func init() {
	refreshKeySignal = make(chan string, 100)
	keys = make(map[string]interface{})
	go func() {
		for {
			select {
			case key := <-refreshKeySignal:
				delete(keys, key)
			default:
				time.Sleep(1 * time.Second)
			}

		}
	}()
}

func JWTMiddleware(next echo.HandlerFunc) echo.HandlerFunc {
	return func(context echo.Context) error {
		ignoreAuth := utils.GetEnvProperty("IGNORE_AUTH", nil)
		if ignoreAuth == "true" {
			return next(context)
		} else {
			iss := utils.GetEnvProperty("IDENTITY_SERVER", nil)
			headerAuthorization := context.Request().Header.Get("Authorization")
			parts := strings.Fields(headerAuthorization)

			if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
				return echo.NewHTTPError(401, map[string]string{"Message": "No Token Provided"})
			}

			issuer := iss + "/"
			requireIssuer := false
			token, err := jwt.Parse(parts[1], func(token *jwt.Token) (interface{}, error) {
				if _, local := token.Method.(*jwt.SigningMethodHMAC); local {
					if token.Method != jwt.SigningMethodHS256 || utils.GetEnvProperty("JWT_SIGN_KEY", nil) == "" {
						return nil, errors.New("local JWT signing is not configured for this method")
					}
					issuer = utils.JWTIssuer()
					requireIssuer = true
					return utils.LocalJWTKey(token)
				}
				return getKey(token)
			})
			if err != nil || !token.Valid {
				return echo.NewHTTPError(401, map[string]string{"Message": "InValid Token"})
			}
			checkIss := token.Claims.(jwt.MapClaims).VerifyIssuer(issuer, requireIssuer)
			if !checkIss {
				return echo.NewHTTPError(401, map[string]string{"Message": " Invalid issuer"})
			}
			context.Set("token", token)

			if token == nil {
				return echo.NewHTTPError(401, map[string]string{"Message": "No Token Provided"})
			}

			if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {

				fmt.Println(claims["preferred_username"], claims["role"], claims["name"])
				usernameClaims := claims["name"]
				username := fmt.Sprintf("%s", usernameClaims)
				username = strings.Trim(strings.ToLower(username), " ")
				context.Set(usernameStr, username)
			}

			return next(context)
		}
	}
}

// func getLocalKey(token *jwt.Token) (interface{}, error) {
// 	keyBase64 := utils.GetEnvProperty("JWT_SIGN_KEY", nil)
// 	data, err := base64.StdEncoding.DecodeString(keyBase64)
// 	if err != nil {
// 		fmt.Println("error:", err)
// 		return nil, err
// 	}
// 	return data, nil
// }

func getKey(token *jwt.Token) (interface{}, error) {

	keyID, ok := token.Header["kid"].(string)
	if !ok {
		err := errors.New("expecting JWT header to have string kid")
		utils.Log("error", err.Error())
		return nil, err
	}
	if keys[keyID] != nil {
		fmt.Printf("read from cache: [%s]:%+v", keyID, keys[keyID])
		return keys[keyID], nil
	}
	iss := utils.GetEnvProperty("IDENTITY_SERVER", nil)

	u, err := url.Parse(iss)
	if err != nil {
		err = errors.New("error in parsing identity server iss")
		return nil, err
	}
	u.Path = path.Join(u.Path, ".well-known")
	//u.Path = path.Join(u.Path, "openid-configuration")
	u.Path = path.Join(u.Path, "jwks")
	jwksURL := u.String()
	//jwksURL := fmt.Sprintf("%s/.well-known/openid-configuration/jwks", iss)
	set, err := jwk.FetchHTTP(jwksURL)
	if err != nil {
		utils.Log("error", err.Error())
		return nil, err
	}

	var pk interface{}
	if key := set.LookupKeyID(keyID); len(key) == 1 {

		if err := key[0].Raw(&pk); err != nil {
			//log.Printf("failed to create public key: %s", err)
			utils.Log("error", err)
			return nil, err
		}
		fmt.Printf("new key: [%s]:%+v", keyID, pk)
		keys[keyID] = pk
		go func() {
			time.Sleep(1 * time.Hour)
			refreshKeySignal <- keyID
		}()
		return pk, nil

		//
		//pk, err := key[0].Materialize()
		//if err != nil {
		//	utils.Log("error", err.Error())
		//	return nil, err
		//} else {
		//	utils.Log("info", pk)
		//	pubKeyCache = &pk
		//	return pk, nil
		//}
	}

	return nil, fmt.Errorf("unable to find key %q", keyID)
}
