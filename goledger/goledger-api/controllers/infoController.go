package controllers

import (
	"context"
	"net/http"
	"time"

	"github.com/labstack/echo/v4"
	"goledger/commons"
	"gorm.io/gorm"
)

type InfoController struct {
	db *gorm.DB
}

func (ic *InfoController) Initialize(router *echo.Echo, db *gorm.DB) {
	ic.db = db

	router.Any("/", ic.info)
	router.GET("/health", ic.health)
	router.GET("/ready", ic.ready)
	router.GET("/version", ic.version)
}

// @Summary Check API liveness
// @Tags System
// @Produce json
// @Success 200 {object} map[string]string
// @Router /health [get]
// health is a liveness endpoint and deliberately does not probe dependencies.
func (*InfoController) health(c echo.Context) error {
	return c.JSON(http.StatusOK, map[string]string{"status": "ok"})
}

// @Summary Check API readiness and database connectivity
// @Tags System
// @Produce json
// @Success 200 {object} map[string]string
// @Failure 503 {object} map[string]string
// @Router /ready [get]
func (ic *InfoController) ready(c echo.Context) error {
	if ic.db == nil {
		return c.JSON(http.StatusServiceUnavailable, map[string]string{"status": "not_ready"})
	}
	sqlDB, err := ic.db.DB()
	if err != nil {
		return c.JSON(http.StatusServiceUnavailable, map[string]string{"status": "not_ready"})
	}
	ctx, cancel := context.WithTimeout(c.Request().Context(), 2*time.Second)
	defer cancel()
	if err := sqlDB.PingContext(ctx); err != nil {
		return c.JSON(http.StatusServiceUnavailable, map[string]string{"status": "not_ready"})
	}
	return c.JSON(http.StatusOK, map[string]string{"status": "ready"})
}

// @Summary Get API build version
// @Tags System
// @Produce json
// @Success 200 {object} map[string]string
// @Router /version [get]
func (*InfoController) version(c echo.Context) error {
	return c.JSON(http.StatusOK, map[string]string{
		"version":  commons.GetVersion(),
		"commit":   commons.GetCommit(),
		"built_at": commons.GetBuiltAt(),
		"built_by": commons.GetBuiltBy(),
	})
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
