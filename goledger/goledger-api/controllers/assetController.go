package controllers

import (
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/labstack/echo/v4"
	"goledger/goledger-core/models"
	"goledger/goledger-core/services"
	"goledger/utils"
	"gorm.io/gorm"
)

// AssetController serves asset groups, depreciation rates, fixed assets, the depreciation run and the statement.
type AssetController struct {
	service *services.AssetService
}

func (c *AssetController) Initialize(groups, rates, assets, depreciation, reports *echo.Group, db *gorm.DB) {
	c.service = services.NewAssetService(db)
	groups.GET("", c.listGroups)
	groups.POST("", c.saveGroup)
	groups.PUT("/:id", c.saveGroup)
	groups.DELETE("/:id", c.deleteGroup)
	rates.GET("", c.listRates)
	rates.POST("", c.saveRate)
	rates.PUT("/:id", c.saveRate)
	rates.DELETE("/:id", c.deleteRate)
	assets.GET("", c.listAssets)
	assets.POST("", c.createAsset)
	assets.GET("/:id", c.getAsset)
	assets.PUT("/:id", c.updateAsset)
	assets.DELETE("/:id", c.deleteAsset)
	assets.POST("/:id/dispose", c.dispose)
	assets.POST("/:id/maintenance", c.maintenance)
	depreciation.POST("/run", c.runDepreciation)
	reports.GET("/asset-statement", c.statement)
}

func assetContext(ctx echo.Context) (int64, uint64, error) {
	tenantID, err := utils.ConvertInterfaceToInt(ctx.Get(tenantIdHeader))
	if err != nil {
		return 0, 0, errors.New("invalid tenant")
	}
	book, ok := ctx.Get("book").(*models.Book)
	if !ok || book == nil || book.ID == 0 {
		return 0, 0, errors.New("invalid book")
	}
	return tenantID, book.ID, nil
}

func assetError(ctx echo.Context, err error) error {
	switch {
	case errors.Is(err, gorm.ErrRecordNotFound):
		return ctx.JSON(http.StatusNotFound, map[string]string{"error": err.Error()})
	case errors.Is(err, services.ErrVersionConflict), errors.Is(err, services.ErrAssetHasHistory), errors.Is(err, services.ErrAssetGroupInUse),
		errors.Is(err, services.ErrAssetNotActive), errors.Is(err, services.ErrPeriodOutOfOrder), errors.Is(err, services.ErrAssetCodeExists):
		return ctx.JSON(http.StatusConflict, map[string]string{"error": err.Error()})
	case errors.Is(err, services.ErrInvalidAsset), errors.Is(err, services.ErrInvalidDisposal), errors.Is(err, services.ErrInvalidPeriod),
		errors.Is(err, services.ErrAssetInvoice), errors.Is(err, services.ErrInvalidAssetGroup), errors.Is(err, services.ErrDepreciationBehind),
		errors.Is(err, services.ErrCapitalNotSupported), errors.Is(err, services.ErrMissingAccountSetup):
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}
	return ctx.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
}

func assetID(ctx echo.Context) (uint64, bool) {
	id, err := strconv.ParseUint(ctx.Param("id"), 10, 64)
	if err != nil || id == 0 {
		_ = ctx.JSON(http.StatusBadRequest, map[string]string{"error": "invalid id"})
		return 0, false
	}
	return id, true
}

// optionalID reads :id when present (PUT) and returns 0 for POST.
func optionalID(ctx echo.Context) uint64 {
	id, _ := strconv.ParseUint(ctx.Param("id"), 10, 64)
	return id
}

// @Summary List asset groups
// @Tags Assets
// @Produce json
// @Param X-TenantID header int true "Tenant ID"
// @Success 200 {array} models.AssetGroup
// @Router /asset-groups [get]
// @Security OAuth2Password
func (c *AssetController) listGroups(ctx echo.Context) error {
	tenantID, bookID, err := assetContext(ctx)
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}
	list, err := c.service.ListGroups(tenantID, bookID)
	if err != nil {
		return assetError(ctx, err)
	}
	return ctx.JSON(http.StatusOK, list)
}

// @Summary Create or update an asset group (accounts used by its assets)
// @Tags Assets
// @Accept json
// @Produce json
// @Param X-TenantID header int true "Tenant ID"
// @Param group body models.AssetGroup true "Group"
// @Success 200 {object} models.AssetGroup
// @Router /asset-groups [post]
// @Security OAuth2Password
func (c *AssetController) saveGroup(ctx echo.Context) error {
	tenantID, bookID, err := assetContext(ctx)
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}
	var group models.AssetGroup
	if err := ctx.Bind(&group); err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request"})
	}
	group.ID = optionalID(ctx)
	if err := c.service.SaveGroup(tenantID, bookID, &group); err != nil {
		return assetError(ctx, err)
	}
	return ctx.JSON(http.StatusOK, group)
}

// @Summary Delete an asset group that has no assets
// @Tags Assets
// @Param X-TenantID header int true "Tenant ID"
// @Param id path int true "Group ID"
// @Success 204
// @Router /asset-groups/{id} [delete]
// @Security OAuth2Password
func (c *AssetController) deleteGroup(ctx echo.Context) error {
	tenantID, bookID, err := assetContext(ctx)
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}
	id, ok := assetID(ctx)
	if !ok {
		return nil
	}
	if err := c.service.DeleteGroup(tenantID, bookID, id); err != nil {
		return assetError(ctx, err)
	}
	return ctx.NoContent(http.StatusNoContent)
}

// @Summary List the depreciation rate table (filled by the accountant; no legal values are shipped)
// @Tags Assets
// @Produce json
// @Param X-TenantID header int true "Tenant ID"
// @Success 200 {array} models.AssetDepreciationRate
// @Router /asset-rates [get]
// @Security OAuth2Password
func (c *AssetController) listRates(ctx echo.Context) error {
	tenantID, _, err := assetContext(ctx)
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}
	list, err := c.service.ListRates(tenantID)
	if err != nil {
		return assetError(ctx, err)
	}
	return ctx.JSON(http.StatusOK, list)
}

// @Summary Create or update a depreciation rate
// @Tags Assets
// @Accept json
// @Produce json
// @Param X-TenantID header int true "Tenant ID"
// @Param rate body models.AssetDepreciationRate true "Rate"
// @Success 200 {object} models.AssetDepreciationRate
// @Router /asset-rates [post]
// @Security OAuth2Password
func (c *AssetController) saveRate(ctx echo.Context) error {
	tenantID, _, err := assetContext(ctx)
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}
	var rate models.AssetDepreciationRate
	if err := ctx.Bind(&rate); err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request"})
	}
	rate.ID = optionalID(ctx)
	if err := c.service.SaveRate(tenantID, &rate); err != nil {
		return assetError(ctx, err)
	}
	return ctx.JSON(http.StatusOK, rate)
}

// @Summary Delete a depreciation rate
// @Tags Assets
// @Param X-TenantID header int true "Tenant ID"
// @Param id path int true "Rate ID"
// @Success 204
// @Router /asset-rates/{id} [delete]
// @Security OAuth2Password
func (c *AssetController) deleteRate(ctx echo.Context) error {
	tenantID, _, err := assetContext(ctx)
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}
	id, ok := assetID(ctx)
	if !ok {
		return nil
	}
	if err := c.service.DeleteRate(tenantID, id); err != nil {
		return assetError(ctx, err)
	}
	return ctx.NoContent(http.StatusNoContent)
}

// @Summary List fixed assets
// @Tags Assets
// @Produce json
// @Param X-TenantID header int true "Tenant ID"
// @Param status query string false "active, fully_depreciated or disposed"
// @Success 200 {array} models.FixedAsset
// @Router /fixed-assets [get]
// @Security OAuth2Password
func (c *AssetController) listAssets(ctx echo.Context) error {
	tenantID, bookID, err := assetContext(ctx)
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}
	list, err := c.service.ListAssets(tenantID, bookID, ctx.QueryParam("status"))
	if err != nil {
		return assetError(ctx, err)
	}
	return ctx.JSON(http.StatusOK, list)
}

// @Summary Register a fixed asset (optionally linked to its purchase invoice)
// @Tags Assets
// @Accept json
// @Produce json
// @Param X-TenantID header int true "Tenant ID"
// @Param asset body models.FixedAsset true "Asset"
// @Success 201 {object} models.FixedAsset
// @Router /fixed-assets [post]
// @Security OAuth2Password
func (c *AssetController) createAsset(ctx echo.Context) error {
	tenantID, bookID, err := assetContext(ctx)
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}
	var asset models.FixedAsset
	if err := ctx.Bind(&asset); err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request"})
	}
	if err := c.service.CreateAsset(tenantID, bookID, &asset); err != nil {
		return assetError(ctx, err)
	}
	return ctx.JSON(http.StatusCreated, asset)
}

// @Summary Get an asset
// @Tags Assets
// @Produce json
// @Param X-TenantID header int true "Tenant ID"
// @Param id path int true "Asset ID"
// @Success 200 {object} models.FixedAsset
// @Router /fixed-assets/{id} [get]
// @Security OAuth2Password
func (c *AssetController) getAsset(ctx echo.Context) error {
	tenantID, bookID, err := assetContext(ctx)
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}
	id, ok := assetID(ctx)
	if !ok {
		return nil
	}
	asset, err := c.service.GetAsset(tenantID, bookID, id)
	if err != nil {
		return assetError(ctx, err)
	}
	return ctx.JSON(http.StatusOK, asset)
}

// @Summary Update an asset (after the first depreciation only name and location; send the loaded version)
// @Tags Assets
// @Accept json
// @Produce json
// @Param X-TenantID header int true "Tenant ID"
// @Param id path int true "Asset ID"
// @Param asset body models.FixedAsset true "Asset"
// @Success 200 {object} models.FixedAsset
// @Router /fixed-assets/{id} [put]
// @Security OAuth2Password
func (c *AssetController) updateAsset(ctx echo.Context) error {
	tenantID, bookID, err := assetContext(ctx)
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}
	id, ok := assetID(ctx)
	if !ok {
		return nil
	}
	var asset models.FixedAsset
	if err := ctx.Bind(&asset); err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request"})
	}
	saved, err := c.service.UpdateAsset(tenantID, bookID, id, &asset, asset.Version)
	if err != nil {
		return assetError(ctx, err)
	}
	return ctx.JSON(http.StatusOK, saved)
}

// @Summary Delete an asset that has no history
// @Tags Assets
// @Param X-TenantID header int true "Tenant ID"
// @Param id path int true "Asset ID"
// @Success 204
// @Router /fixed-assets/{id} [delete]
// @Security OAuth2Password
func (c *AssetController) deleteAsset(ctx echo.Context) error {
	tenantID, bookID, err := assetContext(ctx)
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}
	id, ok := assetID(ctx)
	if !ok {
		return nil
	}
	if err := c.service.DeleteAsset(tenantID, bookID, id); err != nil {
		return assetError(ctx, err)
	}
	return ctx.NoContent(http.StatusNoContent)
}

// @Summary Dispose of an asset (sale or scrap); books the depreciation up to the date and the gain or loss
// @Tags Assets
// @Accept json
// @Produce json
// @Param X-TenantID header int true "Tenant ID"
// @Param id path int true "Asset ID"
// @Param request body map[string]interface{} true "date, type (sale|scrap), proceeds, proceeds_account_code, proceeds_extra_code"
// @Success 200 {object} models.AssetDisposal
// @Router /fixed-assets/{id}/dispose [post]
// @Security OAuth2Password
func (c *AssetController) dispose(ctx echo.Context) error {
	tenantID, bookID, err := assetContext(ctx)
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}
	id, ok := assetID(ctx)
	if !ok {
		return nil
	}
	var request struct {
		Date                *time.Time `json:"date"`
		Type                string     `json:"type"`
		Proceeds            float64    `json:"proceeds"`
		ProceedsAccountCode uint64     `json:"proceeds_account_code"`
		ProceedsExtraCode   uint64     `json:"proceeds_extra_code"`
	}
	if err := ctx.Bind(&request); err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request"})
	}
	record, err := c.service.DisposeAsset(tenantID, bookID, id, services.DisposalInput{Date: request.Date, Type: request.Type,
		Proceeds: request.Proceeds, ProceedsAccountCode: request.ProceedsAccountCode, ProceedsExtraCode: request.ProceedsExtraCode})
	if err != nil {
		return assetError(ctx, err)
	}
	return ctx.JSON(http.StatusOK, record)
}

// @Summary Book a repair of an asset (capital repairs raise its cost)
// @Tags Assets
// @Accept json
// @Produce json
// @Param X-TenantID header int true "Tenant ID"
// @Param id path int true "Asset ID"
// @Param request body map[string]interface{} true "date, cost, is_capital, description, counter_account_code, counter_extra_code"
// @Success 201 {object} models.AssetMaintenance
// @Router /fixed-assets/{id}/maintenance [post]
// @Security OAuth2Password
func (c *AssetController) maintenance(ctx echo.Context) error {
	tenantID, bookID, err := assetContext(ctx)
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}
	id, ok := assetID(ctx)
	if !ok {
		return nil
	}
	var request struct {
		Date               *time.Time `json:"date"`
		Cost               float64    `json:"cost"`
		IsCapital          bool       `json:"is_capital"`
		Description        string     `json:"description"`
		CounterAccountCode uint64     `json:"counter_account_code"`
		CounterExtraCode   uint64     `json:"counter_extra_code"`
	}
	if err := ctx.Bind(&request); err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request"})
	}
	record, err := c.service.AddMaintenance(tenantID, bookID, id, services.MaintenanceInput{Date: request.Date, Cost: request.Cost, IsCapital: request.IsCapital,
		Description: request.Description, CounterAccountCode: request.CounterAccountCode, CounterExtraCode: request.CounterExtraCode})
	if err != nil {
		return assetError(ctx, err)
	}
	return ctx.JSON(http.StatusCreated, record)
}

// @Summary Run (or preview) the depreciation of one Jalali month
// @Tags Assets
// @Accept json
// @Produce json
// @Param X-TenantID header int true "Tenant ID"
// @Param request body map[string]interface{} true "year, month, preview, units (asset id -> units used, for the units method)"
// @Success 200 {object} services.DepreciationRun
// @Router /depreciation/run [post]
// @Security OAuth2Password
func (c *AssetController) runDepreciation(ctx echo.Context) error {
	tenantID, bookID, err := assetContext(ctx)
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}
	var request struct {
		Year    int                `json:"year"`
		Month   int                `json:"month"`
		Preview bool               `json:"preview"`
		Units   map[string]float64 `json:"units"`
	}
	if err := ctx.Bind(&request); err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request"})
	}
	units := map[uint64]float64{}
	for key, value := range request.Units {
		if id, err := strconv.ParseUint(key, 10, 64); err == nil {
			units[id] = value
		}
	}
	run, err := c.service.RunDepreciation(tenantID, bookID, request.Year, request.Month, request.Preview, units)
	if err != nil {
		return assetError(ctx, err)
	}
	return ctx.JSON(http.StatusOK, run)
}

// @Summary Asset statement: cost, accumulated depreciation and book value as of a date
// @Tags Reports
// @Produce json
// @Param X-TenantID header int true "Tenant ID"
// @Param as_of query string false "YYYY-MM-DD (default today)"
// @Success 200 {object} services.AssetStatement
// @Router /reports/asset-statement [get]
// @Security OAuth2Password
func (c *AssetController) statement(ctx echo.Context) error {
	tenantID, bookID, err := assetContext(ctx)
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}
	asOf := time.Now()
	if t, err := time.Parse("2006-01-02", ctx.QueryParam("as_of")); err == nil {
		asOf = t
	}
	result, err := c.service.Statement(tenantID, bookID, asOf)
	if err != nil {
		return assetError(ctx, err)
	}
	return ctx.JSON(http.StatusOK, result)
}
