package database

import (
	"fmt"
	"goledger/config"
	"goledger/utils"
	"strings"
)

// return database connection string per DB_ENGINE property in .env file or OS environment variables
func getDBConnectionString(c *config.AppConfig) string {
	dbConfig := appConfig().Database
	if c != nil {
		dbConfig = c.Database
	}
	switch strings.TrimSpace(dbConfig.Engine) {

	case "postgres":
		connectionString := fmt.Sprintf(
			"host=%s port=%s user=%s dbname=%s sslmode=%s",
			dbConfig.Host, dbConfig.Port, dbConfig.User, dbConfig.DbName, dbConfig.SSLMode,
		)
		if dbConfig.Password != "" {
			connectionString += fmt.Sprintf(" password=%s", dbConfig.Password)
		}
		return connectionString

	case "mysql":
		return fmt.Sprintf(
			"%s:%s@tcp(%s:%s)/%s?charset=utf8mb4,utf8&parseTime=True",
			dbConfig.User, dbConfig.Password, dbConfig.Host, dbConfig.Port, dbConfig.DbName,
		)

	case "mssql":
		return fmt.Sprintf("sqlserver://%s:%s@%s:%s?database=%s",
			dbConfig.User, dbConfig.Password, dbConfig.Host, dbConfig.Port, dbConfig.DbName,
		)

	default:
		return fmt.Sprintf(
			//set default ConnectionString to postgresql
			"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
			dbConfig.Host, dbConfig.Port, dbConfig.User, dbConfig.Password, dbConfig.DbName, dbConfig.SSLMode,
		)

	}
}

func getConnectionStringWithSchema(schema string) string {
	dbConfig := appConfig().Database
	connectionString := fmt.Sprintf(
		"host=%s port=%s user=%s dbname=%s sslmode=%s search_path=%s",
		dbConfig.Host, dbConfig.Port, dbConfig.User, dbConfig.DbName, dbConfig.SSLMode, schema,
	)
	if dbConfig.Password != "" {
		connectionString += fmt.Sprintf(" password=%s", dbConfig.Password)
	}
	return connectionString
}

// get database configuration properties from .env file or OS environment variables and set to AppConfig.DataBase
func appConfig() *config.AppConfig {
	appConfig := &config.AppConfig{}
	dbConfig := &appConfig.Database
	dbConfig.Host = utils.GetEnvProperty("DB_HOST", nil)
	dbConfig.Engine = utils.GetEnvProperty("DB_ENGINE", nil)
	dbConfig.DbName = utils.GetEnvProperty("DB_NAME", nil)
	dbConfig.User = utils.GetEnvProperty("DB_USER", nil)
	dbConfig.Password = utils.GetEnvProperty("DB_PASSWORD", nil)
	dbConfig.Port = utils.GetEnvProperty("DB_PORT", nil)
	dbConfig.SSLMode = utils.GetEnvProperty("DB_SSL_MODE", nil)
	return appConfig
}
