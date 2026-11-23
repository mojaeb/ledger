package services

import (
	"fmt"
	"goledger/goledger-core/models"
	"goledger/utils"
	"gorm.io/gorm"
)

func InitMigrations(tenant models.Tenant, db *gorm.DB) error {
	schemaName := fmt.Sprintf("tenant_%d", tenant.TenantId)
	row := db.Raw("SELECT schema_name FROM information_schema.schemata WHERE schema_name = ?", schemaName).Row()
	if err := row.Scan(&schemaName); err != nil {
		utils.Log("error", err)
		utils.Log("error", fmt.Sprintf("Schema for tenant %d does not exists", tenant.TenantId))
		return err
	}

	session := db.Begin()
	if session.Error != nil {
		return session.Error
	}
	if err := session.Exec(fmt.Sprintf("set search_path to %s", schemaName)).Error; err != nil {
		session.Rollback()
		return err
	}

	// Return the first migration error; otherwise a later successful migration
	// can hide it and commit a partially migrated tenant schema.
	migrations := []interface{}{
		&models.Role{}, &models.AccountGroup{}, &models.ExtraAccountType{}, &models.PersonGroup{},
		&models.PriceLevel{}, &models.ProductPrice{},
		&models.Account{}, &models.Book{}, &models.ExtraAccount{}, &models.PersonRole{}, &models.PersonAddress{}, &models.PersonBankAccount{}, &models.Setting{},
		&models.Template{}, &models.TemplateKey{}, &models.TemplateParameter{},
		&models.UserLog{}, &models.SeedHistory{}, &models.MetaProperties{},
		&models.ExtraAccountTypesAccounts{}, models.Transaction{}, models.Journal{},
		&models.Payment{}, &models.PaymentLine{}, &models.Cheque{}, &models.ChequeHistory{},
		&models.ChequeBook{}, &models.ChequeLeaf{},
		&models.TransferMoney{}, &models.ProductCategory{}, &models.ProductUnit{},
		&models.Tax{}, &models.Product{}, &models.ProductImage{}, &models.Warehouse{},
		&models.InventorySheet{}, &models.InventoryRecord{}, &models.InventorySheetType{},
		&models.InvoiceConfig{}, &models.Invoice{}, &models.InvoiceLine{},
	}
	for _, model := range migrations {
		if err := session.AutoMigrate(model); err != nil {
			utils.Log("error", err.Error())
			session.Rollback()
			return err
		}
	}

	if err := session.Exec("set search_path to public").Error; err != nil {
		session.Rollback()
		return err
	}
	return session.Commit().Error
}
