package api

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"darikcloud/config"
	"darikcloud/models"

	"github.com/labstack/echo/v4"
	"gorm.io/gorm"
)

type Handler struct {
	DB  *gorm.DB
	Cfg config.Config
}

func (h *Handler) GetBusinessesByUser(c echo.Context) error {
	username := strings.TrimSpace(c.QueryParam("username"))
	if username == "" {
		if u, ok := c.Get("username").(string); ok {
			username = u
		}
	}
	if username == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"message": "username is required"})
	}

	var rows []models.BusinessUser
	if err := h.DB.Preload("Business").
		Where("LOWER(Username) = ?", strings.ToLower(username)).
		Find(&rows).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"message": err.Error()})
	}

	base := strings.TrimRight(h.Cfg.CloudLedgerAPI, "/")
	out := make([]models.BusinessByUserDTO, 0, len(rows))
	for _, row := range rows {
		if row.Business == nil {
			continue
		}
		out = append(out, models.BusinessByUserDTO{
			ID:          row.Business.ID,
			Name:        row.Business.Name,
			Description: row.Business.Description,
			ServerURL:   base + "/" + row.Business.ServerPath,
		})
	}
	return c.JSON(http.StatusOK, models.BusinessByUserCollection{
		Total:      int64(len(out)),
		Collection: out,
	})
}

func (h *Handler) ListBusinesses(c echo.Context) error {
	var items []models.Business
	if err := h.DB.Find(&items).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"message": err.Error()})
	}
	return c.JSON(http.StatusOK, items)
}

func (h *Handler) GetBusiness(c echo.Context) error {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"message": "invalid id"})
	}
	var item models.Business
	if err := h.DB.First(&item, id).Error; err != nil {
		return c.JSON(http.StatusNotFound, map[string]string{"message": "not found"})
	}
	return c.JSON(http.StatusOK, item)
}

func (h *Handler) CreateBusiness(c echo.Context) error {
	var item models.Business
	if err := c.Bind(&item); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"message": err.Error()})
	}
	if err := h.DB.Create(&item).Error; err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"message": err.Error()})
	}
	return c.JSON(http.StatusCreated, item)
}

func (h *Handler) UpdateBusiness(c echo.Context) error {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"message": "invalid id"})
	}
	var item models.Business
	if err := c.Bind(&item); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"message": err.Error()})
	}
	if id != item.ID {
		return c.JSON(http.StatusBadRequest, map[string]string{"message": "id mismatch"})
	}
	if err := h.DB.Save(&item).Error; err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"message": err.Error()})
	}
	return c.NoContent(http.StatusNoContent)
}

func (h *Handler) DeleteBusiness(c echo.Context) error {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"message": "invalid id"})
	}
	var item models.Business
	if err := h.DB.First(&item, id).Error; err != nil {
		return c.JSON(http.StatusNotFound, map[string]string{"message": "not found"})
	}
	if err := h.DB.Delete(&item).Error; err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"message": err.Error()})
	}
	return c.JSON(http.StatusOK, item)
}

func (h *Handler) SearchIdentity(c echo.Context) error {
	filter := c.QueryParam("filter")
	limit := c.QueryParam("limit")
	if limit == "" {
		limit = "10"
	}
	offset := c.QueryParam("offset")
	if offset == "" {
		offset = "0"
	}

	empty := models.IdentityUserSearchResult{Collection: []models.IdentityUserDTO{}}

	// Local fallback users for offline/dev when IdentityServer is unavailable.
	if filter != "" {
		local := []models.IdentityUserDTO{
			{UserName: "iman", Name: "Iman", Email: "iman@local"},
			{UserName: "admin", Name: "Admin", Email: "admin@local"},
		}
		matched := make([]models.IdentityUserDTO, 0)
		q := strings.ToLower(filter)
		for _, u := range local {
			if strings.Contains(strings.ToLower(u.UserName), q) || strings.Contains(strings.ToLower(u.Name), q) {
				matched = append(matched, u)
			}
		}
		if len(matched) > 0 {
			return c.JSON(http.StatusOK, models.IdentityUserSearchResult{Total: len(matched), Collection: matched})
		}
	}

	apiURL := fmt.Sprintf("%s/admin/users?limit=%s&offset=%s&search=%s&stamp=%f",
		strings.TrimRight(h.Cfg.IdentityAPIBase, "/"),
		url.QueryEscape(limit),
		url.QueryEscape(offset),
		url.QueryEscape(filter),
		float64(time.Now().UnixNano())/1e9,
	)

	req, err := http.NewRequest(http.MethodGet, apiURL, nil)
	if err != nil {
		return c.JSON(http.StatusOK, empty)
	}
	auth := c.Request().Header.Get("Authorization")
	if auth != "" {
		req.Header.Set("Authorization", auth)
	}
	client := &http.Client{Timeout: 8 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return c.JSON(http.StatusOK, empty)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	var result models.IdentityUserSearchResult
	if err := json.Unmarshal(body, &result); err != nil {
		return c.JSON(http.StatusOK, empty)
	}
	if result.Collection == nil {
		result.Collection = []models.IdentityUserDTO{}
	}
	return c.JSON(http.StatusOK, result)
}
