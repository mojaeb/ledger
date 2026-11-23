package services

import (
	"goledger/commons"
	"goledger/goledger-core/database"
	"goledger/goledger-core/models"
	"goledger/helpers"
	"goledger/utils"
	"gorm.io/gorm"
)

type TransactionService struct {
	DB *gorm.DB
}

func NewTransactionService(db *gorm.DB) *TransactionService {
	if db == nil {
		dbTmp, err := database.GetConnection()
		if err != nil {
			utils.Log("error", err.Error())
		} else {
			db = dbTmp

		}
	}
	return &TransactionService{DB: db}
}

// save given transaction into database .
func (ts *TransactionService) Create(transaction models.Transaction) int {

	db := ts.DB
	err1 := db.Create(&transaction)

	// check response .
	if err1 != nil {
		utils.Log("error", err1.Error)
		return 0
	}
	return int(transaction.ID)
}

// This function finds Transactions by given id and returns funded Transaction
func (ts *TransactionService) FindById(id uint, tenantId int) *models.Transaction {
	db := ts.DB
	transaction := models.Transaction{}
	db.Where("id=? AND tenant_id=?", id, tenantId).Find(&transaction)
	return &transaction
}

// remove Transaction from database by given Transaction id
func (ts *TransactionService) DeleteById(id uint, tenantId int) int {
	db := ts.DB
	query := db.Where("id=? AND tenant_id=?", id, tenantId).Delete(models.Transaction{})
	return int(query.RowsAffected)
}

// This function returns array of Transactions
func (ts *TransactionService) FindAll(tenantId int, page uint, perPage uint, orderBy *commons.Ordering, filters *[]commons.Filtering) commons.ResultSet {
	params := &helpers.FindAllParams{
		Db:       ts.DB,
		TenantId: tenantId,
		Model:    models.Transaction{},
		OrderBy:  orderBy,
		Filters:  filters,
		Page:     page,
		PerPage:  perPage,
		PreLoads: &[]string{"ExtraAccountId", "Journal", "Account"},
	}
	resultSet := helpers.FindAllGeneric(params)
	return resultSet
}

// update the given Transaction
func (ts *TransactionService) Update(transaction *models.Transaction) int {
	db := ts.DB
	query := db.Where("id=? AND tenant_id=?", transaction.ID, transaction.TenantId)
	query = query.Model(&transaction).Updates(&transaction).Updates(
		// Updating the Boolean fields. this method can set false values for boolean fields .
		map[string]bool{
			"voided":   transaction.Voided,
			"approved": transaction.Approved,
		},
	)

	return int(query.RowsAffected)
}
