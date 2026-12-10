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
		&models.Order{}, &models.OrderLine{}, &models.OrderInvoice{}, &models.PrintTemplate{},
		&models.PaymentAllocation{}, &models.BankFee{}, &models.ChequePrintTemplate{}, &models.PosDevice{}, &models.PosSettlement{},
		&models.WarehouseTransfer{}, &models.WarehouseTransferLine{}, &models.Consignment{}, &models.ConsignmentLine{}, &models.StockTake{}, &models.StockTakeLine{}, &models.BarcodeTemplate{},
		&models.InstallmentContract{}, &models.InstallmentItem{}, &models.InstallmentPayment{},
		&models.PeriodLock{}, &models.ReconciliationRun{}, &models.ReconciliationIssue{},
		&models.SavedReport{},
		&models.Reminder{}, &models.Note{}, &models.UserSetting{}, &models.UserDashboard{}, &models.BackupFile{},
		&models.AuditLog{}, &models.MemberLimit{},
		&models.ProductionFormulaGroup{}, &models.ProductionFormula{}, &models.ProductionFormulaItem{}, &models.ProductionOrder{}, &models.ProductionOrderItem{},
		&models.AssetGroup{}, &models.AssetDepreciationRate{}, &models.FixedAsset{}, &models.AssetDepreciation{}, &models.AssetMaintenance{}, &models.AssetDisposal{},
		&models.Employee{}, &models.EmploymentContract{}, &models.PayrollParam{}, &models.TaxBracket{}, &models.PayItem{}, &models.AttendanceRecord{}, &models.BonusPenalty{}, &models.PayrollRun{}, &models.Payslip{}, &models.PayslipLine{},
	}
	for _, model := range migrations {
		if err := session.AutoMigrate(model); err != nil {
			utils.Log("error", err.Error())
			session.Rollback()
			return err
		}
	}
	// Root person groups have no parent. Keep this nullable for tenant schemas
	// created by older migrations that marked parent_id NOT NULL.
	if err := session.Exec("ALTER TABLE person_groups ALTER COLUMN parent_id DROP NOT NULL").Error; err != nil {
		session.Rollback()
		return err
	}
	// Unused cheque leaves do not reference a cheque. Older tenant schemas
	// may still have the column as NOT NULL from an earlier model version.
	if err := session.Exec("ALTER TABLE cheque_leafs ALTER COLUMN cheque_id DROP NOT NULL").Error; err != nil {
		session.Rollback()
		return err
	}

	if err := session.Exec("set search_path to public").Error; err != nil {
		session.Rollback()
		return err
	}
	return session.Commit().Error
}
