package controllers

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/labstack/echo/v4"
	"goledger/goledger-core/models"
	"goledger/goledger-core/services"
	"goledger/utils"
	"gorm.io/gorm"
)

type TreasuryController struct {
	service *services.TreasuryService
}

func (c *TreasuryController) Initialize(router *echo.Group, db *gorm.DB) {
	c.service = services.NewTreasuryService(db)
	router.GET("/bank-fees", c.listBankFees)
	router.POST("/bank-fees", c.createBankFee)
	router.DELETE("/bank-fees/:id", c.deleteBankFee)
	router.GET("/pos-devices", c.listPosDevices)
	router.POST("/pos-devices", c.createPosDevice)
	router.POST("/pos-settlements", c.settlePos)
}

func treasuryContext(ctx echo.Context) (int64, uint64, error) {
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

func treasuryError(ctx echo.Context, err error) error {
	switch {
	case errors.Is(err, services.ErrInvalidBankFee), errors.Is(err, services.ErrInvalidPosSettlement), errors.Is(err, services.ErrMissingAccountSetup):
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	case errors.Is(err, gorm.ErrRecordNotFound):
		return ctx.JSON(http.StatusNotFound, map[string]string{"error": err.Error()})
	}
	return ctx.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
}

// @Summary List bank fees
// @Tags Treasury
// @Produce json
// @Param X-TenantID header int true "Tenant ID"
// @Param bank_id query int false "Bank extra account ID"
// @Success 200 {array} models.BankFee
// @Router /treasury/bank-fees [get]
// @Security OAuth2Password
func (c *TreasuryController) listBankFees(ctx echo.Context) error {
	tenantID, bookID, err := treasuryContext(ctx)
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}
	bankID, _ := strconv.ParseUint(ctx.QueryParam("bank_id"), 10, 64)
	fees, err := c.service.ListBankFees(tenantID, bookID, bankID)
	if err != nil {
		return treasuryError(ctx, err)
	}
	return ctx.JSON(http.StatusOK, fees)
}

// @Summary Record a bank fee (creates its journal)
// @Tags Treasury
// @Accept json
// @Produce json
// @Param X-TenantID header int true "Tenant ID"
// @Param fee body models.BankFee true "Bank fee"
// @Success 201 {object} models.BankFee
// @Router /treasury/bank-fees [post]
// @Security OAuth2Password
func (c *TreasuryController) createBankFee(ctx echo.Context) error {
	tenantID, bookID, err := treasuryContext(ctx)
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}
	var fee models.BankFee
	if err := ctx.Bind(&fee); err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request"})
	}
	if err := c.service.CreateBankFee(tenantID, bookID, &fee); err != nil {
		return treasuryError(ctx, err)
	}
	return ctx.JSON(http.StatusCreated, fee)
}

// @Summary Delete a bank fee together with its journal
// @Tags Treasury
// @Param X-TenantID header int true "Tenant ID"
// @Param id path int true "Bank fee ID"
// @Success 204
// @Router /treasury/bank-fees/{id} [delete]
// @Security OAuth2Password
func (c *TreasuryController) deleteBankFee(ctx echo.Context) error {
	tenantID, bookID, err := treasuryContext(ctx)
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}
	id, err := strconv.ParseUint(ctx.Param("id"), 10, 64)
	if err != nil || id == 0 {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": "invalid id"})
	}
	if err := c.service.DeleteBankFee(tenantID, bookID, id); err != nil {
		return treasuryError(ctx, err)
	}
	return ctx.NoContent(http.StatusNoContent)
}

// @Summary List POS devices
// @Tags Treasury
// @Produce json
// @Param X-TenantID header int true "Tenant ID"
// @Success 200 {array} models.PosDevice
// @Router /treasury/pos-devices [get]
// @Security OAuth2Password
func (c *TreasuryController) listPosDevices(ctx echo.Context) error {
	tenantID, bookID, err := treasuryContext(ctx)
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}
	devices, err := c.service.ListPosDevices(tenantID, bookID)
	if err != nil {
		return treasuryError(ctx, err)
	}
	return ctx.JSON(http.StatusOK, devices)
}

// @Summary Define a POS device
// @Tags Treasury
// @Accept json
// @Produce json
// @Param X-TenantID header int true "Tenant ID"
// @Param device body models.PosDevice true "POS device"
// @Success 201 {object} models.PosDevice
// @Router /treasury/pos-devices [post]
// @Security OAuth2Password
func (c *TreasuryController) createPosDevice(ctx echo.Context) error {
	tenantID, bookID, err := treasuryContext(ctx)
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}
	var device models.PosDevice
	if err := ctx.Bind(&device); err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request"})
	}
	if err := c.service.CreatePosDevice(tenantID, bookID, &device); err != nil {
		return treasuryError(ctx, err)
	}
	return ctx.JSON(http.StatusCreated, device)
}

// @Summary Settle a POS device (moves the clearing balance to the bank, creates a journal)
// @Tags Treasury
// @Accept json
// @Produce json
// @Param X-TenantID header int true "Tenant ID"
// @Param settlement body models.PosSettlement true "Settlement"
// @Success 201 {object} models.PosSettlement
// @Router /treasury/pos-settlements [post]
// @Security OAuth2Password
func (c *TreasuryController) settlePos(ctx echo.Context) error {
	tenantID, bookID, err := treasuryContext(ctx)
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}
	var settlement models.PosSettlement
	if err := ctx.Bind(&settlement); err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request"})
	}
	if err := c.service.SettlePos(tenantID, bookID, &settlement); err != nil {
		return treasuryError(ctx, err)
	}
	return ctx.JSON(http.StatusCreated, settlement)
}
