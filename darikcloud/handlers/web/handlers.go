package web

import (
	"html/template"
	"io"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"darikcloud/auth"
	"darikcloud/config"
	"darikcloud/models"

	"github.com/labstack/echo/v4"
	"gorm.io/gorm"
)

type Renderer struct {
	templates *template.Template
}

func NewRenderer(glob string) (*Renderer, error) {
	funcs := template.FuncMap{
		"statusName": func(s models.BusinessStatus) string {
			switch s {
			case models.BusinessStatusPending:
				return "PENDING"
			case models.BusinessStatusActive:
				return "ACTIVE"
			case models.BusinessStatusSuspend:
				return "SUSPEND"
			default:
				return strconv.Itoa(int(s))
			}
		},
		"planTypeName": func(p models.PlanType) string {
			if p == models.PlanTypeFeatured {
				return "FEATURED"
			}
			return "NORMAL"
		},
		"formatTime": func(t *time.Time) string {
			if t == nil {
				return ""
			}
			return t.Format("2006-01-02")
		},
		"formatPrice": func(price int) string {
			if price <= 0 {
				return "Free"
			}
			return strconv.Itoa(price) + " Tomans"
		},
		"eq": func(a, b interface{}) bool { return a == b },
		"add": func(a, b int) int { return a + b },
	}
	t, err := template.New("").Funcs(funcs).ParseGlob(glob)
	if err != nil {
		return nil, err
	}
	return &Renderer{templates: t}, nil
}

func (r *Renderer) Render(w io.Writer, name string, data interface{}, c echo.Context) error {
	return r.templates.ExecuteTemplate(w, name, data)
}

type Handler struct {
	DB  *gorm.DB
	Cfg config.Config
}

type pageData map[string]interface{}

func (h *Handler) withUser(c echo.Context, data pageData) pageData {
	if data == nil {
		data = pageData{}
	}
	data["Username"], _ = c.Get("username").(string)
	data["Role"], _ = c.Get("role").(string)
	data["AppURL"] = h.Cfg.CloudLedgerApp
	return data
}

func (h *Handler) Home(c echo.Context) error {
	var plans []models.Plan
	_ = h.DB.Find(&plans).Error
	return c.Render(http.StatusOK, "home.html", h.withUser(c, pageData{
		"Title": "Home",
		"Plans": plans,
	}))
}

func (h *Handler) LoginPage(c echo.Context) error {
	return c.Render(http.StatusOK, "login.html", pageData{"Title": "Login", "Error": ""})
}

func (h *Handler) LoginPost(c echo.Context) error {
	user := strings.TrimSpace(c.FormValue("username"))
	pass := c.FormValue("password")

	role := ""
	redirectTo := "/client"
	if user == h.Cfg.AdminUser && pass == h.Cfg.AdminPass {
		role = "darikcloud_admin"
		redirectTo = "/admin"
	} else if pass != "" {
		var member models.BusinessUser
		err := h.DB.Where("LOWER(Username) = ?", strings.ToLower(user)).First(&member).Error
		if err == nil {
			// Dev-friendly: any existing business member can log in with password == username
			// or shared demo password iman123 / member123
			if pass == user || pass == "iman123" || pass == "member123" {
				role = "client"
				if member.Role != "" {
					role = member.Role
				}
			}
		}
	}

	if role == "" {
		return c.Render(http.StatusUnauthorized, "login.html", pageData{
			"Title": "Login",
			"Error": "نام کاربری یا رمز عبور اشتباه است",
		})
	}

	token, err := auth.IssueToken(h.Cfg.JWTSecret, user, role, 24*time.Hour)
	if err != nil {
		return c.String(http.StatusInternalServerError, err.Error())
	}
	c.SetCookie(&http.Cookie{
		Name:     auth.CookieName,
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   86400,
	})
	if role == "darikcloud_admin" || role == "admin" {
		redirectTo = "/admin"
	}
	return c.Redirect(http.StatusFound, redirectTo)
}

func (h *Handler) Logout(c echo.Context) error {
	c.SetCookie(&http.Cookie{Name: auth.CookieName, Value: "", Path: "/", MaxAge: -1})
	return c.Redirect(http.StatusFound, "/")
}

func (h *Handler) AdminDashboard(c echo.Context) error {
	return c.Render(http.StatusOK, "admin_dashboard.html", h.withUser(c, pageData{"Title": "Dashboard"}))
}

func (h *Handler) ClientHome(c echo.Context) error {
	username, _ := c.Get("username").(string)
	var rows []models.BusinessUser
	_ = h.DB.Preload("Business").Preload("Business.Plan").
		Where("LOWER(Username) = ?", strings.ToLower(username)).
		Find(&rows).Error

	type clientBiz struct {
		ID          int
		Name        string
		Description string
		ServerPath  string
		ServerURL   string
		AppURL      string
		Status      string
	}
	items := make([]clientBiz, 0, len(rows))
	apiBase := strings.TrimRight(h.Cfg.CloudLedgerAPI, "/")
	appBase := strings.TrimRight(h.Cfg.CloudLedgerApp, "/")
	for _, row := range rows {
		if row.Business == nil {
			continue
		}
		items = append(items, clientBiz{
			ID:          row.Business.ID,
			Name:        row.Business.Name,
			Description: row.Business.Description,
			ServerPath:  row.Business.ServerPath,
			ServerURL:   apiBase + "/" + row.Business.ServerPath,
			AppURL:      appBase,
			Status:      statusLabel(row.Business.Status),
		})
	}
	return c.Render(http.StatusOK, "client_home.html", h.withUser(c, pageData{
		"Title": "My Businesses",
		"Items": items,
	}))
}

func statusLabel(s models.BusinessStatus) string {
	switch s {
	case models.BusinessStatusPending:
		return "PENDING"
	case models.BusinessStatusActive:
		return "ACTIVE"
	case models.BusinessStatusSuspend:
		return "SUSPEND"
	default:
		return strconv.Itoa(int(s))
	}
}

// --- Plans ---

func (h *Handler) PlansIndex(c echo.Context) error {
	var items []models.Plan
	_ = h.DB.Find(&items).Error
	return c.Render(http.StatusOK, "plans_index.html", h.withUser(c, pageData{"Title": "Plans", "Items": items}))
}

func (h *Handler) PlansCreateGet(c echo.Context) error {
	return c.Render(http.StatusOK, "plans_form.html", h.withUser(c, pageData{"Title": "Create Plan", "Item": models.Plan{}, "Action": "/admin/plans"}))
}

func (h *Handler) PlansCreatePost(c echo.Context) error {
	item := bindPlan(c)
	if err := h.DB.Create(&item).Error; err != nil {
		return c.String(http.StatusBadRequest, err.Error())
	}
	return c.Redirect(http.StatusFound, "/admin/plans")
}

func (h *Handler) PlansEditGet(c echo.Context) error {
	id, _ := strconv.Atoi(c.Param("id"))
	var item models.Plan
	if err := h.DB.First(&item, id).Error; err != nil {
		return c.String(http.StatusNotFound, "not found")
	}
	return c.Render(http.StatusOK, "plans_form.html", h.withUser(c, pageData{
		"Title": "Edit Plan", "Item": item, "Action": "/admin/plans/" + strconv.Itoa(id),
	}))
}

func (h *Handler) PlansEditPost(c echo.Context) error {
	id, _ := strconv.Atoi(c.Param("id"))
	item := bindPlan(c)
	item.ID = id
	if err := h.DB.Save(&item).Error; err != nil {
		return c.String(http.StatusBadRequest, err.Error())
	}
	return c.Redirect(http.StatusFound, "/admin/plans")
}

func (h *Handler) PlansDeleteGet(c echo.Context) error {
	id, _ := strconv.Atoi(c.Param("id"))
	var item models.Plan
	if err := h.DB.First(&item, id).Error; err != nil {
		return c.String(http.StatusNotFound, "not found")
	}
	return c.Render(http.StatusOK, "plans_delete.html", h.withUser(c, pageData{"Title": "Delete Plan", "Item": item}))
}

func (h *Handler) PlansDeletePost(c echo.Context) error {
	id, _ := strconv.Atoi(c.Param("id"))
	_ = h.DB.Delete(&models.Plan{}, id)
	return c.Redirect(http.StatusFound, "/admin/plans")
}

func bindPlan(c echo.Context) models.Plan {
	price, _ := strconv.Atoi(c.FormValue("price"))
	month, _ := strconv.Atoi(c.FormValue("monthCredit"))
	maxUsers, _ := strconv.Atoi(c.FormValue("maxUserAllowed"))
	pt, _ := strconv.Atoi(c.FormValue("planType"))
	return models.Plan{
		Name:           c.FormValue("name"),
		Description:    c.FormValue("description"),
		Price:          price,
		MonthCredit:    month,
		MaxUserAllowed: maxUsers,
		PLanType:       models.PlanType(pt),
	}
}

// --- Business Types ---

func (h *Handler) BusinessTypesIndex(c echo.Context) error {
	var items []models.BusinessType
	_ = h.DB.Find(&items).Error
	return c.Render(http.StatusOK, "businesstypes_index.html", h.withUser(c, pageData{"Title": "Business Types", "Items": items}))
}

func (h *Handler) BusinessTypesCreateGet(c echo.Context) error {
	return c.Render(http.StatusOK, "businesstypes_form.html", h.withUser(c, pageData{
		"Title": "Create Business Type", "Item": models.BusinessType{}, "Action": "/admin/business-types",
	}))
}

func (h *Handler) BusinessTypesCreatePost(c echo.Context) error {
	item := models.BusinessType{Name: c.FormValue("name"), Description: c.FormValue("description")}
	_ = h.DB.Create(&item)
	return c.Redirect(http.StatusFound, "/admin/business-types")
}

func (h *Handler) BusinessTypesEditGet(c echo.Context) error {
	id, _ := strconv.Atoi(c.Param("id"))
	var item models.BusinessType
	if err := h.DB.First(&item, id).Error; err != nil {
		return c.String(http.StatusNotFound, "not found")
	}
	return c.Render(http.StatusOK, "businesstypes_form.html", h.withUser(c, pageData{
		"Title": "Edit Business Type", "Item": item, "Action": "/admin/business-types/" + strconv.Itoa(id),
	}))
}

func (h *Handler) BusinessTypesEditPost(c echo.Context) error {
	id, _ := strconv.Atoi(c.Param("id"))
	item := models.BusinessType{ID: id, Name: c.FormValue("name"), Description: c.FormValue("description")}
	_ = h.DB.Save(&item)
	return c.Redirect(http.StatusFound, "/admin/business-types")
}

func (h *Handler) BusinessTypesDeleteGet(c echo.Context) error {
	id, _ := strconv.Atoi(c.Param("id"))
	var item models.BusinessType
	if err := h.DB.First(&item, id).Error; err != nil {
		return c.String(http.StatusNotFound, "not found")
	}
	return c.Render(http.StatusOK, "businesstypes_delete.html", h.withUser(c, pageData{"Title": "Delete Business Type", "Item": item}))
}

func (h *Handler) BusinessTypesDeletePost(c echo.Context) error {
	id, _ := strconv.Atoi(c.Param("id"))
	_ = h.DB.Delete(&models.BusinessType{}, id)
	return c.Redirect(http.StatusFound, "/admin/business-types")
}

// --- Businesses ---

func (h *Handler) BusinessesIndex(c echo.Context) error {
	var items []models.Business
	_ = h.DB.Preload("Plan").Preload("BusinessType").Find(&items).Error
	return c.Render(http.StatusOK, "businesses_index.html", h.withUser(c, pageData{"Title": "Businesses", "Items": items}))
}

func (h *Handler) BusinessesCreateGet(c echo.Context) error {
	return c.Render(http.StatusOK, "businesses_form.html", h.withUser(c, h.businessFormData("Create Business", "/admin/businesses", models.Business{})))
}

func (h *Handler) BusinessesCreatePost(c echo.Context) error {
	item := h.bindBusiness(c)
	if err := h.DB.Create(&item).Error; err != nil {
		return c.String(http.StatusBadRequest, err.Error())
	}
	return c.Redirect(http.StatusFound, "/admin/businesses")
}

func (h *Handler) BusinessesEditGet(c echo.Context) error {
	id, _ := strconv.Atoi(c.Param("id"))
	var item models.Business
	if err := h.DB.Preload("Members").Preload("Contacts").First(&item, id).Error; err != nil {
		return c.String(http.StatusNotFound, "not found")
	}
	return c.Render(http.StatusOK, "businesses_form.html", h.withUser(c, h.businessFormData(
		"Edit Business", "/admin/businesses/"+strconv.Itoa(id), item,
	)))
}

func (h *Handler) BusinessesEditPost(c echo.Context) error {
	id, _ := strconv.Atoi(c.Param("id"))
	item := h.bindBusiness(c)
	item.ID = id
	tx := h.DB.Begin()
	_ = tx.Where("business_id = ?", id).Delete(&models.BusinessUser{})
	_ = tx.Where("business_id = ?", id).Delete(&models.Contact{})
	if err := tx.Session(&gorm.Session{FullSaveAssociations: true}).Save(&item).Error; err != nil {
		tx.Rollback()
		return c.String(http.StatusBadRequest, err.Error())
	}
	tx.Commit()
	return c.Redirect(http.StatusFound, "/admin/businesses")
}

func (h *Handler) BusinessesDetails(c echo.Context) error {
	id, _ := strconv.Atoi(c.Param("id"))
	var item models.Business
	if err := h.DB.Preload("Plan").Preload("BusinessType").Preload("Members").First(&item, id).Error; err != nil {
		return c.String(http.StatusNotFound, "not found")
	}
	return c.Render(http.StatusOK, "businesses_details.html", h.withUser(c, pageData{"Title": "Business Details", "Item": item}))
}

func (h *Handler) BusinessesDeleteGet(c echo.Context) error {
	id, _ := strconv.Atoi(c.Param("id"))
	var item models.Business
	if err := h.DB.First(&item, id).Error; err != nil {
		return c.String(http.StatusNotFound, "not found")
	}
	return c.Render(http.StatusOK, "businesses_delete.html", h.withUser(c, pageData{"Title": "Delete Business", "Item": item}))
}

func (h *Handler) BusinessesDeletePost(c echo.Context) error {
	id, _ := strconv.Atoi(c.Param("id"))
	_ = h.DB.Delete(&models.Business{}, id)
	return c.Redirect(http.StatusFound, "/admin/businesses")
}

func (h *Handler) businessFormData(title, action string, item models.Business) pageData {
	var plans []models.Plan
	var types []models.BusinessType
	_ = h.DB.Find(&plans).Error
	_ = h.DB.Find(&types).Error
	return pageData{
		"Title":  title,
		"Action": action,
		"Item":   item,
		"Plans":  plans,
		"Types":  types,
	}
}

func (h *Handler) bindBusiness(c echo.Context) models.Business {
	planID, _ := strconv.Atoi(c.FormValue("planId"))
	typeID, _ := strconv.Atoi(c.FormValue("businessTypeId"))
	status, _ := strconv.Atoi(c.FormValue("status"))
	var start, expire *time.Time
	if v := c.FormValue("startDate"); v != "" {
		if t, err := time.Parse("2006-01-02", v); err == nil {
			start = &t
		}
	}
	if v := c.FormValue("expireDate"); v != "" {
		if t, err := time.Parse("2006-01-02", v); err == nil {
			expire = &t
		}
	}

	item := models.Business{
		Name:              c.FormValue("name"),
		ServerPath:        c.FormValue("serverPath"),
		Description:       c.FormValue("description"),
		StartDate:         start,
		ExpireDate:        expire,
		PlanID:            planID,
		BusinessTypeID:    typeID,
		Status:            models.BusinessStatus(status),
		DockerComposeData: c.FormValue("dockerComposeData"),
	}

	if name := c.FormValue("contactName"); name != "" || c.FormValue("contactPhone") != "" {
		item.Contacts = []models.Contact{{
			Name:    name,
			Phone:   c.FormValue("contactPhone"),
			Mobile:  c.FormValue("contactMobile"),
			Fax:     c.FormValue("contactFax"),
			Address: c.FormValue("contactAddress"),
		}}
	}

	usernames := c.Request().Form["memberUsername"]
	names := c.Request().Form["memberName"]
	emails := c.Request().Form["memberEmail"]
	for i := range usernames {
		m := models.BusinessUser{
			Username:  usernames[i],
			Role:      "Admin",
			IsOwner:   i == 0,
		}
		if i < len(names) {
			m.GivenName = names[i]
		}
		if i < len(emails) {
			m.Email = emails[i]
		}
		item.Members = append(item.Members, m)
	}
	return item
}

func TemplatesGlob() string {
	return filepath.Join("templates", "*.html")
}
