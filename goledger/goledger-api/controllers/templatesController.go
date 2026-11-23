package controllers

import (
	"gorm.io/gorm"
	"net/http"

	"github.com/labstack/echo/v4"
	"goledger/commons"
	"goledger/goledger-api/localization"
	"goledger/goledger-api/middlewares"
	"goledger/goledger-api/response"
	"goledger/goledger-core/models"
	"goledger/goledger-core/services"
	"goledger/goledger-core/validators"
	"goledger/utils"
)

type TemplatesController struct {
	service      *services.TemplateService
	logService   *services.UserLogService
	localization *localization.Localization
}

/*
* Initialize the Controller
* It will create new instance of TemplateService and then
* will create routes for CRUD
 */
func (c *TemplatesController) Initialize(router *echo.Group, db *gorm.DB) {
	c.service = services.NewTemplateService(db)
	c.logService = services.NewUserLogService(db)

	c.localization = localization.NewLocalization()
	router.POST("", c.create)

	router.GET("", c.findAll, middlewares.PaginationMiddleware, middlewares.OrderingMiddleware, middlewares.FilteringMiddlerware)
	router.GET("/:id", c.find)
	router.PUT("/:id", c.update)
	router.DELETE("/:id", c.delete)
	router.POST("/search", c.findAll, middlewares.PaginationMiddleware, middlewares.OrderingMiddleware, middlewares.FilteringMiddlerware)
}

// @Summary create journal-template
// @Tags Template
// @Accept json
// @Produce json
// @Param X-TenantID header int true "X-TenantID"
// @Param Template body Template true "Template"
// @Success 200 {object} Setting
// @Router /journal-templates [post]
// @Security OAuth2Password
func (c *TemplatesController) create(context echo.Context) error {
	template := models.Template{}

	tenantId, tenantIdParseError := utils.ConvertInterfaceToInt(context.Get(tenantIdHeader))

	if err := context.Bind(&template); err != nil || (tenantIdParseError != nil) {

		return context.JSON(
			http.StatusBadRequest,
			commons.ApiResponse{
				Message:      c.localization.LoadMessage(context, localization.BadRequest),
				ResponseCode: commons.RESP_CODE_UNKNOWN_ERROR,
			})
	}
	template.TenantId = tenantId

	validator := validators.TemplateValidator{}
	isValid, messages := validator.ValidateTemplate(&template)
	if !isValid {
		return response.NewBadRequestForValidation(context, messages)
	}

	tm, err := c.service.Create(template)
	if tm != nil && err == nil {
		go c.logService.CreateLog(int(tenantId), context.Get(authenticatedUser), actionTypes.CREATE, "create template", tm)

		return response.NewSuccessResponseForCreate(context, tm)
	} else {

		return response.NewBadRequestWithDatabaseLocalizeError(context, "templates_", err)

	}
}

// @Summary find journal-template by id
// @Tags Template
// @Accept json
// @Produce json
// @Param X-TenantID header int true "X-TenantID"
// @Param id path int true "id"
// @Success 200 {object} Setting
// @Router /journal-templates/{id} [get]
// @Security OAuth2Password
func (c *TemplatesController) find(context echo.Context) error {
	id, err := utils.ConvertStringToInt(context.Param("id"))

	tenantId, tenantParseError := utils.ConvertInterfaceToInt(context.Get(tenantIdHeader))
	if err != nil || (tenantParseError != nil) {
		return context.JSON(
			http.StatusBadRequest,
			commons.ApiResponse{
				Data:         nil,
				Message:      c.localization.LoadMessage(context, localization.BadRequest),
				ResponseCode: commons.RESP_CODE_UNKNOWN_ERROR,
			})
	}
	template := c.service.FindById(uint(id), int(tenantId))
	if template.ID != uint64(id) {
		return context.JSON(
			http.StatusNotFound,
			commons.ApiResponse{
				Data:         nil,
				Message:      c.localization.LoadMessage(context, localization.NotFound),
				ResponseCode: commons.RESP_CODE_NOTFOUND,
			})
	}
	return context.JSON(
		http.StatusOK,
		commons.ApiResponse{
			Data:         template,
			Message:      c.localization.LoadMessage(context, localization.ObjectFound),
			ResponseCode: commons.RESP_CODE_OK,
		})
}

// @Summary update journal-template
// @Tags Template
// @Accept json
// @Produce json
// @Param X-TenantID header int true "X-TenantID"
// @Param Id path int true "Id"
// @Param template body Template true "template"
// @Success 200 {object} Setting
// @Router /journal-templates/{id} [put]
// @Security OAuth2Password
func (c *TemplatesController) update(context echo.Context) error {
	id, err := utils.ConvertStringToInt(context.Param("id"))

	tenantId, tenantIdParseError := utils.ConvertInterfaceToInt(context.Get(tenantIdHeader))
	if err != nil || (tenantIdParseError != nil) {
		return context.JSON(http.StatusBadRequest,
			commons.ApiResponse{Data: nil,
				Message: c.localization.LoadMessage(context, localization.BadRequest)})
	}
	template := c.service.FindById(uint(id), int(tenantId))
	if template.ID == 0 {
		return context.JSON(
			http.StatusNotFound, commons.ApiResponse{
				Message: c.localization.LoadMessage(context, localization.NotFound),
			})
	}
	tm := models.Template{}
	if err = context.Bind(&tm); err != nil {
		utils.Log("error", err.Error())
		return context.JSON(
			http.StatusBadRequest, commons.ApiResponse{
				Message: c.localization.LoadMessage(context, localization.BadRequest),
			})
	}

	validator := validators.TemplateValidator{}
	isValid, messages := validator.ValidateTemplate(&tm)
	if !isValid {
		return response.NewBadRequestForValidation(context, messages)
	}
	tm.TenantId = tenantId
	tm.ID = template.ID
	result, err := c.service.Update(&tm)
	if result != nil && result.ID != 0 && err == nil {
		go c.logService.CreateLog(int(tenantId), context.Get(authenticatedUser), actionTypes.UPDATE, "update template", result)
		return response.NewSuccessResponseForUpdate(context, result)
	}
	msg := localization.GetLocalizedDatabaseError(context, err, "templates_")
	return context.JSON(
		http.StatusBadRequest, commons.ApiResponse{
			Message: c.localization.LoadMessage(context, localization.BadRequest),

			Data: msg,
		})
}

// @Summary delete journal-template
// @Tags Template
// @Accept json
// @Produce json
// @Param X-TenantID header int true "X-TenantID"
// @Param id path int true "id"
// @Success 200 {object} Template
// @Router /journal-template/{id} [delete]
// @Security OAuth2Password
func (c *TemplatesController) delete(context echo.Context) error {
	id, err := utils.ConvertStringToInt(context.Param("id"))

	tenantId, tenantIdParseError := utils.ConvertInterfaceToInt(context.Get(tenantIdHeader))
	if err != nil || (tenantIdParseError != nil) {
		return context.JSON(http.StatusBadRequest,
			commons.ApiResponse{Data: nil,
				Message: c.localization.LoadMessage(context, localization.BadRequest)})
	}

	template := c.service.DeleteById(uint(id), int(tenantId))
	if template == 1 {
		go c.logService.CreateLog(int(tenantId), context.Get(authenticatedUser), actionTypes.DELETE, "delete template", template)
		return context.JSON(
			http.StatusOK, commons.ApiResponse{
				Data: template, Message: c.localization.LoadMessage(context, localization.SuccessDeleted),
			})
	}
	return context.JSON(
		http.StatusNotFound, commons.ApiResponse{
			Message: c.localization.LoadMessage(context, localization.NotFound),
		})
}

// @Summary  get all journal-template
// @Tags Template
// @Param X-TenantID header int true "X-TenantID"
// @Success 200 {array} Template
// @Router /journal-template [get]
// @Security OAuth2Password
func (c *TemplatesController) findAll(context echo.Context) error {

	tenantId, err := utils.ConvertInterfaceToInt(context.Get(tenantIdHeader))
	if err != nil {
		return context.JSON(http.StatusBadRequest,
			commons.ApiResponse{Data: nil,
				Message: c.localization.LoadMessage(context, localization.BadRequest)})
	}
	orderBy := context.Get("orderBy").(*commons.Ordering)
	filtering := context.Get("filters").(*[]commons.Filtering)

	result := c.service.FindAll(
		int(tenantId),
		context.Get("page").(uint),
		context.Get("perPage").(uint),
		orderBy,
		filtering,
	)

	message := c.localization.LoadMessage(context, localization.ObjectFound)
	//data:= result.Currencies.()
	return context.JSON(http.StatusOK, commons.ApiResponse{
		Data:         result.Data,
		Pagination:   result.Pagination,
		OrderBy:      result.OrderBy,
		Filters:      result.Filters,
		ResponseCode: commons.RESP_CODE_OK,
		Message:      message})
}
