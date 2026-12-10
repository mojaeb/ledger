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

// UtilitiesController serves reminders, notes, user settings/dashboard and backups.
type UtilitiesController struct {
	reminders *services.ReminderService
	userData  *services.UserDataService
	backups   *services.BackupService
}

func (c *UtilitiesController) Initialize(reminders, notes, settings, dashboard, backups *echo.Group, db *gorm.DB) {
	c.reminders = services.NewReminderService(db)
	c.userData = services.NewUserDataService(db)
	c.backups = services.NewBackupService(db)
	reminders.GET("", c.listReminders)
	reminders.POST("/:id/done", c.reminderDone)
	reminders.POST("/:id/snooze", c.reminderSnooze)
	notes.GET("", c.listNotes)
	notes.POST("", c.saveNote)
	notes.PUT("/:id", c.saveNote)
	notes.DELETE("/:id", c.deleteNote)
	settings.GET("", c.listSettings)
	settings.PUT("/:key", c.setSetting)
	dashboard.GET("", c.getDashboard)
	dashboard.PUT("", c.setDashboard)
	backups.GET("", c.listBackups)
	backups.POST("", c.createBackup)
	backups.GET("/:name/download", c.downloadBackup)
	backups.DELETE("/:name", c.deleteBackup)
	backups.POST("/retention", c.retention)
	backups.POST("/:name/restore", c.restoreBackup)
}

func utilContext(ctx echo.Context) (int64, uint64, string, error) {
	tenantID, err := utils.ConvertInterfaceToInt(ctx.Get(tenantIdHeader))
	if err != nil {
		return 0, 0, "", errors.New("invalid tenant")
	}
	username, _ := ctx.Get("username").(string)
	var bookID uint64
	if book, ok := ctx.Get("book").(*models.Book); ok && book != nil {
		bookID = book.ID
	}
	return tenantID, bookID, username, nil
}

func utilError(ctx echo.Context, err error) error {
	switch {
	case errors.Is(err, gorm.ErrRecordNotFound), errors.Is(err, services.ErrBackupNotFound):
		return ctx.JSON(http.StatusNotFound, map[string]string{"error": err.Error()})
	case errors.Is(err, services.ErrInvalidReminder), errors.Is(err, services.ErrInvalidUserData), errors.Is(err, services.ErrBackupNotAllowed), errors.Is(err, services.ErrRestoreNotConfirmed):
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	case errors.Is(err, services.ErrBackupTool):
		return ctx.JSON(http.StatusServiceUnavailable, map[string]string{"error": err.Error()})
	}
	return ctx.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
}

func requireBook(ctx echo.Context, bookID uint64) bool {
	if bookID == 0 {
		_ = ctx.JSON(http.StatusBadRequest, map[string]string{"error": "invalid book"})
		return false
	}
	return true
}

func utilID(ctx echo.Context) (uint64, bool) {
	id, err := strconv.ParseUint(ctx.Param("id"), 10, 64)
	if err != nil || id == 0 {
		_ = ctx.JSON(http.StatusBadRequest, map[string]string{"error": "invalid id"})
		return 0, false
	}
	return id, true
}

// @Summary My reminders (cheques, installments, notes); they are generated on demand
// @Tags Utilities
// @Produce json
// @Param X-TenantID header int true "Tenant ID"
// @Param days_before query int false "Look ahead this many days (default 7)"
// @Success 200 {array} models.Reminder
// @Router /reminders [get]
// @Security OAuth2Password
func (c *UtilitiesController) listReminders(ctx echo.Context) error {
	tenantID, bookID, username, err := utilContext(ctx)
	if err != nil || !requireBook(ctx, bookID) {
		if err != nil {
			return ctx.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
		}
		return nil
	}
	window := services.DefaultReminderWindow()
	if days, err := strconv.Atoi(ctx.QueryParam("days_before")); err == nil && days >= 0 && days <= 365 {
		window.DaysBefore = days
	} else if settings, err := c.userData.ListSettings(tenantID, username); err == nil {
		// the user's saved preference "reminder_days_before" applies when the request does not say
		if days, err := strconv.Atoi(settings["reminder_days_before"]); err == nil && days >= 0 && days <= 365 {
			window.DaysBefore = days
		}
	}
	list, err := c.reminders.List(tenantID, bookID, username, time.Now(), window)
	if err != nil {
		return utilError(ctx, err)
	}
	return ctx.JSON(http.StatusOK, list)
}

// @Summary Mark a reminder as done
// @Tags Utilities
// @Param X-TenantID header int true "Tenant ID"
// @Param id path int true "Reminder ID"
// @Success 204
// @Router /reminders/{id}/done [post]
// @Security OAuth2Password
func (c *UtilitiesController) reminderDone(ctx echo.Context) error {
	tenantID, bookID, username, err := utilContext(ctx)
	if err != nil || !requireBook(ctx, bookID) {
		if err != nil {
			return ctx.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
		}
		return nil
	}
	id, ok := utilID(ctx)
	if !ok {
		return nil
	}
	if err := c.reminders.MarkDone(tenantID, bookID, username, id); err != nil {
		return utilError(ctx, err)
	}
	return ctx.NoContent(http.StatusNoContent)
}

// @Summary Snooze a reminder until a time in the future
// @Tags Utilities
// @Accept json
// @Param X-TenantID header int true "Tenant ID"
// @Param id path int true "Reminder ID"
// @Param request body map[string]interface{} true "until (RFC 3339)"
// @Success 204
// @Router /reminders/{id}/snooze [post]
// @Security OAuth2Password
func (c *UtilitiesController) reminderSnooze(ctx echo.Context) error {
	tenantID, bookID, username, err := utilContext(ctx)
	if err != nil || !requireBook(ctx, bookID) {
		if err != nil {
			return ctx.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
		}
		return nil
	}
	id, ok := utilID(ctx)
	if !ok {
		return nil
	}
	var request struct {
		Until time.Time `json:"until"`
	}
	if err := ctx.Bind(&request); err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request"})
	}
	if err := c.reminders.Snooze(tenantID, bookID, username, id, request.Until, time.Now()); err != nil {
		return utilError(ctx, err)
	}
	return ctx.NoContent(http.StatusNoContent)
}

// @Summary My notes
// @Tags Utilities
// @Produce json
// @Param X-TenantID header int true "Tenant ID"
// @Param include_done query bool false "Include finished notes"
// @Success 200 {array} models.Note
// @Router /notes [get]
// @Security OAuth2Password
func (c *UtilitiesController) listNotes(ctx echo.Context) error {
	tenantID, bookID, username, err := utilContext(ctx)
	if err != nil || !requireBook(ctx, bookID) {
		if err != nil {
			return ctx.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
		}
		return nil
	}
	includeDone, _ := strconv.ParseBool(ctx.QueryParam("include_done"))
	notes, err := c.userData.ListNotes(tenantID, bookID, username, includeDone)
	if err != nil {
		return utilError(ctx, err)
	}
	return ctx.JSON(http.StatusOK, notes)
}

// @Summary Create or update one of my notes
// @Tags Utilities
// @Accept json
// @Produce json
// @Param X-TenantID header int true "Tenant ID"
// @Param note body models.Note true "Note"
// @Success 200 {object} models.Note
// @Router /notes [post]
// @Security OAuth2Password
func (c *UtilitiesController) saveNote(ctx echo.Context) error {
	tenantID, bookID, username, err := utilContext(ctx)
	if err != nil || !requireBook(ctx, bookID) {
		if err != nil {
			return ctx.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
		}
		return nil
	}
	var note models.Note
	if err := ctx.Bind(&note); err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request"})
	}
	if id, err := strconv.ParseUint(ctx.Param("id"), 10, 64); err == nil {
		note.ID = id
	} else {
		note.ID = 0
	}
	if err := c.userData.SaveNote(tenantID, bookID, username, &note); err != nil {
		return utilError(ctx, err)
	}
	return ctx.JSON(http.StatusOK, note)
}

// @Summary Delete one of my notes
// @Tags Utilities
// @Param X-TenantID header int true "Tenant ID"
// @Param id path int true "Note ID"
// @Success 204
// @Router /notes/{id} [delete]
// @Security OAuth2Password
func (c *UtilitiesController) deleteNote(ctx echo.Context) error {
	tenantID, bookID, username, err := utilContext(ctx)
	if err != nil || !requireBook(ctx, bookID) {
		if err != nil {
			return ctx.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
		}
		return nil
	}
	id, ok := utilID(ctx)
	if !ok {
		return nil
	}
	if err := c.userData.DeleteNote(tenantID, bookID, username, id); err != nil {
		return utilError(ctx, err)
	}
	return ctx.NoContent(http.StatusNoContent)
}

// @Summary My preferences
// @Tags Utilities
// @Produce json
// @Param X-TenantID header int true "Tenant ID"
// @Success 200 {object} map[string]string
// @Router /user-settings [get]
// @Security OAuth2Password
func (c *UtilitiesController) listSettings(ctx echo.Context) error {
	tenantID, _, username, err := utilContext(ctx)
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}
	settings, err := c.userData.ListSettings(tenantID, username)
	if err != nil {
		return utilError(ctx, err)
	}
	return ctx.JSON(http.StatusOK, settings)
}

// @Summary Set one preference
// @Tags Utilities
// @Accept json
// @Param X-TenantID header int true "Tenant ID"
// @Param key path string true "Preference key"
// @Param request body map[string]interface{} true "value"
// @Success 204
// @Router /user-settings/{key} [put]
// @Security OAuth2Password
func (c *UtilitiesController) setSetting(ctx echo.Context) error {
	tenantID, _, username, err := utilContext(ctx)
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}
	var request struct {
		Value string `json:"value"`
	}
	if err := ctx.Bind(&request); err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request"})
	}
	if err := c.userData.SetSetting(tenantID, username, ctx.Param("key"), request.Value); err != nil {
		return utilError(ctx, err)
	}
	return ctx.NoContent(http.StatusNoContent)
}

// @Summary My dashboard layout (JSON string, empty when never saved)
// @Tags Utilities
// @Produce json
// @Param X-TenantID header int true "Tenant ID"
// @Success 200 {object} map[string]string
// @Router /user-dashboard [get]
// @Security OAuth2Password
func (c *UtilitiesController) getDashboard(ctx echo.Context) error {
	tenantID, _, username, err := utilContext(ctx)
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}
	layout, err := c.userData.GetDashboard(tenantID, username)
	if err != nil {
		return utilError(ctx, err)
	}
	return ctx.JSON(http.StatusOK, map[string]string{"layout": layout})
}

// @Summary Save my dashboard layout
// @Tags Utilities
// @Accept json
// @Param X-TenantID header int true "Tenant ID"
// @Param request body map[string]interface{} true "layout (a JSON string)"
// @Success 204
// @Router /user-dashboard [put]
// @Security OAuth2Password
func (c *UtilitiesController) setDashboard(ctx echo.Context) error {
	tenantID, _, username, err := utilContext(ctx)
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}
	var request struct {
		Layout string `json:"layout"`
	}
	if err := ctx.Bind(&request); err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request"})
	}
	if err := c.userData.SetDashboard(tenantID, username, request.Layout); err != nil {
		return utilError(ctx, err)
	}
	return ctx.NoContent(http.StatusNoContent)
}

// @Summary List backups of this company
// @Tags Utilities
// @Produce json
// @Param X-TenantID header int true "Tenant ID"
// @Success 200 {array} models.BackupFile
// @Router /backups [get]
// @Security OAuth2Password
func (c *UtilitiesController) listBackups(ctx echo.Context) error {
	tenantID, _, _, err := utilContext(ctx)
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}
	files, err := c.backups.List(tenantID)
	if err != nil {
		return utilError(ctx, err)
	}
	return ctx.JSON(http.StatusOK, files)
}

// @Summary Create a backup now (pg_dump of this company's schema)
// @Tags Utilities
// @Produce json
// @Param X-TenantID header int true "Tenant ID"
// @Success 201 {object} models.BackupFile
// @Router /backups [post]
// @Security OAuth2Password
func (c *UtilitiesController) createBackup(ctx echo.Context) error {
	tenantID, _, _, err := utilContext(ctx)
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}
	record, err := c.backups.Create(tenantID, "manual")
	if err != nil {
		return utilError(ctx, err)
	}
	return ctx.JSON(http.StatusCreated, record)
}

// @Summary Download a backup file
// @Tags Utilities
// @Produce application/octet-stream
// @Param X-TenantID header int true "Tenant ID"
// @Param name path string true "Backup file name"
// @Success 200 {file} file
// @Router /backups/{name}/download [get]
// @Security OAuth2Password
func (c *UtilitiesController) downloadBackup(ctx echo.Context) error {
	tenantID, _, _, err := utilContext(ctx)
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}
	path, err := c.backups.FilePath(tenantID, ctx.Param("name"))
	if err != nil {
		return utilError(ctx, err)
	}
	return ctx.Attachment(path, ctx.Param("name"))
}

// @Summary Delete a backup file
// @Tags Utilities
// @Param X-TenantID header int true "Tenant ID"
// @Param name path string true "Backup file name"
// @Success 204
// @Router /backups/{name} [delete]
// @Security OAuth2Password
func (c *UtilitiesController) deleteBackup(ctx echo.Context) error {
	tenantID, _, _, err := utilContext(ctx)
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}
	if err := c.backups.Delete(tenantID, ctx.Param("name")); err != nil {
		return utilError(ctx, err)
	}
	return ctx.NoContent(http.StatusNoContent)
}

// @Summary Apply the retention policy: keep the newest keep_last files and everything newer than keep_days
// @Tags Utilities
// @Accept json
// @Produce json
// @Param X-TenantID header int true "Tenant ID"
// @Param request body map[string]interface{} true "keep_last and keep_days"
// @Success 200 {object} map[string]interface{}
// @Router /backups/retention [post]
// @Security OAuth2Password
func (c *UtilitiesController) retention(ctx echo.Context) error {
	tenantID, _, _, err := utilContext(ctx)
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}
	var request struct {
		KeepLast int `json:"keep_last"`
		KeepDays int `json:"keep_days"`
	}
	if err := ctx.Bind(&request); err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request"})
	}
	removed, err := c.backups.ApplyRetention(tenantID, request.KeepLast, request.KeepDays, time.Now())
	if err != nil {
		return utilError(ctx, err)
	}
	return ctx.JSON(http.StatusOK, map[string]interface{}{"removed": removed})
}

// @Summary Restore a backup (destructive): takes a safety backup first and runs in a single transaction
// @Tags Utilities
// @Accept json
// @Produce json
// @Param X-TenantID header int true "Tenant ID"
// @Param name path string true "Backup file name"
// @Param request body map[string]interface{} true "confirm: repeat the backup file name"
// @Success 200 {object} map[string]string
// @Router /backups/{name}/restore [post]
// @Security OAuth2Password
func (c *UtilitiesController) restoreBackup(ctx echo.Context) error {
	tenantID, _, _, err := utilContext(ctx)
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}
	var request struct {
		Confirm string `json:"confirm"`
	}
	if err := ctx.Bind(&request); err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request"})
	}
	safety, err := c.backups.Restore(tenantID, ctx.Param("name"), request.Confirm)
	if err != nil {
		if safety != "" {
			return ctx.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error(), "safety_backup": safety})
		}
		return utilError(ctx, err)
	}
	return ctx.JSON(http.StatusOK, map[string]string{"restored": ctx.Param("name"), "safety_backup": safety})
}

// @Summary Phone numbers of persons (from their addresses), searchable by name, code or number
// @Tags Utilities
// @Produce json
// @Param X-TenantID header int true "Tenant ID"
// @Param q query string false "Search text"
// @Success 200 {array} services.PhoneBookEntry
// @Router /phonebook [get]
// @Security OAuth2Password
func (c *UtilitiesController) PhoneBook(ctx echo.Context) error {
	tenantID, _, _, err := utilContext(ctx)
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}
	page, _ := strconv.Atoi(ctx.QueryParam("page"))
	perPage, _ := strconv.Atoi(ctx.QueryParam("per_page"))
	entries, err := c.userData.PhoneBook(tenantID, ctx.QueryParam("q"), page, perPage)
	if err != nil {
		return utilError(ctx, err)
	}
	return ctx.JSON(http.StatusOK, entries)
}
