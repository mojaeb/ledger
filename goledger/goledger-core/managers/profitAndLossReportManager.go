package managers

import (
	"fmt"
	"goledger/goledger-core/database"
	"goledger/goledger-core/dtos"
	"goledger/goledger-core/enums"
	"goledger/goledger-core/models"
	"goledger/goledger-core/schemaHelper"
	"goledger/utils"
	"gorm.io/gorm"
	"math"
)

type ProfitAndLossReportManager struct {
	DB     *gorm.DB
	Tenant *models.Tenant
}

func NewProfitAndLossReportManager(db *gorm.DB) *ProfitAndLossReportManager {
	if db == nil {
		dbTmp, err := database.GetConnection()
		if err != nil {
			utils.Log("error", err.Error())
		} else {
			db = dbTmp
		}
	}

	return &ProfitAndLossReportManager{DB: db}
}

func (manager *ProfitAndLossReportManager) GetReport(tenantId uint64, bookId uint64) *dtos.ProfitAndLossDTO {

	agGroupEnums := enums.AccountTypes()

	profitAndLossDto := dtos.ProfitAndLossDTO{}

	// get income account types profit and los report .
	manager.getAccountReports(tenantId, bookId, agGroupEnums.Income).Scan(&profitAndLossDto.Incomes)
	// get expenses account type profit and los report .
	manager.getAccountReports(tenantId, bookId, agGroupEnums.Expense).Scan(&profitAndLossDto.Expenses)

	for _, expenses := range profitAndLossDto.Expenses {
		profitAndLossDto.ExpensesTotal += expenses.Balance
	}

	for _, incomes := range profitAndLossDto.Incomes {
		profitAndLossDto.IncomesTotal += incomes.Balance
	}

	tax := manager.getTaxBalance(tenantId, bookId)

	profitAndLossDto.TaxTotal = tax

	profitAndLossDto.ResultBeforeTax = profitAndLossDto.IncomesTotal - math.Abs(profitAndLossDto.ExpensesTotal)

	profitAndLossDto.ResultAfterTax = profitAndLossDto.ResultBeforeTax - (math.Abs(tax))

	return &profitAndLossDto
}

func (manager *ProfitAndLossReportManager) getAccountReports(tenantId uint64, bookId uint64, accountType string) *gorm.DB {

	accountsTbl := utils.GetTableSchema(int64(tenantId), tables.Accounts)
	transactionsTbl := utils.GetTableSchema(int64(tenantId), tables.Transactions)

	db := manager.DB
	query := db.Table(fmt.Sprintf("%s a", accountsTbl)).Select("a.name AS account_name,a.code AS account_code,SUM(t.credit) - SUM(t.debit) AS balance")
	query = query.Joins(fmt.Sprintf("JOIN %s t ON a.id = t.default_account_id AND a.type = ?", transactionsTbl), accountType)
	query = query.Where("t.book_id=?", bookId)
	query = query.Group("account_code,account_name")
	query = query.Where(" t.deleted_at IS NULL ")
	return query
}

func (manager *ProfitAndLossReportManager) getTaxBalance(tenantId uint64, bookId uint64) float64 {

	tx := schemaHelper.Start(manager.DB, int64(tenantId))

	var result float64
	var setting models.Setting

	err := tx.Model(&models.Setting{}).First(&setting).Error
	if err != nil {
		utils.Log("error", err.Error())
		schemaHelper.Rollback(tx)
		return 0
	}

	taxAccount := models.Account{}

	err = tx.Model(&models.Account{}).Where("code=?", setting.TaxAccountCode).Find(&taxAccount).Error
	if err != nil {
		utils.Log("error", err.Error())
		schemaHelper.Rollback(tx)
		return 0
	}

	err = tx.Model(&models.Transaction{}).Select("COALESCE(SUM(credit), 0) - COALESCE(SUM(debit), 0)").Where("default_account_id=? and deleted_at IS NULL and book_id=?", taxAccount.ID, bookId).Row().Scan(&result)
	if err != nil {
		utils.Log("error", err.Error())
		schemaHelper.Rollback(tx)
		return 0
	}
	schemaHelper.Commit(tx)
	return result
}
