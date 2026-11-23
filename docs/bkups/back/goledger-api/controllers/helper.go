package controllers

import (
	"fmt"
	"github.com/labstack/echo/v4"
	"net/http"
	"time"
)

func writeContextBinaryHeaders(context echo.Context, fName string, format string) {
	fileName := fmt.Sprintf("report-%s-%s.%s", fName, time.Now().Format("2006-01-02"), format)
	context.Response().Header().Set(echo.HeaderContentType, echo.MIMEOctetStream)
	context.Response().Header().Set(echo.HeaderContentDisposition, "attachment; filename="+fileName)
	context.Response().Header().Set("Content-Transfer-Encoding", "binary")
	context.Response().Header().Set("Expires", "0")
	context.Response().WriteHeader(http.StatusOK)
}
