package controllers

import (
	"fmt"
	"github.com/labstack/echo/v4"
	"goledger/commons"
	"goledger/goledger-api/messages"
	"goledger/goledger-core/services"
	"goledger/utils"
	"gorm.io/gorm"
	"net/http"
)

type SeederController struct {
	SeederService *services.SeederService
}

/**
initialize seeder controller .
*/
func (sc *SeederController) Initialize(router *echo.Group, db *gorm.DB) {
	sc.SeederService = services.NewSeederService(db)

	router.POST("", sc.seed)
}

// @Summary SeedFromJsonFiles default data for selected tenant
// @Tags SeedFromJsonFiles
// @Produce json
// @Success 200
// @Param X-TenantID header int true "X-TenantID"
// @Router /seed [post]
// @Security OAuth2Password
func (sc *SeederController) seed(context echo.Context) error {

	id := fmt.Sprintf("%d", context.Get(tenantIdHeader))
	tenantId, err := utils.ConvertStringToInt(id)
	if err == nil {
		err := sc.SeederService.Init(int(tenantId), true)
		if err != nil {
			context.JSON(http.StatusInternalServerError, &commons.ApiResponse{Message: err.Error()})
		}

	}
	return context.JSON(http.StatusOK, &commons.ApiResponse{Message: messages.SuccessCreated})
}
