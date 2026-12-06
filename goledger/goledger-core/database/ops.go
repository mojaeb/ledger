package database

import (
	"goledger/goledger-core/models"
	"gorm.io/gorm"
)

func MigratePublicTables(db *gorm.DB) error {
	return db.AutoMigrate(
		&models.Tenant{},
		&models.Member{},
		&models.TenantMember{},
		&models.LoginLog{},
	)
}

func EnsureReorderFunction(db *gorm.DB) error {
	return db.Exec(ReorderFuncStr).Error
}
