package controllers

import (
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/labstack/echo/v4"
	"goledger/goledger-api/globals"
	"goledger/goledger-core/models"
	"goledger/goledger-core/services"
	"goledger/utils"
	"gorm.io/gorm"
)

// SecurityController serves the audit trail, login log, member limits and the permission matrix.
type SecurityController struct {
	audit  *services.AuditService
	logins *services.LoginLogService
	limits *services.MemberLimitService
	router *echo.Echo
}

func (c *SecurityController) Initialize(audit, logins, limits, permissions *echo.Group, e *echo.Echo, db *gorm.DB) {
	c.audit = services.NewAuditService(db)
	c.logins = services.NewLoginLogService(db)
	c.limits = services.NewMemberLimitService(db)
	c.router = e
	audit.GET("", c.listAudit)
	logins.GET("", c.listLogins)
	limits.GET("/:username", c.getLimits)
	limits.PUT("/:username", c.setLimit)
	limits.DELETE("/:username/:key", c.deleteLimit)
	permissions.GET("/routes", c.routes)
	permissions.GET("/matrix/:role", c.matrix)
	permissions.POST("/seed-default-roles", c.seedDefaultRoles)
}

func securityContext(ctx echo.Context) (int64, uint64, error) {
	tenantID, err := utils.ConvertInterfaceToInt(ctx.Get(tenantIdHeader))
	if err != nil {
		return 0, 0, errors.New("invalid tenant")
	}
	var bookID uint64
	if book, ok := ctx.Get("book").(*models.Book); ok && book != nil {
		bookID = book.ID
	}
	return tenantID, bookID, nil
}

func securityError(ctx echo.Context, err error) error {
	if errors.Is(err, services.ErrInvalidLimit) {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}
	return ctx.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
}

func dateParam(ctx echo.Context, name string) *time.Time {
	if t, err := time.Parse("2006-01-02", ctx.QueryParam(name)); err == nil {
		return &t
	}
	return nil
}

// @Summary Audit trail (who changed what, when; before/after where recorded)
// @Tags Security
// @Produce json
// @Param X-TenantID header int true "Tenant ID"
// @Param username query string false "Only this user"
// @Param table query string false "Only this resource, e.g. invoices"
// @Param row_id query int false "Only this record"
// @Param from query string false "YYYY-MM-DD"
// @Param to query string false "YYYY-MM-DD"
// @Success 200 {object} map[string]interface{}
// @Router /audit-logs [get]
// @Security OAuth2Password
func (c *SecurityController) listAudit(ctx echo.Context) error {
	tenantID, bookID, err := securityContext(ctx)
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}
	rowID, _ := strconv.ParseUint(ctx.QueryParam("row_id"), 10, 64)
	page, _ := strconv.Atoi(ctx.QueryParam("page"))
	perPage, _ := strconv.Atoi(ctx.QueryParam("per_page"))
	rows, total, err := c.audit.List(tenantID, bookID, services.AuditFilter{
		Username: ctx.QueryParam("username"), Table: ctx.QueryParam("table"), RowID: rowID,
		From: dateParam(ctx, "from"), To: dateParam(ctx, "to"), Page: page, PerPage: perPage,
	})
	if err != nil {
		return securityError(ctx, err)
	}
	return ctx.JSON(http.StatusOK, map[string]interface{}{"rows": rows, "total": total})
}

// @Summary Login log (successful and failed attempts)
// @Tags Security
// @Produce json
// @Param X-TenantID header int true "Tenant ID"
// @Param username query string false "Only this user"
// @Param success query bool false "Only successful (true) or failed (false) attempts"
// @Success 200 {object} map[string]interface{}
// @Router /login-logs [get]
// @Security OAuth2Password
func (c *SecurityController) listLogins(ctx echo.Context) error {
	page, _ := strconv.Atoi(ctx.QueryParam("page"))
	perPage, _ := strconv.Atoi(ctx.QueryParam("per_page"))
	filter := services.LoginFilter{Username: ctx.QueryParam("username"), Page: page, PerPage: perPage}
	if v, err := strconv.ParseBool(ctx.QueryParam("success")); err == nil {
		filter.Success = &v
	}
	rows, total, err := c.logins.List(filter)
	if err != nil {
		return securityError(ctx, err)
	}
	return ctx.JSON(http.StatusOK, map[string]interface{}{"rows": rows, "total": total})
}

// @Summary Business limits of a user
// @Tags Security
// @Produce json
// @Param X-TenantID header int true "Tenant ID"
// @Param username path string true "Username"
// @Success 200 {object} map[string]float64
// @Router /member-limits/{username} [get]
// @Security OAuth2Password
func (c *SecurityController) getLimits(ctx echo.Context) error {
	tenantID, _, err := securityContext(ctx)
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}
	limits, err := c.limits.Get(tenantID, ctx.Param("username"))
	if err != nil {
		return securityError(ctx, err)
	}
	return ctx.JSON(http.StatusOK, limits)
}

// @Summary Set one limit of a user (0 = no limit)
// @Tags Security
// @Accept json
// @Param X-TenantID header int true "Tenant ID"
// @Param username path string true "Username"
// @Param request body map[string]interface{} true "key (max_discount_percent, max_invoice_amount, edit_days_limit) and value"
// @Success 204
// @Router /member-limits/{username} [put]
// @Security OAuth2Password
func (c *SecurityController) setLimit(ctx echo.Context) error {
	tenantID, _, err := securityContext(ctx)
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}
	var request struct {
		Key   string  `json:"key"`
		Value float64 `json:"value"`
	}
	if err := ctx.Bind(&request); err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request"})
	}
	if err := c.limits.Set(tenantID, ctx.Param("username"), request.Key, request.Value); err != nil {
		return securityError(ctx, err)
	}
	return ctx.NoContent(http.StatusNoContent)
}

// @Summary Remove one limit of a user
// @Tags Security
// @Param X-TenantID header int true "Tenant ID"
// @Param username path string true "Username"
// @Param key path string true "Limit key"
// @Success 204
// @Router /member-limits/{username}/{key} [delete]
// @Security OAuth2Password
func (c *SecurityController) deleteLimit(ctx echo.Context) error {
	tenantID, _, err := securityContext(ctx)
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}
	if err := c.limits.Delete(tenantID, ctx.Param("username"), ctx.Param("key")); err != nil {
		return securityError(ctx, err)
	}
	return ctx.NoContent(http.StatusNoContent)
}

func (c *SecurityController) resources() []string {
	routes := c.router.Routes()
	paths := make([]string, 0, len(routes))
	for _, r := range routes {
		paths = append(paths, r.Path)
	}
	return services.ResourcesFromRoutes(paths)
}

// @Summary Resources (first path segment under /v1) that exist in the API
// @Tags Security
// @Produce json
// @Param X-TenantID header int true "Tenant ID"
// @Success 200 {array} string
// @Router /permissions/routes [get]
// @Security OAuth2Password
func (c *SecurityController) routes(ctx echo.Context) error {
	return ctx.JSON(http.StatusOK, c.resources())
}

// @Summary Permission matrix of a role: which of view/create/update/delete it may do on every resource
// @Tags Security
// @Produce json
// @Param X-TenantID header int true "Tenant ID"
// @Param role path string true "Role name"
// @Success 200 {array} services.MatrixRow
// @Router /permissions/matrix/{role} [get]
// @Security OAuth2Password
func (c *SecurityController) matrix(ctx echo.Context) error {
	tenantID := strconv.FormatInt(func() int64 { id, _ := utils.ConvertInterfaceToInt(ctx.Get(tenantIdHeader)); return id }(), 10)
	policies := globals.CasbinEnforcer.GetFilteredPolicy(0, ctx.Param("role"), tenantID)
	return ctx.JSON(http.StatusOK, services.ComputePermissionMatrix(c.resources(), policies))
}

// @Summary Add missing default policies to accountant, storekeeper, and seller without removing custom policies
// @Tags Security
// @Produce json
// @Param X-TenantID header int true "Tenant ID"
// @Success 200 {object} map[string]int
// @Router /permissions/seed-default-roles [post]
// @Security OAuth2Password
func (c *SecurityController) seedDefaultRoles(ctx echo.Context) error {
	id, err := utils.ConvertInterfaceToInt(ctx.Get(tenantIdHeader))
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": "invalid tenant"})
	}
	tenantID := strconv.FormatInt(id, 10)
	added := map[string]int{}
	for _, role := range services.DefaultRoleNames {
		for _, p := range services.DefaultRolePolicies(role) {
			ok, err := globals.CasbinEnforcer.AddPolicy(role, tenantID, p[0], p[1])
			if err != nil {
				return ctx.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
			}
			if ok {
				added[role]++
			}
		}
	}
	return ctx.JSON(http.StatusOK, added)
}
