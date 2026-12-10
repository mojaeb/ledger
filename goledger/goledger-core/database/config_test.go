package database

import (
	"strings"
	"testing"

	"goledger/config"
)

func TestPostgresConnectionStringOmitsEmptyPassword(t *testing.T) {
	appConfig := config.AppConfig{}
	appConfig.Database.Engine = "postgres"
	appConfig.Database.Host = "127.0.0.1"
	appConfig.Database.Port = "55437"
	appConfig.Database.User = "ledger_test"
	appConfig.Database.DbName = "ledger_roadmap_browser"
	appConfig.Database.SSLMode = "disable"

	dsn := getDBConnectionString(&appConfig)
	if strings.Contains(dsn, "password=") {
		t.Fatalf("DSN with an empty password should omit the password field, got %q", dsn)
	}
	if !strings.Contains(dsn, "dbname=ledger_roadmap_browser") {
		t.Fatalf("DSN is missing the database name, got %q", dsn)
	}
}
