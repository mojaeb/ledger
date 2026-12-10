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
	router.POST("/batch-change-status", controller.batchChangeStatus)
	router.POST("/trust", controller.createTrust)
	router.DELETE("/trust/:id", controller.deleteTrust)
	router.POST("/trust/:id/convert", controller.convertTrust)

}

// @Summary find Cheque by id
// @Tags Cheque
// @Accept json
// @Param X-TenantID header int true "X-TenantID"
// @Param Id path int true "Id"
// @Param output query string false "pdf"
// @Produce json
// @Success 200 {object} models.Cheque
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
// @Accept json
// @Param X-TenantID header int true "X-TenantID"
// @Param Id path int true "Id"
// @Param Cheque body models.Cheque true "Cheque"
// @Produce json
// @Success 200 {object} models.Cheque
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
// @Accept json
// @Produce json
// @Param X-TenantID header int true "X-TenantID"
// @Param Id path int true "Id"
// @Success 200 {object} models.Cheque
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
// @Accept json
// @Produce json
// @Param X-TenantID header int true "X-TenantID"
// @Param page query int false "page"
// @Param perPage query int false "perPage"
// @Param orderBy query string false "orderBy"
// @Param filters query string false "filters"
// @Param output query string false "pdf"
// @Success 200 {array} models.Cheque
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

	if model.Status == models.ChequeTransferedToBank {
		// resolve (or create) the counter account first; a response was already written when it returns true
		if handled := resolveChequeExtraAccount(c, &model, controller, tenantId); handled {
			return nil
		}
	}
	err = controller.service.ChangeStatus(uint64(id), services.ChequeStatusChange{
		Status:           model.Status,
		DateTime:         model.DateTime,
		ExtraAccountCode: model.ExtraAccountCode,
		EntranceType:     model.EntranceType,
	}, tenantId)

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

// resolveChequeExtraAccount makes sure model.ExtraAccountCode is set, creating the external account when only
// its code/name were sent. It returns true when an error response has already been written to the client.
func resolveChequeExtraAccount(c echo.Context, model *ChequeStatusDTo, controller *ChequesController, tenantId int64) bool {
	if model.ExtraAccountCode > 0 {
		return false
	}
	model.ExternalCode = strings.Trim(model.ExternalCode, " ")
	model.ExternalName = strings.Trim(model.ExternalName, " ")
	if model.ExternalCode == "" || model.ExternalName == "" {
		err := errors.New(error_messages.ExtraAccountNotFound)
		utils.Log("error", err.Error())
		_ = c.JSON(400, commons.ApiResponse{Data: nil,
			Message: controller.localization.LoadMessage(c, err.Error())})
		return true
	}
	extraAccountService := services.NewExtraAccountService(controller.service.DB)
	exAccount, err := extraAccountService.CreateByExternalCode(model.EntranceType,
		model.ExternalCode,
		model.ExternalName,
		model.ExternalMeta,
		uint64(tenantId),
		nil)
	if err != nil {
		utils.Log("error", err.Error())
		_ = c.JSON(500, commons.ApiResponse{Data: nil,
			Message: controller.localization.LoadMessage(c, err.Error())})
		return true
	}
	if exAccount == nil {
		err = errors.New(error_messages.ExtraAccountNotFound)
		utils.Log("error", err.Error())
		_ = c.JSON(400, commons.ApiResponse{Data: nil,
			Message: controller.localization.LoadMessage(c, err.Error())})
		return true
	}
	model.ExtraAccountCode = uint64(exAccount.Code)
	return false
}

type chequeBatchRequest struct {
	IDs              []uint64            `json:"ids"`
	Status           models.ChequeStatus `json:"status"`
	DateTime         *time.Time          `json:"datetime"`
	ExtraAccountCode uint64              `json:"extra_account_code"`
	EntranceType     string              `json:"entrance_type"`
}

// @Summary Change the status of many cheques at once (each cheque is its own transaction)
// @Tags Cheque
// @Accept json
// @Produce json
// @Param X-TenantID header int true "X-TenantID"
// @Param request body chequeBatchRequest true "Cheque ids and target status"
// @Success 200 {array} services.ChequeBatchItemResult
// @Router /cheques/batch-change-status [post]
// @Security OAuth2Password
func (controller *ChequesController) batchChangeStatus(c echo.Context) error {
	var request chequeBatchRequest
	if err := c.Bind(&request); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request"})
	}
	tenantId, err := utils.ConvertInterfaceToInt(c.Get(tenantIdHeader))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid tenant"})
	}
	if request.Status == models.ChequeTransferedToBank && request.ExtraAccountCode == 0 {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": error_messages.ExtraAccountNotFound})
	}
	results, err := controller.service.BatchChangeStatus(request.IDs, services.ChequeStatusChange{
		Status:           request.Status,
		DateTime:         request.DateTime,
		ExtraAccountCode: request.ExtraAccountCode,
		EntranceType:     request.EntranceType,
	}, tenantId)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, results)
}

// @Summary Register a trust (amanati) cheque: kept without any accounting effect
// @Tags Cheque
// @Accept json
// @Produce json
// @Param X-TenantID header int true "X-TenantID"
// @Param cheque body models.Cheque true "Trust cheque"
// @Success 201 {object} models.Cheque
// @Router /cheques/trust [post]
// @Security OAuth2Password
func (controller *ChequesController) createTrust(c echo.Context) error {
	tenantId, err := utils.ConvertInterfaceToInt(c.Get(tenantIdHeader))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid tenant"})
	}
	book, ok := c.Get("book").(*models.Book)
	if !ok || book == nil || book.ID == 0 {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid book"})
	}
	var cheque models.Cheque
	if err := c.Bind(&cheque); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request"})
	}
	if err := controller.service.CreateTrust(tenantId, book.ID, &cheque); err != nil {
		if errors.Is(err, services.ErrInvalidTrustCheque) {
			return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusCreated, cheque)
}

// @Summary Delete a trust cheque
// @Tags Cheque
// @Param X-TenantID header int true "X-TenantID"
// @Param id path int true "Cheque ID"
// @Success 204
// @Router /cheques/trust/{id} [delete]
// @Security OAuth2Password
func (controller *ChequesController) deleteTrust(c echo.Context) error {
	tenantId, err := utils.ConvertInterfaceToInt(c.Get(tenantIdHeader))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid tenant"})
	}
	book, ok := c.Get("book").(*models.Book)
	if !ok || book == nil || book.ID == 0 {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid book"})
	}
	id, err := utils.ConvertStringToInt(c.Param("id"))
	if err != nil || id <= 0 {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid id"})
	}
	if err := controller.service.DeleteTrust(tenantId, book.ID, uint64(id)); err != nil {
		if errors.Is(err, services.ErrNotTrustCheque) {
			return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
		}
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return c.JSON(http.StatusNotFound, map[string]string{"error": err.Error()})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	return c.NoContent(http.StatusNoContent)
}

type TrustChequeConversionRequest struct {
	DateTime *time.Time `json:"date_time"`
}

// @Summary Convert a trust cheque to a normal cheque and create its accounting entry
// @Tags Cheque
// @Accept json
// @Produce json
// @Param X-TenantID header int true "X-TenantID"
// @Param id path int true "Cheque ID"
// @Param request body TrustChequeConversionRequest true "Conversion date"
// @Success 200 {object} map[string]interface{}
// @Router /cheques/trust/{id}/convert [post]
// @Security OAuth2Password
func (controller *ChequesController) convertTrust(c echo.Context) error {
	tenantID, err := utils.ConvertInterfaceToInt(c.Get(tenantIdHeader))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid tenant"})
	}
	book, ok := c.Get("book").(*models.Book)
	if !ok || book == nil || book.ID == 0 {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid book"})
	}
	id, err := utils.ConvertStringToInt(c.Param("id"))
	if err != nil || id <= 0 {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid id"})
	}
	var request TrustChequeConversionRequest
	if err := c.Bind(&request); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request"})
	}
	journalID, err := controller.service.ConvertTrust(tenantID, book.ID, uint64(id), request.DateTime)
	if err != nil {
		if errors.Is(err, services.ErrInvalidTrustConversion) || errors.Is(err, services.ErrInvalidTrustCheque) || errors.Is(err, services.ErrNotTrustCheque) {
			return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
		}
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return c.JSON(http.StatusNotFound, map[string]string{"error": err.Error()})
		}
		return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, map[string]uint64{"journal_id": journalID})
}
