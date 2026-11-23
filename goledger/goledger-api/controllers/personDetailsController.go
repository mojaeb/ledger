package controllers

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/labstack/echo/v4"
	"goledger/goledger-core/services"
	"goledger/utils"
	"gorm.io/gorm"
)

type PersonDetailsController struct {
	service *services.PersonDetailsService
}

func (c *PersonDetailsController) Initialize(router *echo.Group, db *gorm.DB) {
	c.service = services.NewPersonDetailsService(db)
	router.GET("/:id/details", c.get)
	router.PUT("/:id/details", c.replace)
}

// @Summary Get person roles, addresses, and bank accounts
// @Tags ExtraAccount
// @Param X-TenantID header int true "Tenant ID"
// @Param id path int true "Person account ID"
// @Success 200 {object} services.PersonDetails
// @Router /extra-accounts/{id}/details [get]
// @Security OAuth2Password
func (c *PersonDetailsController) get(ctx echo.Context) error {
	tenantID, personID, err := c.ids(ctx)
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"message": "invalid tenant or person id"})
	}
	details, err := c.service.Get(tenantID, personID)
	if err != nil {
		return c.personDetailsError(ctx, err)
	}
	return ctx.JSON(http.StatusOK, details)
}

// @Summary Replace person roles, addresses, and bank accounts
// @Tags ExtraAccount
// @Accept json
// @Param X-TenantID header int true "Tenant ID"
// @Param id path int true "Person account ID"
// @Param details body services.PersonDetails true "Person contact details"
// @Success 200 {object} services.PersonDetails
// @Router /extra-accounts/{id}/details [put]
// @Security OAuth2Password
func (c *PersonDetailsController) replace(ctx echo.Context) error {
	tenantID, personID, err := c.ids(ctx)
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"message": "invalid tenant or person id"})
	}
	var details services.PersonDetails
	if err := ctx.Bind(&details); err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"message": "invalid person details"})
	}
	if err := c.service.Replace(tenantID, personID, &details); err != nil {
		return c.personDetailsError(ctx, err)
	}
	return ctx.JSON(http.StatusOK, details)
}

func (c *PersonDetailsController) ids(ctx echo.Context) (int64, uint64, error) {
	tenantID, err := utils.ConvertInterfaceToInt(ctx.Get(tenantIdHeader))
	if err != nil {
		return 0, 0, err
	}
	personID, err := strconv.ParseUint(ctx.Param("id"), 10, 64)
	if err != nil || personID == 0 {
		return 0, 0, errors.New("invalid person id")
	}
	return tenantID, personID, nil
}

func (c *PersonDetailsController) personDetailsError(ctx echo.Context, err error) error {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return ctx.JSON(http.StatusNotFound, map[string]string{"message": "person not found"})
	}
	if errors.Is(err, services.ErrPersonDetailsRequirePerson) || errors.Is(err, services.ErrInvalidPersonDetails) {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"message": err.Error()})
	}
	return ctx.JSON(http.StatusInternalServerError, map[string]string{"message": err.Error()})
}
