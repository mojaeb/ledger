package config

import (
	"os"
	"strconv"
)

type Config struct {
	Port             string
	DatabasePath     string
	JWTSecret        string
	GoLedgerJWTSecret string
	AdminUser        string
	AdminPass        string
	CloudLedgerAPI   string
	CloudLedgerApp   string
	IdentityAPIBase  string
	StaticDir        string
	LegacyDBPath     string
}

func Load() Config {
	return Config{
		Port:              getenv("PORT", "8080"),
		DatabasePath:      getenv("DATABASE_PATH", "app.db"),
		JWTSecret:         getenv("JWT_SECRET", "darikcloud-dev-secret-change-me"),
		GoLedgerJWTSecret: getenv("GOLEDGER_JWT_SECRET", "goledger-dev-secret"),
		AdminUser:         getenv("ADMIN_USER", "admin"),
		AdminPass:         getenv("ADMIN_PASS", "admin123"),
		CloudLedgerAPI:    getenv("CLOUD_LEDGER_API", "http://127.0.0.1:9693"),
		CloudLedgerApp:    getenv("CLOUD_LEDGER_APP", "http://127.0.0.1:5175"),
		IdentityAPIBase:   getenv("IDENTITY_API_BASE", "https://api.accounts.dariksoft.com"),
		StaticDir:         getenv("STATIC_DIR", "../darikcloud-web/wwwroot"),
		LegacyDBPath:      getenv("LEGACY_DB_PATH", "../darikcloud-web/app.db"),
	}
}

func (c Config) AuthSecrets() []string {
	return []string{c.JWTSecret, c.GoLedgerJWTSecret}
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getenvBool(key string, fallback bool) bool {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	b, err := strconv.ParseBool(v)
	if err != nil {
		return fallback
	}
	return b
}
