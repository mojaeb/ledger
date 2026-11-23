package services

//
import (
	"fmt"
	"goledger/goledger-core/models"
	"goledger/utils"
	"gorm.io/gorm"
)

func InitMigrations(tenant models.Tenant, db *gorm.DB) error {

	schemaName := fmt.Sprintf("tenant_%d", tenant.TenantId)
	row := db.Raw("SELECT schema_name FROM information_schema.schemata WHERE schema_name = ?", schemaName).
		Row()
	err := row.Scan(&schemaName)

	if err != nil {
		utils.Log("error", err)
		utils.Log("error", fmt.Sprintf("Schema for tenant %d does not exists", tenant.TenantId))
		return err
	}

	//session := db.Scopes(setSchema(schemaName)).Begin()

	session := db.Begin()
	session = session.Exec(fmt.Sprintf("set search_path to %s", schemaName))

	err = session.AutoMigrate(&models.Role{})
	err = session.AutoMigrate(&models.AccountGroup{})

	err = session.AutoMigrate(&models.ExtraAccountType{})

	err = session.AutoMigrate(&models.Account{})
	err = session.AutoMigrate(&models.Book{})
	err = session.AutoMigrate(&models.ExtraAccount{})
	err = session.AutoMigrate(&models.Setting{})
	err = session.AutoMigrate(&models.Template{})
	err = session.AutoMigrate(&models.TemplateKey{})
	err = session.AutoMigrate(&models.TemplateParameter{})
	err = session.AutoMigrate(&models.UserLog{})
	err = session.AutoMigrate(&models.SeedHistory{})
	err = session.AutoMigrate(&models.MetaProperties{})
	err = session.AutoMigrate(&models.ExtraAccountTypesAccounts{})

	// execute auto migrate to create model's new fields in database .
	err = session.AutoMigrate(models.Transaction{})
	err = session.AutoMigrate(models.Journal{})

	err = session.AutoMigrate(&models.Payment{})
	err = session.AutoMigrate(&models.PaymentLine{})
	err = session.AutoMigrate(&models.Cheque{})
	err = session.AutoMigrate(&models.ChequeHistory{})
	err = session.AutoMigrate(&models.TransferMoney{})

	err = session.AutoMigrate(&models.ProductCategory{})
	err = session.AutoMigrate(&models.ProductUnit{})
	err = session.AutoMigrate(&models.Tax{})
	err = session.AutoMigrate(&models.ProductImage{})
	err = session.AutoMigrate(&models.Product{})

	err = session.AutoMigrate(&models.Warehouse{})
	err = session.AutoMigrate(&models.InventorySheet{})
	err = session.AutoMigrate(&models.InventoryRecord{})
	err = session.AutoMigrate(&models.InventorySheetType{})

	err = session.AutoMigrate(&models.InvoiceConfig{})
	err = session.AutoMigrate(&models.Invoice{})
	err = session.AutoMigrate(&models.InvoiceLine{})

	if err != nil {
		utils.Log("error", err.Error())
		session.Rollback()
		db = db.Exec("set search_path to public")
		return err
	} else {
		//	session.Exec(fmt.Sprintf(queries.ADDTenantIdMemberIdUniqQuery, tables.TenantMembers, tables.TenantMembers))
		session = session.Exec("set search_path to public")
		session.Commit()
		return nil
	}
}
