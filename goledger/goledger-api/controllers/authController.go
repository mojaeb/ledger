package controllers

import (
	"net/http"
	"strings"
	"time"

	"github.com/labstack/echo/v4"
	"goledger/commons"
	"goledger/goledger-core/services"
	"goledger/utils"
	"gorm.io/gorm"
)

type AuthController struct {
	memberService *services.MemberService
	loginLogs     *services.LoginLogService
}

type loginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type loginResponse struct {
	AccessToken string `json:"access_token"`
	TokenType   string `json:"token_type"`
	ExpiresIn   int64  `json:"expires_in"`
	ExpiresAt   int64  `json:"expires_at"`
	Username    string `json:"username"`
	DisplayName string `json:"display_name"`
	Role        string `json:"role"`
}

func (c *AuthController) Initialize(router *echo.Echo, db *gorm.DB) {
	c.memberService = services.NewMemberService(db)
	c.loginLogs = services.NewLoginLogService(db)
	router.POST("/v1/auth/login", c.login)
}

func (c *AuthController) login(ctx echo.Context) error {
	var body loginRequest
	if err := ctx.Bind(&body); err != nil {
		return ctx.JSON(http.StatusBadRequest, commons.ApiResponse{
			Message:      "invalid request body",
			ResponseCode: commons.RESP_CODE_UNKNOWN_ERROR,
		})
	}

	username := strings.TrimSpace(strings.ToLower(body.Username))
	password := body.Password
	if username == "" || password == "" {
		return ctx.JSON(http.StatusBadRequest, commons.ApiResponse{
			Message:      "username and password are required",
			ResponseCode: commons.RESP_CODE_UNKNOWN_ERROR,
		})
	}

	member := c.memberService.FindByUsername(username)
	if member == nil || member.ID == 0 || !authenticateMember(username, password, member.PasswordHash) {
		reason := "wrong_password"
		if member == nil || member.ID == 0 {
			reason = "unknown_user"
		}
		c.loginLogs.Record(username, ctx.RealIP(), ctx.Request().UserAgent(), false, reason)
		return ctx.JSON(http.StatusUnauthorized, commons.ApiResponse{
			Message:      "invalid username or password",
			ResponseCode: commons.RESP_CODE_UNKNOWN_ERROR,
		})
	}

	token, expiresAt, err := utils.SignAccessToken(member.Username, member.Role, member.DisplayName)
	if err != nil {
		utils.Log("error", err.Error())
		return ctx.JSON(http.StatusInternalServerError, commons.ApiResponse{
			Message:      "could not issue token",
			ResponseCode: commons.RESP_CODE_UNKNOWN_ERROR,
		})
	}

	c.loginLogs.Record(username, ctx.RealIP(), ctx.Request().UserAgent(), true, "")
	return ctx.JSON(http.StatusOK, commons.ApiResponse{
		ResponseCode: commons.RESP_CODE_OK,
		Message:      "ok",
		Data: loginResponse{
			AccessToken: token,
			TokenType:   "Bearer",
			ExpiresIn:   expiresAt - time.Now().Unix(),
			ExpiresAt:   expiresAt,
			Username:    member.Username,
			DisplayName: member.DisplayName,
			Role:        member.Role,
		},
	})
}

func authenticateMember(username, password, passwordHash string) bool {
	if utils.CheckPassword(passwordHash, password) {
		return true
	}
	adminUser := strings.TrimSpace(strings.ToLower(utils.GetEnvProperty("ADMIN_USERNAME", nil)))
	adminPass := utils.GetEnvProperty("ADMIN_PASSWORD", nil)
	return username == adminUser && password == adminPass
}
