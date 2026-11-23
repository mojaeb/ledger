package database

//
//import (
//	"../models"
//	"../../utils"
//	"flag"
//	"fmt"
//)
//
//func getModels() []interface{} {
//	entities := []interface{}{
//		models.Member{},
//		models.Account{},
//		models.AccountGroup{},
//		models.BankTransaction{},
//		models.Book{},
//		models.ExtraAccountId{},
//		models.History{},
//		models.Journal{},
//		models.Payment{},
//		models.PaymentType{},
//		models.Permission{},
//		models.Role{},
//		models.Setting{},
//		models.Template{},
//		models.Transaction{},
//		models.Department{},
//	}
//	return entities
//}
//
////drop all migration and CreateTables again
//func RefreshMigration() {
//	db, err := GetConnection()
//	defer db.Close()
//	if err != nil {
//		utils.CreateLog("error", err.Error())
//	}
//	for index := range getModels() {
//		db.Debug().DropTableIfExists(getModels()[index]).CreateTable(getModels()[index])
//	}
//	setForeignKeys()
//}
//
////persist all models to database
//func CreateTables() {
//	db, err := GetConnection()
//	defer db.Close()
//	if err != nil {
//		utils.CreateLog("error", err.Error())
//	}
//	for index := range getModels() {
//		db.Debug().CreateTable(getModels()[index])
//	}
//	setForeignKeys()
//}
//
////drop all database tables
//func DropTables() {
//	db, err := GetConnection()
//	if err != nil {
//		utils.CreateLog("error", err.Error())
//	}
//	for index := range getModels() {
//		db.Debug().DropTableIfExists(getModels()[index])
//	}
//	_ = db.Close()
//}
//
////persist all models to database
//func Migrate() {
//	db, err := GetConnection()
//	defer db.Close()
//	if err != nil {
//		utils.CreateLog("error", err.Error())
//	}
//	for index := range getModels() {
//		db.Debug().AutoMigrate(getModels()[index])
//	}
//	setForeignKeys()
//}
//
////CreateTables , refresh and drop database tables by command line boolean flags
////-db_CreateTables Creates database tables, like  *go run api-server.go -db_CreateTables=true*
////-db_drop Drops database tables, like *go run api-server.go -db_drop=true*
////-db_refresh drops  database table and Creates database tables again  ,like *go run api-server.go -db_refresh=true*
//func ProcessMigration() {
//	var refreshMigrationFlag = flag.Bool("db_refresh", false, "refresh database migration")
//	var migrationFlag = flag.Bool("db_migrate", false, "database migration")
//	var tableDropFlag = flag.Bool("db_drop", false, "drop database database")
//	flag.Parse()
//	if *migrationFlag {
//		Migrate()
//	}
//	if *tableDropFlag {
//		DropTables()
//	}
//	if *refreshMigrationFlag {
//		RefreshMigration()
//	}
//}
//
////add models relation
//func setForeignKeys() {
//
//	fmt.Println("set foreign keys started")
//	db, _ := GetConnection()
//	defer db.Close()
//
//	db.Model(&models.Account{}).AddForeignKey("group_id", "account_groups(id)", CASCADE, CASCADE)
//
//	db.Model(models.BankTransaction{}).AddForeignKey(
//		"user_id", "users(id)", CASCADE, CASCADE,
//	).AddForeignKey(
//		"payment_id", "payments(id)", CASCADE, CASCADE)
//
//	db.Model(models.Payment{}).AddForeignKey("user_id", "users(id)", CASCADE, CASCADE).AddForeignKey("payment_type_id", "payment_types(id)", CASCADE, CASCADE).AddForeignKey("bank_transaction_id", "bank_transactions(id)", CASCADE, CASCADE).AddForeignKey("extra_account_id", "extra_accounts(id)", CASCADE, CASCADE).AddForeignKey("book_id", "books(id)", CASCADE, CASCADE)
//
//	db.Model(models.Transaction{}).AddForeignKey("extra_account_id", "extra_accounts(id)", CASCADE, CASCADE).AddForeignKey("book_id", "books(id)", CASCADE, CASCADE).AddForeignKey("journal_id", "journals(id)", CASCADE, CASCADE)
//
//	db.Model(models.Journal{}).AddForeignKey(
//		"original_journal_id", "journals(id)", CASCADE, CASCADE,
//	).AddForeignKey(
//		"book_id", "books(id)", CASCADE, CASCADE,
//	)
//}
