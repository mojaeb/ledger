package middlewares

import (
	"bytes"
	"io"
	"net/http"
	"strconv"

	"github.com/labstack/echo/v4"
	"goledger/goledger-core/models"
	"goledger/goledger-core/services"
	"goledger/utils"
	"gorm.io/gorm"
)

const auditBodyLimit = 1 << 20 // read at most 1 MB of a request body for the audit entry

// AuditMiddleware records every state-changing API call (POST, PUT, PATCH, DELETE): who, when, from where,
// which route, the (redacted) request body and the HTTP status. The entry is written after the handler ran,
// when the tenant, member and book are known. A failure to write the entry is logged and never fails the
// request. Register it on the /v1 group BEFORE its sub-groups are created.
func AuditMiddleware(db *gorm.DB) echo.MiddlewareFunc {
	service := services.NewAuditService(db)
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			switch c.Request().Method {
			case http.MethodGet, http.MethodHead, http.MethodOptions:
				return next(c)
			}

			var body []byte
			if original := c.Request().Body; original != nil {
				body, _ = io.ReadAll(io.LimitReader(original, auditBodyLimit))
				// give the handler the complete body again (what was read plus anything beyond the limit)
				c.Request().Body = struct {
					io.Reader
					io.Closer
				}{io.MultiReader(bytes.NewReader(body), original), original}
			}

			err := next(c)

			tenantID, tenantErr := utils.ConvertInterfaceToInt(c.Get("tenantId"))
			if tenantErr != nil || tenantID <= 0 {
				return err
			}
			status := c.Response().Status
			if he, ok := err.(*echo.HTTPError); ok {
				status = he.Code
			}
			username, _ := c.Get("username").(string)
			rowID, _ := strconv.ParseUint(c.Param("id"), 10, 64)
			var bookID uint64
			if book, ok := c.Get("book").(*models.Book); ok && book != nil {
				bookID = book.ID
			}
			if recordErr := service.Record(tenantID, &models.AuditLog{
				Username: username,
				Action:   c.Request().Method + " " + c.Path(),
				Table:    services.ResourceFromPath(c.Request().URL.Path),
				RowId:    rowID,
				After:    services.RedactedJSON(body, 8000),
				Status:   status,
				IP:       c.RealIP(),
				BookId:   bookID,
			}); recordErr != nil {
				utils.Log("error", "audit: could not record request: "+recordErr.Error())
			}
			return err
		}
	}
}
