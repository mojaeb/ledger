package controllers

import (
	"errors"
	"github.com/labstack/echo/v4"
	"goledger/commons"
	"goledger/goledger-api/localization"
	"goledger/goledger-api/middlewares"
	"goledger/goledger-api/response"
	commons2 "goledger/goledger-core/commons"
	"goledger/goledger-core/error_messages"
	"goledger/goledger-core/models"
	"goledger/goledger-core/services"
	"goledger/utils"
	"gorm.io/gorm"
	"net/http"
	"strings"
	"time"
)

type ChequeStatusDTo struct {
	DateTime         *time.Time          `json:"datetime"`
	ExtraAccountCode uint64              `json:"extra_account_code"`
	ExternalCode     string              `json:"external_code,omitempty"`
	ExternalName     string              `json:"external_name,omitempty"`
	ExternalMeta     *commons2.JSONB     `json:"external_meta,omitempty" gorm:"type:jsonb"`
	EntranceType     string              `json:"entrance_type"`
	Status           models.ChequeStatus `json:"status"`
}

type ChequesController struct {
	service      *services.ChequeService
	logService   *services.UserLogService
	localization *localization.Localization
}

/*
* Initialize the Controller
* It will create new instance of AccountService and then
* will create routes for CRUD
 */
func (controller *ChequesController) Initialize(router *echo.Group, db *gorm.DB) {
	controller.service = services.NewChequeService(db)
	controller.logService = services.NewUserLogService(db)

	controller.localization = localization.NewLocalization()

	//router.POST("", controller.create)
	router.GET("", controller.findAll, middlewares.PaginationMiddleware, middlewares.OrderingMiddleware, middlewares.FilteringMiddlerware)
	router.GET("/:id", controller.find)
	router.PUT("/:id", controller.update)
	router.DELETE("/:id", controller.delete)
	router.POST("/search", controller.findAll, middlewares.PaginationMiddleware, middlewares.OrderingMiddleware, middlewares.FilteringMiddlerware)
	router.POST("/change-status/:id", controller.changeStatus)

}

// @Summary find Cheque by id
// @Tags Cheque
// @Cheque
// @Accept json
// @Param X-TenantID header int true "X-TenantID"
// @Param Id path int true "Id"
// @Param output query string false "pdf"
// @Produce json
// @Schema Cheque
// @Success 200 {object} Cheque
// @Router /cheques/{id} [get]
// @Security OAuth2Password
func (controller *ChequesController) find(c echo.Context) error {
	id, err := utils.ConvertStringToInt(c.Param("id"))

	tenantId, tenantIdParseErr := utils.ConvertInterfaceToInt(c.Get(tenantIdHeader))
	if err != nil || (tenantIdParseErr != nil) {
		return c.JSON(
			http.StatusBadRequest,
			commons.ApiResponse{
				Data:         nil,
				Message:      controller.localization.LoadMessage(c, localization.BadRequest),
				ResponseCode: commons.RESP_CODE_UNKNOWN_ERROR,
			})
	}
	model, err := controller.service.FindById(uint64(id), tenantId)
	if model.ID != uint64(id) || err != nil {
		return c.JSON(
			http.StatusNotFound,
			commons.ApiResponse{
				Data:         nil,
				Message:      controller.localization.LoadMessage(c, localization.NotFound),
				ResponseCode: commons.RESP_CODE_NOTFOUND,
			})
	}
	//tenant := services.NewTenantService(controller.service.DB).FindById(uint(tenantId))
	output := c.QueryParam("output")
	if output != "" {
		if output == pdfFile {
			//responseBytes, err := utils.GetJournalDetailsPdfReport(model, *tenant)
			//
			//if err != nil {
			//	return response.NewConflictWithMessage(c, localization.ReportServerError, true, err)
			//}
			//
			//writeContextBinaryHeaders(c, fmt.Sprintf("model-%d", id), pdfFile)
			//c.Response().Write(responseBytes)
			return nil
		}
	}

	return c.JSON(
		http.StatusOK,
		commons.ApiResponse{
			Data:         model,
			Message:      controller.localization.LoadMessage(c, localization.ObjectFound),
			ResponseCode: commons.RESP_CODE_OK,
		})
}

// @Summary update Cheque
// @Tags Cheque
// @Cheque
// @Accept json
// @Param X-TenantID header int true "X-TenantID"
// @Param Id path int true "Id"
// @Param Cheque body Cheque true "Cheque"
// @Produce json
// @Schema Cheque
// @Success 200 {object} Cheque
// @Router /cheques/{id} [put]
// @Security OAuth2Password
func (controller *ChequesController) update(c echo.Context) error {

	id, err := utils.ConvertStringToInt(c.Param("id"))

	tenantId, tenantIdParseErr := utils.ConvertInterfaceToInt(c.Get(tenantIdHeader))
	if err != nil || (tenantIdParseErr != nil) {
		return c.JSON(400, commons.ApiResponse{Data: nil,
			Message: controller.localization.LoadMessage(c, localization.BadRequest)})
	}

	j, _ := controller.service.FindById(uint64(id), tenantId)

	if j == nil || j.ID == 0 {
		return response.NewNotFoundError(c)
	}

	model := models.Cheque{}
	model.CreatedAt = j.CreatedAt
	tenantId, tIdErr := utils.ConvertInterfaceToInt(c.Get(tenantIdHeader))
	if err := c.Bind(&model); err != nil || (tIdErr != nil) {
		utils.Log("error", err)
		return c.JSON(
			http.StatusBadRequest,
			commons.ApiResponse{
				Message:      controller.localization.LoadMessage(c, localization.BadRequest),
				ResponseCode: commons.RESP_CODE_UNKNOWN_ERROR,
			})
	}
	model.TenantId = tenantId

	model.ID = uint64(id)
	result, err := controller.service.Update(&model, tenantId)

	if err != nil {
		return response.NewBadRequestWithDatabaseLocalizeError(c, "journals_", err)
	}

	if result != nil && result.ID != 0 {
		go controller.logService.CreateLog(int(tenantId), c.Get(authenticatedUser), actionTypes.CREATE, "created model .", result)
		return c.JSON(
			http.StatusCreated,
			commons.ApiResponse{
				Message:      controller.localization.LoadMessage(c, localization.SuccessCreated),
				ResponseCode: commons.RESP_CODE_OK,
				Data:         result,
			})

	} else {
		msg := localization.GetLocalizedDatabaseError(c, err, "journals_")
		return c.JSON(
			http.StatusBadRequest,
			commons.ApiResponse{
				Message:      controller.localization.LoadMessage(c, localization.BadRequest),
				ResponseCode: commons.RESP_CODE_UNKNOWN_ERROR,
				Data:         msg,
			})
	}

}

// @Summary delete Cheque
// @Tags Cheque
// @Cheque
// @Accept json
// @Produce json
// @Param X-TenantID header int true "X-TenantID"
// @Param Id path int true "Id"
// @Schema Cheque
// @Success 200 {object} Cheque
// @Router /cheques/{id} [delete]
// @Security OAuth2Password
func (controller *ChequesController) delete(c echo.Context) error {
	id, err := utils.ConvertStringToInt(c.Param("id"))

	tenantId, tenantIdParseErr := utils.ConvertInterfaceToInt(c.Get(tenantIdHeader))
	if err != nil || (tenantIdParseErr != nil) {
		return c.JSON(400, commons.ApiResponse{Data: nil,
			Message: controller.localization.LoadMessage(c, localization.BadRequest)})
	}
	deleted, _ := controller.service.DeleteById(uint(id), tenantId)
	if deleted == 1 {
		go controller.logService.CreateLog(int(tenantId), c.Get(authenticatedUser), actionTypes.DELETE, "delete journal", nil)
		return c.JSON(
			http.StatusOK,
			commons.ApiResponse{Data: deleted, Message: controller.localization.LoadMessage(c, localization.SuccessDeleted)})
	}
	return c.JSON(
		http.StatusNotFound,
		commons.ApiResponse{
			Message: controller.localization.LoadMessage(c, localization.NotFound),
		})
}

// @Summary get all cheques
// @Tags Cheques
// @Cheque
// @Accept json
// @Produce json
// @Schema Cheque
// @Param X-TenantID header int true "X-TenantID"
// @Param page query int false "page"
// @Param perPage query int false "perPage"
// @Param orderBy query string false "orderBy"
// @Param filters query string false "filters"
// @Param output query string false "pdf"
// @Success 200 {array} Cheque
// @Router /cheques [get]
// @Security OAuth2Password
func (controller *ChequesController) findAll(c echo.Context) error {

	tenantId, err := utils.ConvertInterfaceToInt(c.Get(tenantIdHeader))
	if err != nil {
		return c.JSON(400, commons.ApiResponse{Data: nil,
			Message: controller.localization.LoadMessage(c, localization.BadRequest)})
	}

	//tenant := services.NewTenantService(controller.service.DB).FindById(uint(tenantId))
	orderBy := c.Get("orderBy").(*commons.Ordering)
	filtering := c.Get("filters").(*[]commons.Filtering)

	result := controller.service.FindAll(
		int(tenantId),
		c.Get("page").(uint),
		c.Get("perPage").(uint),
		orderBy,
		filtering,
	)

	message := controller.localization.LoadMessage(c, localization.ObjectFound)
	data := result.Data.(*[]models.Cheque)
	if len(*data) == 0 {
		message = controller.localization.LoadMessage(c, localization.ObjectListIsEmpty)
	}

	//output := c.QueryParam("output")
	//
	//if output != "" {
	//
	//}

	return c.JSON(http.StatusOK, commons.ApiResponse{
		Data:         result.Data,
		Pagination:   result.Pagination,
		OrderBy:      result.OrderBy,
		Filters:      result.Filters,
		ResponseCode: commons.RESP_CODE_OK,
		Message:      message})
}

func (controller *ChequesController) changeStatus(c echo.Context) error {
	//model := new(ChequeStatusDTo)
	var model ChequeStatusDTo
	if err := c.Bind(&model); err != nil {
		utils.Log("error", err.Error())
		return c.JSON(
			http.StatusBadRequest,
			commons.ApiResponse{
				Message:      controller.localization.LoadMessage(c, localization.BadRequest),
				ResponseCode: commons.RESP_CODE_UNKNOWN_ERROR,
			})
	}

	tenantId, err := utils.ConvertInterfaceToInt(c.Get(tenantIdHeader))
	if err != nil {
		return c.JSON(400, commons.ApiResponse{Data: nil,
			Message: controller.localization.LoadMessage(c, localization.BadRequest)})
	}

	id, err := utils.ConvertStringToInt(c.Param("id"))
	if err != nil {
		return c.JSON(400, commons.ApiResponse{Data: nil,
			Message: controller.localization.LoadMessage(c, localization.BadRequest)})
	}

	switch model.Status {
	case models.ChequePassed:
		//err = checkExtraAccountCode(c, model, controller, tenantId, err)
		//if err != nil {
		//	return err
		//}
		err = controller.service.PassCheque(uint64(id), model.DateTime, model.ExtraAccountCode, model.EntranceType, tenantId)
		break
	case models.ChequeTransferedToBank:
		err = checkExtraAccountCode(c, model, controller, tenantId, err)
		if err != nil {
			return err
		}
		err = controller.service.PassingProgressCheque(uint64(id), model.DateTime, model.ExtraAccountCode, tenantId)
		break
	case models.ChequeGivenBack:
		err = controller.service.GiveBackCheque(uint64(id), model.DateTime, tenantId)
		break
	case models.ChequeReceived:
		err = controller.service.BackToReceiveStatus(uint64(id), uint64(tenantId))
		break

	}

	if err != nil {
		utils.Log("error", err)
		return c.JSON(400, commons.ApiResponse{
			Data:    nil,
			Message: controller.localization.LoadMessage(c, err.Error()),
		})
	}

	message := controller.localization.LoadMessage(c, localization.SuccessUpdated)
	responseCode := commons.RESP_CODE_OK
	httpStatus := http.StatusOK

	return c.JSON(httpStatus, commons.ApiResponse{
		Data:         nil,
		ResponseCode: int32(responseCode),
		Message:      message})
}

func checkExtraAccountCode(c echo.Context, model ChequeStatusDTo, controller *ChequesController, tenantId int64, err error) error {
	if model.ExtraAccountCode <= 0 {
		model.ExternalCode = strings.Trim(model.ExternalCode, " ")
		model.ExternalName = strings.Trim(model.ExternalName, " ")
		if model.ExternalCode != "" && model.ExternalName != "" {
			extraAccountService := services.NewExtraAccountService(controller.service.DB)

			exAccount, err := extraAccountService.CreateByExternalCode(model.EntranceType,
				model.ExternalCode,
				model.ExternalName,
				model.ExternalMeta,
				uint64(tenantId),
				nil)
			if err != nil {
				utils.Log("error", err.Error())
				return c.JSON(500, commons.ApiResponse{Data: nil,
					Message: controller.localization.LoadMessage(c, err.Error())})
			} else if exAccount == nil {
				err = errors.New(error_messages.ExtraAccountNotFound)
				utils.Log("error", err.Error())

				return c.JSON(400, commons.ApiResponse{Data: nil,
					Message: controller.localization.LoadMessage(c, err.Error())})
			}
			model.ExtraAccountCode = uint64(exAccount.Code)

		} else {
			err = errors.New(error_messages.ExtraAccountNotFound)
			utils.Log("error", err.Error())
			return c.JSON(400, commons.ApiResponse{Data: nil,
				Message: controller.localization.LoadMessage(c, err.Error())})
		}
	}
	return nil
}
