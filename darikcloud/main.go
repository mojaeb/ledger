package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"darikcloud/auth"
	"darikcloud/config"
	"darikcloud/db"
	"darikcloud/handlers/api"
	"darikcloud/handlers/web"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

func main() {
	migrateOnly := flag.Bool("migrate-legacy", false, "import data from legacy C# SQLite and exit")
	legacyPath := flag.String("legacy-db", "", "path to legacy app.db (default from env/config)")
	flag.Parse()

	cfg := config.Load()
	if *legacyPath != "" {
		cfg.LegacyDBPath = *legacyPath
	}

	gdb, err := db.Connect(cfg.DatabasePath)
	if err != nil {
		log.Fatal(err)
	}
	if err := db.SeedIfEmpty(gdb); err != nil {
		log.Fatal(err)
	}

	if *migrateOnly || os.Getenv("MIGRATE_LEGACY") == "1" {
		msg, err := db.ImportLegacy(gdb, cfg.LegacyDBPath)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(msg)
		if *migrateOnly {
			return
		}
	} else if _, err := os.Stat(cfg.LegacyDBPath); err == nil {
		// Auto-import once if destination has no businesses but legacy exists.
		var count int64
		_ = gdb.Table("Businesses").Count(&count)
		if count == 0 {
			if msg, err := db.ImportLegacy(gdb, cfg.LegacyDBPath); err != nil {
				log.Printf("legacy import skipped: %v", err)
			} else {
				log.Println(msg)
			}
		}
	}

	if err := db.SeedDemoBusiness(gdb, "demo"); err != nil {
		log.Printf("demo seed: %v", err)
	}

	renderer, err := web.NewRenderer(web.TemplatesGlob())
	if err != nil {
		log.Fatal(err)
	}

	secrets := cfg.AuthSecrets()
	e := echo.New()
	e.Renderer = renderer
	e.HideBanner = true
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())
	e.Use(middleware.CORS())
	e.Use(auth.Optional(secrets...))

	e.Static("/sp-admin2", filepath.Join(cfg.StaticDir, "sp-admin2"))
	e.Static("/lib", filepath.Join(cfg.StaticDir, "lib"))
	e.Static("/css", filepath.Join(cfg.StaticDir, "css"))
	e.Static("/js", filepath.Join(cfg.StaticDir, "js"))
	e.File("/favicon.ico", filepath.Join(cfg.StaticDir, "favicon.ico"))

	webH := &web.Handler{DB: gdb, Cfg: cfg}
	apiH := &api.Handler{DB: gdb, Cfg: cfg}

	e.GET("/", webH.Home)
	e.GET("/login", webH.LoginPage)
	e.POST("/login", webH.LoginPost)
	e.GET("/logout", webH.Logout)

	client := e.Group("/client", auth.Middleware(secrets...))
	client.GET("", webH.ClientHome)
	client.GET("/", webH.ClientHome)

	admin := e.Group("/admin", auth.Middleware(secrets...), auth.RequireRole("darikcloud_admin"))
	admin.GET("", webH.AdminDashboard)
	admin.GET("/", webH.AdminDashboard)

	admin.GET("/plans", webH.PlansIndex)
	admin.GET("/plans/create", webH.PlansCreateGet)
	admin.POST("/plans", webH.PlansCreatePost)
	admin.GET("/plans/:id/edit", webH.PlansEditGet)
	admin.POST("/plans/:id", webH.PlansEditPost)
	admin.GET("/plans/:id/delete", webH.PlansDeleteGet)
	admin.POST("/plans/:id/delete", webH.PlansDeletePost)

	admin.GET("/business-types", webH.BusinessTypesIndex)
	admin.GET("/business-types/create", webH.BusinessTypesCreateGet)
	admin.POST("/business-types", webH.BusinessTypesCreatePost)
	admin.GET("/business-types/:id/edit", webH.BusinessTypesEditGet)
	admin.POST("/business-types/:id", webH.BusinessTypesEditPost)
	admin.GET("/business-types/:id/delete", webH.BusinessTypesDeleteGet)
	admin.POST("/business-types/:id/delete", webH.BusinessTypesDeletePost)

	admin.GET("/businesses", webH.BusinessesIndex)
	admin.GET("/businesses/create", webH.BusinessesCreateGet)
	admin.POST("/businesses", webH.BusinessesCreatePost)
	admin.GET("/businesses/:id", webH.BusinessesDetails)
	admin.GET("/businesses/:id/edit", webH.BusinessesEditGet)
	admin.POST("/businesses/:id", webH.BusinessesEditPost)
	admin.GET("/businesses/:id/delete", webH.BusinessesDeleteGet)
	admin.POST("/businesses/:id/delete", webH.BusinessesDeletePost)

	apiGroup := e.Group("/api")
	apiGroup.GET("/identity", apiH.SearchIdentity, auth.Middleware(secrets...))

	bizAPI := apiGroup.Group("/Businesses", auth.Middleware(secrets...))
	bizAPI.GET("/by-user", apiH.GetBusinessesByUser)
	bizAPI.GET("", apiH.ListBusinesses, auth.RequireRole("darikcloud_admin"))
	bizAPI.GET("/:id", apiH.GetBusiness, auth.RequireRole("darikcloud_admin"))
	bizAPI.POST("", apiH.CreateBusiness, auth.RequireRole("darikcloud_admin"))
	bizAPI.PUT("/:id", apiH.UpdateBusiness, auth.RequireRole("darikcloud_admin"))
	bizAPI.DELETE("/:id", apiH.DeleteBusiness, auth.RequireRole("darikcloud_admin"))

	bizAPI2 := apiGroup.Group("/businesses", auth.Middleware(secrets...))
	bizAPI2.GET("/by-user", apiH.GetBusinessesByUser)
	bizAPI2.GET("", apiH.ListBusinesses, auth.RequireRole("darikcloud_admin"))
	bizAPI2.GET("/:id", apiH.GetBusiness, auth.RequireRole("darikcloud_admin"))
	bizAPI2.POST("", apiH.CreateBusiness, auth.RequireRole("darikcloud_admin"))
	bizAPI2.PUT("/:id", apiH.UpdateBusiness, auth.RequireRole("darikcloud_admin"))
	bizAPI2.DELETE("/:id", apiH.DeleteBusiness, auth.RequireRole("darikcloud_admin"))

	e.HTTPErrorHandler = func(err error, c echo.Context) {
		if he, ok := err.(*echo.HTTPError); ok && he.Code == http.StatusUnauthorized {
			accept := c.Request().Header.Get("Accept")
			if accept == "" || containsHTML(accept) {
				_ = c.Redirect(http.StatusFound, "/login")
				return
			}
		}
		e.DefaultHTTPErrorHandler(err, c)
	}

	log.Printf("darikcloud listening on :%s (goledger JWT accepted)", cfg.Port)
	log.Fatal(e.Start(":" + cfg.Port))
}

func containsHTML(accept string) bool {
	return accept == "" || accept == "*/*" || strings.Contains(accept, "text/html")
}
