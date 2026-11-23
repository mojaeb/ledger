package managers

import (
	"fmt"
	"goledger/goledger-core/database"
	"goledger/goledger-core/dtos"
	"goledger/goledger-core/enums"
	"goledger/goledger-core/models"
	"goledger/utils"
	"gorm.io/gorm"
	"time"
)

type IncomeAndExpenseReportManager struct {
	DB *gorm.DB
}

func NewIncomeAndExpenseReportManager(db *gorm.DB) *IncomeAndExpenseReportManager {
	if db == nil {
		dbTmp, err := database.GetConnection()
		if err != nil {
			utils.Log("error", err.Error())
		} else {
			db = dbTmp
		}
	}

	return &IncomeAndExpenseReportManager{DB: db}
}

const (
	incomeReportColumns = " a.name  as account_name,a.code as account_code ,sum(t.credit)-sum(t.debit) as balance"
	payable             = 0
	receivable          = 1
)

var (
	accountTypes = enums.AccountTypes()
)

func (irm *IncomeAndExpenseReportManager) GetIncomeReport(input *dtos.IncomeReportInput, dto *dtos.InComeExpenseReportDTO) *dtos.InComeExpenseReportDTO {
	incomeReports := irm.getIncomeAndExpenseReport(irm.DB, input, accountTypes.Income)
	incomeReports.Scan(&dto.Incomes)
	return dto

}

func (irm *IncomeAndExpenseReportManager) GetExpenseReport(input *dtos.IncomeReportInput, dto *dtos.InComeExpenseReportDTO) *dtos.InComeExpenseReportDTO {

	incomeReports := irm.getIncomeAndExpenseReport(irm.DB, input, accountTypes.Expense)
	incomeReports.Scan(&dto.Expenses)
	return dto

}

func (irm *IncomeAndExpenseReportManager) getIncomeAndExpenseReport(db *gorm.DB, input *dtos.IncomeReportInput, accountType string) *gorm.DB {

	result := dtos.InComeExpenseReportDTO{}

	accountsTbl := utils.GetTableSchema(int64(input.TenantId), tables.Accounts)
	transactionsTbl := utils.GetTableSchema(int64(input.TenantId), tables.Transactions)

	query := db.Table(fmt.Sprintf("%s a", accountsTbl)).Select(incomeReportColumns)

	query = query.Joins(fmt.Sprintf("JOIN %s t ON t.default_account_id = a.id and t.book_id = ?", transactionsTbl), input.BookId)

	query = query.Where("a.type=?", accountType)

	if !input.FromDate.IsZero() {
		query = query.Where("t.datetime >= ?", input.FromDate)
	}

	if !input.ToDate.IsZero() {
		query = query.Where("t.datetime <=?", input.ToDate)
	}
	query = query.Where(" t.deleted_at IS NULL ")
	query = query.Group("account_code,account_name").Scan(&result.Incomes)

	return query
}

func (irm *IncomeAndExpenseReportManager) GetReport(input *dtos.IncomeReportInput) *dtos.InComeExpenseReportDTO {
	result := dtos.InComeExpenseReportDTO{}
	irm.GetIncomeReport(input, &result)
	irm.GetExpenseReport(input, &result)
	now := time.Now().UTC()
	firstDuration := now.AddDate(0, 0, 30)
	secondDuration := firstDuration.AddDate(0, 0, 30)
	thirdDuration := secondDuration.AddDate(0, 0, 30)

	firstPayable := irm.getPayableAndReceivableReports(input, payable, &now, &firstDuration)
	secondPayable := irm.getPayableAndReceivableReports(input, payable, &firstDuration, &secondDuration)
	thirdPayable := irm.getPayableAndReceivableReports(input, payable, &secondDuration, &thirdDuration)
	forthPayable := irm.getPayableAndReceivableReports(input, payable, &thirdDuration, nil)

	result.Payables = append(result.Payables, firstPayable, secondPayable, thirdPayable, forthPayable)

	firstReceivable := irm.getPayableAndReceivableReports(input, receivable, &now, &firstDuration)
	secondReceivable := irm.getPayableAndReceivableReports(input, receivable, &firstDuration, &secondDuration)
	thirdReceivable := irm.getPayableAndReceivableReports(input, receivable, &secondDuration, &thirdDuration)
	forthReceivable := irm.getPayableAndReceivableReports(input, receivable, &thirdDuration, nil)

	result.Receivables = append(result.Receivables, firstReceivable, secondReceivable, thirdReceivable, forthReceivable)

	return &result
}

func (irm *IncomeAndExpenseReportManager) getPayableAndReceivableReports(input *dtos.IncomeReportInput, groupType int, from *time.Time, to *time.Time) *dtos.ReceivablePayableDTO {

	accountsTbl := utils.GetTableSchema(int64(input.TenantId), tables.Accounts)
	transactionsTbl := utils.GetTableSchema(int64(input.TenantId), tables.Transactions)
	settingsTbl := utils.GetTableSchema(int64(input.TenantId), tables.Settings)

	dto := make([]*dtos.IncomeExpenseDTO, 0)

	result := dtos.ReceivablePayableDTO{
		From: from,
		To:   to,
	}

	settings := models.Setting{}
	parent := models.Account{}
	db := irm.DB
	accountCode := 0
	db.Table(settingsTbl).Find(&settings)

	if groupType == payable {
		accountCode = settings.PayableAccountCode
	} else if groupType == receivable {
		accountCode = settings.ReceivableAccountCode
	}
	var account models.Account
	db.Table(accountsTbl).Where("code=?", accountCode).Find(&account)

	db.Table(accountsTbl).Where("id=?", account.ParentID).Find(&parent)

	query := db.Table(fmt.Sprintf("%s a", accountsTbl)).Select(incomeReportColumns)
	query = query.Joins(fmt.Sprintf("JOIN %s t ON t.default_account_id = a.id and t.book_id = ? ", transactionsTbl), input.BookId)
	query = query.Where("a.parent_id=?", parent.ID)
	query = query.Where(" t.deleted_at IS NULL ")
	if from != nil && to != nil {
		query = query.Where("t.datetime::date BETWEEN ? AND ?", from, to)
	} else {
		query = query.Where("t.datetime::date >=?", from)
	}

	query = query.Group("a.code,a.name")

	query = query.Scan(&dto)

	balance := 0.0

	for x := range dto {
		balance += dto[x].Balance
	}

	result.Balance = balance

	return &result

}
