package database

import (
	"goledger/config"
	"goledger/utils"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"log"
	"os"
	"strconv"
	"time"
)

var newLogger = logger.New(
	log.New(os.Stdout, "\r\n", log.LstdFlags), // io writer
	logger.Config{
		SlowThreshold: time.Second,   // Slow SQL threshold
		LogLevel:      logger.Silent, // Log level
		Colorful:      true,          // Disable color
	},
)

var DB *gorm.DB

//it returns new gorm, database connection
func GetConnection(configuration ...config.AppConfig) (*gorm.DB, error) {

	var connectionString string
	if configuration != nil {
		_config := &configuration[0]
		connectionString = getDBConnectionString(_config)
	} else {
		c := appConfig()
		connectionString = getDBConnectionString(c)
	}

	connection, err := gorm.Open(postgres.New(postgres.Config{
		DSN:                  connectionString,
		PreferSimpleProtocol: true,
	}), &gorm.Config{
		Logger:                                   newLogger,
		SkipDefaultTransaction:                   true,
		DisableForeignKeyConstraintWhenMigrating: true,
		PrepareStmt:                              false,
	})

	if err != nil {
		utils.Log("error", err.Error())
		return nil, err
	}
	sqlDB, err := connection.DB()
	if err != nil {
		utils.Log("error", err.Error())
		return nil, err
	}

	// SetMaxIdleConns sets the maximum number of connections in the idle connection pool.
	sqlDB.SetMaxIdleConns(35)

	// SetMaxOpenConns sets the maximum number of open connections to the database.
	sqlDB.SetMaxOpenConns(25)

	// SetConnMaxLifetime sets the maximum amount of time a connection may be reused.
	sqlDB.SetConnMaxLifetime(5 * time.Minute)

	isDebug, err := strconv.ParseBool(utils.GetEnvProperty("DB_DEBUG_MODE", nil))

	if err == nil && isDebug {
		DB = connection.Debug()
		return DB, nil
	} else {
		DB = connection
		return DB, nil
	}
}

//it returns new gorm, database connection
func GetConnectionForSchema(schema string) (*gorm.DB, error) {

	connection, err := gorm.Open(postgres.Open(getConnectionStringWithSchema(schema)), &gorm.Config{
		DisableForeignKeyConstraintWhenMigrating: true,
		Logger:                                   newLogger,
		SkipDefaultTransaction:                   true,
		PrepareStmt:                              false,
	})
	if err != nil {
		utils.Log("error", err.Error())
		return nil, err
	}
	sqlDB, err := connection.DB()
	if err != nil {
		utils.Log("error", err.Error())
		return nil, err
	}

	// SetMaxIdleConns sets the maximum number of connections in the idle connection pool.
	sqlDB.SetMaxIdleConns(25)

	// SetMaxOpenConns sets the maximum number of open connections to the database.
	sqlDB.SetMaxOpenConns(25)

	// SetConnMaxLifetime sets the maximum amount of time a connection may be reused.
	sqlDB.SetConnMaxLifetime(5 * time.Minute)
	isDebug, err := strconv.ParseBool(utils.GetEnvProperty("DB_DEBUG_MODE", nil))

	if err == nil && isDebug {
		return connection.Debug(), nil
	} else {
		return connection, nil
	}
}
