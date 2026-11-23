package controllers

import (
	"github.com/labstack/echo/v4"
	"goledger/commons"
	"net/http"
)

type InfoController struct {
}

func (ic *InfoController) Initialize(router *echo.Echo) {

	router.Any("/", ic.info)
}

func (*InfoController) info(c echo.Context) error {
	return c.JSON(http.StatusOK, &commons.ApiResponse{
		Data: &map[string]string{
			"version":  commons.GetVersion(),
			"commit":   commons.GetCommit(),
			"built_at": commons.GetBuiltAt(),
			"built_by": commons.GetBuiltBy(),
		},
		Message:      "GoLedger API Server is Running",
		ResponseCode: commons.RESP_CODE_OK,
	})
}
