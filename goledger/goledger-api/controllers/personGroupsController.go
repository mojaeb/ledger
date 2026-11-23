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

type PersonGroupsController struct {
	service *services.PersonGroupService
}

func (c *PersonGroupsController) Initialize(router *echo.Group, db *gorm.DB) {
	c.service = services.NewPersonGroupService(db)
	router.GET("", c.list)
	router.POST("", c.create)
	router.PUT("/:id", c.update)
	router.DELETE("/:id", c.delete)
}

// @Summary List person groups
// @Tags PersonGroup
// @Produce json
// @Param X-TenantID header int true "Tenant ID"
// @Success 200 {array} models.PersonGroup
// @Router /person-groups [get]
// @Security OAuth2Password
func (c *PersonGroupsController) list(ctx echo.Context) error {
	tenantID, err := utils.ConvertInterfaceToInt(ctx.Get(tenantIdHeader))
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": "invalid tenant"})
	}
	groups, err := c.service.FindAll(tenantID)
	if err != nil {
		return ctx.JSON(http.StatusInternalServerError, map[string]string{"error": "could not list person groups"})
	}
	return ctx.JSON(http.StatusOK, groups)
}

// @Summary Create a person group
// @Tags PersonGroup
// @Accept json
// @Produce json
// @Param X-TenantID header int true "Tenant ID"
// @Param group body models.PersonGroup true "Person group"
// @Success 201 {object} models.PersonGroup
// @Router /person-groups [post]
// @Security OAuth2Password
func (c *PersonGroupsController) create(ctx echo.Context) error {
	tenantID, err := utils.ConvertInterfaceToInt(ctx.Get(tenantIdHeader))
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": "invalid tenant"})
	}
	var group models.PersonGroup
	if err := ctx.Bind(&group); err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": "invalid person group"})
	}
	group.ID = 0
	if err := c.service.Save(tenantID, &group); err != nil {
		return personGroupError(ctx, err)
	}
	return ctx.JSON(http.StatusCreated, group)
}

// @Summary Update a person group
// @Tags PersonGroup
// @Accept json
// @Produce json
// @Param X-TenantID header int true "Tenant ID"
// @Param id path int true "Group ID"
// @Param group body models.PersonGroup true "Person group"
// @Success 200 {object} models.PersonGroup
// @Router /person-groups/{id} [put]
// @Security OAuth2Password
func (c *PersonGroupsController) update(ctx echo.Context) error {
	tenantID, err := utils.ConvertInterfaceToInt(ctx.Get(tenantIdHeader))
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": "invalid tenant"})
	}
	id, err := strconv.ParseUint(ctx.Param("id"), 10, 64)
	if err != nil || id == 0 {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": "invalid group id"})
	}
	var group models.PersonGroup
	if err := ctx.Bind(&group); err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": "invalid person group"})
	}
	group.ID = id
	if err := c.service.Save(tenantID, &group); err != nil {
		return personGroupError(ctx, err)
	}
	return ctx.JSON(http.StatusOK, group)
}

// @Summary Delete a person group
// @Tags PersonGroup
// @Produce json
// @Param X-TenantID header int true "Tenant ID"
// @Param id path int true "Group ID"
// @Success 204
// @Router /person-groups/{id} [delete]
// @Security OAuth2Password
func (c *PersonGroupsController) delete(ctx echo.Context) error {
	tenantID, err := utils.ConvertInterfaceToInt(ctx.Get(tenantIdHeader))
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": "invalid tenant"})
	}
	id, err := strconv.ParseUint(ctx.Param("id"), 10, 64)
	if err != nil || id == 0 {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": "invalid group id"})
	}
	if err := c.service.Delete(tenantID, id); err != nil {
		return personGroupError(ctx, err)
	}
	return ctx.NoContent(http.StatusNoContent)
}

func personGroupError(ctx echo.Context, err error) error {
	switch {
	case errors.Is(err, services.ErrPersonGroupNotFound):
		return ctx.JSON(http.StatusNotFound, map[string]string{"error": err.Error()})
	case errors.Is(err, services.ErrPersonGroupInUse), errors.Is(err, services.ErrPersonGroupCycle), errors.Is(err, services.ErrInvalidPersonGroup):
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	default:
		return ctx.JSON(http.StatusConflict, map[string]string{"error": err.Error()})
	}
}
