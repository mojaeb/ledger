package services

import (
	"fmt"
	"goledger/goledger-core/database"
	"goledger/goledger-core/models"
	"goledger/queries"
	"goledger/utils"
	"gorm.io/gorm"
)

func MigrateAll(db *gorm.DB) error {
	if err := database.MigratePublicTables(db); err != nil {
		utils.Log("error", err.Error())
		return err
	}
	if err := database.EnsureReorderFunction(db); err != nil {
		utils.Log("error", err.Error())
		return err
	}

	var tenants []models.Tenant
	if err := db.Model(&models.Tenant{}).Find(&tenants).Error; err != nil {
		utils.Log("error", err.Error())
		return err
	}

	for _, tenant := range tenants {
		schema := utils.GetSchema(tenant.TenantId)
		if err := db.Exec(fmt.Sprintf(queries.CreateSchemaQuery, schema)).Error; err != nil {
			utils.Log("error", err.Error())
			return err
		}
		if err := InitMigrations(tenant, db); err != nil {
			utils.Log("error", err.Error())
			return err
		}
	}
	return nil
}
