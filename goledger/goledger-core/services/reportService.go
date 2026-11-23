package services

import (
	"bytes"
	"fmt"
	"github.com/360EntSecGroup-Skylar/excelize/v2"
	ptime "github.com/yaa110/go-persian-calendar"
	"goledger/commons"
	"goledger/config"
	"goledger/goledger-core/database"
	"goledger/goledger-core/dtos"
	"goledger/goledger-core/managers"
	"goledger/goledger-core/models"
	"goledger/goledger-core/schemaHelper"
	"goledger/goledger-core/validators"
	"goledger/utils"
	"gorm.io/gorm"
	"math"
	"strconv"
	"strings"
	"time"
)

type ReportService struct {
	DB                         *gorm.DB
	validator                  *validators.JournalValidator
	BalanceSheetReportManager  *managers.BalanceSheetReportManager
	TrialBalanceReportManager  *managers.TrialBalanceReportManager
	IncomeReportManager        *managers.IncomeAndExpenseReportManager
	ProfitAndLossReportManager *managers.ProfitAndLossReportManager
}

func NewReportService(db *gorm.DB) *ReportService {
	if db == nil {
		dbTmp, err := database.GetConnection()
		if err != nil {
			utils.Log("error", err.Error())
		} else {
			db = dbTmp
		}
	}
	reportService := ReportService{
		DB: db,
	}
	reportService.BalanceSheetReportManager = managers.NewBalanceSheetReportManager(db)
	reportService.TrialBalanceReportManager = managers.NewTrialBalanceReportManager(db)
	reportService.IncomeReportManager = managers.NewIncomeAndExpenseReportManager(db)
	reportService.ProfitAndLossReportManager = managers.NewProfitAndLossReportManager(db)

	return &reportService
}

func (service *ReportService) TrialBalance(tenantId int, bookId uint, level uint, from string, to string) ([]dtos.TrialBalanceDTO, error) {

	db := service.DB
	result := make([]dtos.TrialBalanceDTO, 0)
	//bookIdStr := strconv.Itoa(int(bookId))
	accounts := make([]models.Account, 0)
	jointField := "general_account_id"
	if level == 2 {
		jointField = "default_account_id"
	}
	joinStr := fmt.Sprintf(" LEFT JOIN transactions on transactions.%s = accounts.id", jointField)

	selectStr := fmt.Sprintf(`accounts.id, accounts.code, accounts.name, accounts.type,
				COALESCE(SUM(CASE WHEN transactions.book_id = %d  THEN transactions.debit ELSE 0 END )) as sum_debit, 
				COALESCE(SUM(CASE WHEN transactions.book_id = %d  THEN transactions.credit ELSE 0 END )) as sum_credit,  
				COALESCE(SUM(CASE WHEN transactions.book_id = %d  THEN transactions.credit -transactions.debit ELSE 0 END )) as balance `, bookId, bookId, bookId)

	var query = db.Table("accounts").Where("accounts.level = ?", level)
	query = query.Select(selectStr).Joins(joinStr)
	if from != "" {
		query = query.Where("transactions.created_at >= ?", from)
	}
	if to != "" {
		query = query.Where("transactions.created_at <= ?", to)
	}
	query = query.Where(" transactions.deleted_at IS NULL ")
	query = query.Group("accounts.id")
	query.Scan(&result)
	db.Table("accounts").Preload("Parent").Preload("Category").Find(&accounts, "level = ?", level)
	for index, item := range result {
		for _, account := range accounts {
			if item.Id == uint(account.ID) {
				result[index].Account = &account
				break
			}
		}
	}
	return result, nil

}

func generalJournalQuery(service *ReportService, tenantId int, bookId uint, from string, to string, page uint, perPage uint, fromCode int, toCode int, accountId int, extraAccountId int, ordering string, orderBy commons.Ordering, ignorePagination bool, requestHasPaginationParam bool, memoFilterStr string) *commons.ResultSet {

	transactionsTbl := utils.GetTableSchema(int64(tenantId), tables.Transactions)
	accountsTbl := utils.GetTableSchema(int64(tenantId), tables.Accounts)
	extraAccountsTbl := utils.GetTableSchema(int64(tenantId), tables.ExtraAccounts)

	canJoinBeforeReminderQueryStr := false
	rows := make([]dtos.GeneralJournalRecordDTO, 0)
	result := &dtos.GeneralJournalDto{}
	resultSet := commons.ResultSet{}
	memoFilterStr = strings.TrimSpace(memoFilterStr)

	db := service.DB
	beforeQuery := db

	if from != "" && to != "" {
		fromDate, _ := time.Parse(config.DateTimeFormat, from)
		toDate, _ := time.Parse(config.DateTimeFormat, to)

		from = fromDate.Format(config.GregorianDateTimeFormat)
		to = toDate.Format(config.GregorianDateTimeFormat)

	}

	groupByColumns := "transactions.debit, transactions.datetime,  transactions.journal_id, accounts.name, accounts.code, general_accounts.name, general_accounts.code,  transactions.meta, transactions.memo, transactions.debit, transactions.credit"

	accountJoinConditionQuery := ""
	beforeReminderTransactionAccount := "default_account_id"

	if accountId != 0 {
		accountService := NewAccountService(db)
		ac := accountService.FindById(uint64(accountId), tenantId)
		if ac.ID != 0 {
			result.Account = ac
			if ac.IsRoot {
				accountJoinConditionQuery = "transactions.general_account_id=?"
				beforeReminderTransactionAccount = "general_account_id"
			} else {
				accountJoinConditionQuery = "transactions.default_account_id=?"
				beforeReminderTransactionAccount = "default_account_id"
			}
		}
	}

	selectQuery := "transactions.datetime as transaction_date, " +
		"transactions.journal_id, " +
		"accounts.name as account_name, " +
		"accounts.code as account_code, " +
		"accounts.id as account_id, " +
		"general_accounts.name as general_account_name, " +
		"general_accounts.code as general_account_code, " +
		"general_accounts.id as general_account_id, " +
		"transactions.meta, " +
		"transactions.memo as description, " +
		"transactions.debit , " +
		"transactions.credit," +
		" sum(transactions.credit - transactions.debit) over (order by transactions.datetime,transactions.id asc rows between unbounded preceding and current row) "

	beforeReminderQueryStr := fmt.Sprintf("(SELECT COALESCE((SUM(credit) - SUM(debit)),0) AS beforeReminder  FROM %s WHERE (book_id = %d) ", transactionsTbl, bookId)

	if accountId != 0 {
		beforeReminderQueryStr += fmt.Sprintf("AND (%s=%d) ", beforeReminderTransactionAccount, accountId)
	}

	if from != "" && to != "" {
		beforeReminderQueryStr += fmt.Sprintf(" AND (datetime<'%s')", from)
		canJoinBeforeReminderQueryStr = true
	}

	if extraAccountId != 0 {
		beforeReminderQueryStr += fmt.Sprintf("AND (extra_account_id=%d)", extraAccountId)
	}

	if fromCode != 0 {
		beforeReminderQueryStr += fmt.Sprintf(" AND (journal_id < %d)", fromCode)
		canJoinBeforeReminderQueryStr = true
	}

	if canJoinBeforeReminderQueryStr && memoFilterStr != "" {
		beforeReminderQueryStr += fmt.Sprintf("  AND (memo like '%s%s%s')", "%", memoFilterStr, "%")
	}

	beforeReminderQueryStr += " and deleted_at IS NULL)"

	if canJoinBeforeReminderQueryStr {
		selectQuery += fmt.Sprintf(" + %s AS reminder ", beforeReminderQueryStr)
	} else {
		selectQuery += " AS reminder "
	}

	if extraAccountId != 0 {
		selectQuery = selectQuery +
			", extra_accounts.name as extra_account_name ," +
			"extra_accounts.code as extra_account_code," +
			"extra_accounts.id as extra_account_id"
		groupByColumns += ",extra_account_name,extra_account_code"

	}

	query := db.Table(fmt.Sprintf("%s transactions", transactionsTbl)).
		Joins(fmt.Sprintf("left join %s as accounts on accounts.id = transactions.default_account_id", accountsTbl)).
		Joins(fmt.Sprintf("left join %s as general_accounts on general_accounts.id = transactions.general_account_id", accountsTbl))

	totalQuery := db.Table(fmt.Sprintf("%s transactions", transactionsTbl)).
		Select("sum(transactions.debit) as debit, sum(transactions.credit) as credit")

	beforeQuery = db.Table(fmt.Sprintf("%s transactions", transactionsTbl)).
		Select("sum(transactions.debit) as debit, sum(transactions.credit) as credit,sum(transactions.credit)  - sum(transactions.debit) as reminder")

	if from != "" && to != "" {
		query = query.Where("transactions.datetime::date  >= ? AND transactions.datetime::date <= ?", from, to)
		totalQuery = totalQuery.Where("transactions.datetime::date >= ? AND transactions.datetime::date <=?", from, to)
		beforeQuery = beforeQuery.Where("transactions.datetime::date < ?", from)
	}

	if extraAccountId != 0 {
		query = query.Joins(fmt.Sprintf(" join %s extra_accounts on extra_accounts.id=transactions.extra_account_id AND transactions.extra_account_id=?", extraAccountsTbl), extraAccountId)
		beforeQuery = beforeQuery.Where("transactions.extra_account_id=?", extraAccountId)
		totalQuery = totalQuery.Where("transactions.extra_account_id=?", extraAccountId)
	}

	if bookId > 0 {
		query = query.Where("book_id = ?", bookId)
		totalQuery = totalQuery.Where("book_id = ?", bookId)
		beforeQuery = beforeQuery.Where("transactions.book_id = ?", bookId)
	}

	if fromCode != 0 {
		totalQuery = totalQuery.Where("transactions.journal_id >= ?", fromCode)
		query = query.Where("transactions.journal_id >= ?", fromCode)
		beforeQuery = beforeQuery.Where("transactions.journal_id < ?", fromCode)
	}

	if toCode != 0 {
		totalQuery = totalQuery.Where("transactions.journal_id <= ?", toCode)
		query = query.Where("transactions.journal_id <= ?", toCode)
		//beforeQuery = beforeQuery.Where("transactions.journal_id <= ?", toCode)
	}

	if accountJoinConditionQuery != "" {
		query = query.Where(accountJoinConditionQuery, accountId)
		totalQuery = totalQuery.Where(accountJoinConditionQuery, accountId)
		beforeQuery = beforeQuery.Where(accountJoinConditionQuery, accountId)
	}
	beforeQuery = beforeQuery.Where(" transactions.deleted_at IS NULL ")
	if (fromCode != 0) || (from != "" && to != "") {
		beforeQuery = beforeQuery.Scan(&result.Before)
	}

	if memoFilterStr != "" {
		totalQuery = totalQuery.Where("transactions.memo LIKE ?", fmt.Sprintf("%s%s%s", "%", memoFilterStr, "%"))
		query = query.Where("transactions.memo LIKE ?", fmt.Sprintf("%s%s%s", "%", memoFilterStr, "%"))
	}

	query = query.Where(" transactions.deleted_at IS NULL ")
	totalQuery = totalQuery.Where(" transactions.deleted_at IS NULL ")

	totalQuery.Scan(&result.Total)

	var totalRecountCount int64
	query.Count(&totalRecountCount)
	var p = commons.Pagination{}
	var pagination = p.Paginate(uint(totalRecountCount), perPage, page)

	if page > 0 && perPage > 0 && ignorePagination == false {
		query = query.Offset(int(pagination.GetOffset())).Limit(int(pagination.PerPage))
		resultSet.Pagination = &p
	}

	query = query.Select(selectQuery)

	if accountId != 0 || extraAccountId != 0 {
		query = query.Order("transactions.datetime,transactions.id asc")
	}

	if accountId == 0 && orderBy.FieldName != "" {
		query = query.Order(orderBy.FieldName + " " + orderBy.Sort)
	}

	query.Scan(&rows)
	result.Total.Debit += result.Before.Debit
	result.Total.Credit += result.Before.Credit

	result.Total.Reminder = result.Total.Credit - result.Total.Debit
	result.Rows = rows
	resultSet.Pagination = pagination
	resultSet.Data = result

	if query.Error != nil {
		utils.Log("error", query.Error)
	}

	return &resultSet
}

/**
Get General Journal Report
*/
func (service *ReportService) GeneralJournal(tenantId int, bookId uint, from string, to string, page uint, perPage uint, fromCode int, toCode int, accountId int, extraAccountId int, ordering string, orderBy commons.Ordering, ignorePagination bool, requestHasPaginationParam bool, memoFilterStr string) *commons.ResultSet {

	result := generalJournalQuery(service, tenantId, bookId, from, to, page, perPage, fromCode, toCode, accountId, extraAccountId, ordering, orderBy, ignorePagination, requestHasPaginationParam, memoFilterStr)
	return result

}

func (service *ReportService) GeneralJournalExcel(tenantId int, bookId uint, from string, to string, fromCode int, toCode int, accountId int, extraAccountId int, ordering string, orderBy commons.Ordering, ignorePagination bool, requestHasPaginationParam bool, memoFilterStr string) (*bytes.Buffer, error) {
	resultSet := generalJournalQuery(service, tenantId, bookId, from, to, 0, 0, fromCode, toCode, accountId, extraAccountId, ordering, orderBy, ignorePagination, requestHasPaginationParam, memoFilterStr)
	data := resultSet.Data.(*dtos.GeneralJournalDto)
	result := data.Rows

	f := excelize.NewFile()
	sheetName := "report"
	f.DeleteSheet("Sheet1")
	// Create a new sheet.
	sheetIndex := f.NewSheet(sheetName)
	f.SetActiveSheet(sheetIndex)

	cols := []string{
		"TransactionDate",
		"JournalId",
		"AccountName",
		"AccountCode",
		"GeneralAccountName",
		"GeneralAccountCode",
		"ExtraAccountName",
		"ExtraAccountCode",
		"Description",
		"Debit",
		"Credit",
	}

	for _, col := range cols {
		f.InsertCol(sheetName, col)
	}

	err := f.InsertRow(sheetName, 1)
	if err != nil {
		return nil, err
	}

	err = f.SetSheetRow(sheetName, "A1", &cols)
	if err != nil {
		return nil, err
	}

	for index, record := range result {
		err := f.InsertRow(sheetName, index+2)
		if err != nil {
			return nil, err
		}

		err = f.SetSheetRow(sheetName, "A"+strconv.Itoa(index+2), &[]interface{}{
			record.TransactionDate.Format("2006-01-02"),
			record.JournalId,
			record.AccountName,
			record.AccountCode,
			record.GeneralAccountCode,
			record.GeneralAccountName,
			record.ExtraAccountCode,
			record.ExtraAccountName,
			record.Description,
			record.Debit,
			record.Credit,
		})

		if err != nil {
			return nil, err
		}
	}

	buffer, err := f.WriteToBuffer()
	if err != nil {
		return nil, err
	}
	return buffer, nil

}

func (service *ReportService) SummaryJournalReport(
	input dtos.SummaryJournalInput) (*dtos.SummaryJournal, error) {

	output := &dtos.SummaryJournal{}
	query := `
			select 
				a.id as account_id, 
				a.code as account_code,
				a.name as account_name,
				sum(t.debit) as debit, 
				sum(t.credit) as credit 
			from "accounts" a 
			right join "transactions" t on a.id = t.general_account_id  
			where t.deleted_at is null and book_id = @BookId and (t.datetime::date >= @FromDate and t.datetime::date <= @ToDate)
			group by a.id, a.code, a.name;
		`
	tx := schemaHelper.Start(service.DB, int64(input.TenantId))
	var bookName string
	err := tx.Model(&models.Book{}).Where("id = ?", input.BookId).Pluck("Name", &bookName).Error
	if err != nil {
		utils.Log("error", err.Error())
		schemaHelper.Rollback(tx)
		return nil, err
	}
	var transactions []dtos.SummaryJournalTransaction
	err = tx.Raw(query, input).Scan(&transactions).Error
	if err != nil {
		utils.Log("error", err.Error())
		schemaHelper.Rollback(tx)
		return nil, err
	}
	schemaHelper.Commit(tx)
	output.FromDate = input.FromDate
	output.ToDate = input.ToDate
	output.BookName = bookName
	output.BookId = input.BookId
	output.Transactions = transactions
	return output, nil
}

func (service *ReportService) ExtraAccountSummaryReport(
	input dtos.ExtraAccountSummaryReportInput) (*dtos.ExtraAccountSummaryReportOutput, error) {
	output := &dtos.ExtraAccountSummaryReportOutput{}
	query := `
			SELECT a.id as account_id, a.code as account_code, a.name as account_name, sum(t.debit) as debit, 
				sum(t.credit) as credit, (sum(t.credit) -  sum(t.debit) ) as balance
			from transactions t 
			left JOIN accounts a on a.id = t.default_account_id 
		`
	whereQuery := ` where a.deleted_at is null and t.deleted_at is null and t.book_id = @BookId and t.extra_account_id= @ExtraAccountId`
	dateRangeQuery := ` and t.datetime::date >= @FromDate and t.datetime::date <= @ToDate `
	groupByQuery := ` group by a.id, a.code, a.name `
	tx := schemaHelper.Start(service.DB, int64(input.TenantId))

	query += whereQuery
	if input.FromDate != nil && input.ToDate != nil && !input.FromDate.IsZero() && !input.ToDate.IsZero() {
		query += dateRangeQuery
	}
	query += groupByQuery

	var records []dtos.ExtraAccountSummaryReportRecord

	err := tx.Raw(query, input).Scan(&records).Error
	if err != nil {
		utils.Log("error", err.Error())
		schemaHelper.Rollback(tx)
		return nil, err
	}
	schemaHelper.Commit(tx)
	if records != nil {
		output.TotalBalance = 0.00
		output.TotalDebit = 0.00
		output.TotalCredit = 0.00
		for _, record := range records {

			output.TotalDebit += record.Debit
			output.TotalCredit += record.Credit
		}
		output.TotalBalance = output.TotalCredit - output.TotalDebit
	}
	output.FromDate = input.FromDate
	output.ToDate = input.ToDate
	output.BookId = input.BookId
	output.Records = records
	output.ExtraAccountId = input.ExtraAccountId
	return output, nil
}

// GetExtraAccountSummaryExcelReport generates excel report for extra accountSummary report
func (*ReportService) GetExtraAccountSummaryExcelReport(data *dtos.ExtraAccountSummaryReportOutput) ([]byte, error) {

	f := excelize.NewFile()
	sheetName := "Sheet1"

	// Create a new sheet.
	sheetIndex := f.NewSheet(sheetName)
	f.SetActiveSheet(sheetIndex)

	columns := map[string]interface{}{
		"A1": "کد حساب",
		"B1": "نام حساب",
		"C1": "بدهکار",
		"D1": "بستانکار",
		"E1": "مانده",
	}

	style, err := f.NewStyle(config.ExcelReportHeaderStyle)
	if err == nil {
		f.SetCellStyle(sheetName, "A1", "E1", style)
	}

	for k, v := range columns {
		f.SetCellValue(sheetName, k, v)
	}

	i := 1
	for _, record := range data.Records {

		i++
		result := map[string]interface{}{
			fmt.Sprintf("A%d", i): record.AccountCode,
			fmt.Sprintf("B%d", i): record.AccountName,
			fmt.Sprintf("C%d", i): record.Debit,
			fmt.Sprintf("D%d", i): record.Credit,
			fmt.Sprintf("E%d", i): record.Balance,
		}

		for k, v := range result {
			f.SetCellValue(sheetName, k, v)
		}
	}

	utils.SetExcelCellWidth(f, sheetName)

	buffer, err := f.WriteToBuffer()
	if err != nil {
		utils.Log("error", err.Error())
		return nil, err
	}
	return buffer.Bytes(), nil
}

func (*ReportService) GetTurnoverExcelReport(data *dtos.GeneralJournalDto) ([]byte, error) {

	f := excelize.NewFile()

	sheetName := "Sheet1"

	// Create a new sheet.
	sheetIndex := f.NewSheet(sheetName)
	f.SetActiveSheet(sheetIndex)

	cols := [6]string{
		"تاریخ",
		"شماره سند",
		"شرح",
		"بدهکار",
		"بستانکار",
		"مانده",
	}

	columns := map[string]interface{}{
		"A1": cols[0],
		"B1": cols[1],
		"C1": cols[2],
		"D1": cols[3],
		"E1": cols[4],
		"F1": cols[5],
	}

	style, err := f.NewStyle(config.ExcelReportHeaderStyle)
	if err == nil {
		f.SetCellStyle(sheetName, "A1", "F1", style)
	}

	for k, v := range columns {
		f.SetCellValue(sheetName, k, v)
	}

	i := 1
	for _, row := range data.Rows {
		i++
		result := map[string]interface{}{
			fmt.Sprintf("A%d", i): ptime.New(row.TransactionDate).Format(config.JalaliDateTimeFormat),
			fmt.Sprintf("B%d", i): row.JournalId,
			fmt.Sprintf("C%d", i): row.Description,
			fmt.Sprintf("D%d", i): row.Debit,
			fmt.Sprintf("E%d", i): row.Credit,
			fmt.Sprintf("F%d", i): row.Reminder,
		}

		for k, v := range result {
			f.SetCellValue(sheetName, k, v)
		}
	}

	utils.SetExcelCellWidth(f, sheetName)

	buffer, err := f.WriteToBuffer()
	if err != nil {
		utils.Log("error", err.Error())
		return nil, err
	}
	return buffer.Bytes(), nil

}

func (*ReportService) GetGeneralJournalExcelReport(data *dtos.GeneralJournalDto) ([]byte, error) {

	f := excelize.NewFile()

	sheetName := "Sheet1"

	// Create a new sheet.
	sheetIndex := f.NewSheet(sheetName)
	f.SetActiveSheet(sheetIndex)

	cols := [5]string{
		"تاریخ",
		"شماره سند",
		"شرح",
		"بدهکار",
		"بستانکار",
	}

	columns := map[string]interface{}{
		"A1": cols[0],
		"B1": cols[1],
		"C1": cols[2],
		"D1": cols[3],
		"E1": cols[4],
	}

	style, err := f.NewStyle(config.ExcelReportHeaderStyle)
	if err == nil {
		f.SetCellStyle(sheetName, "A1", "F1", style)
	}

	for k, v := range columns {
		f.SetCellValue(sheetName, k, v)
	}

	i := 1
	for _, row := range data.Rows {
		i++
		result := map[string]interface{}{
			fmt.Sprintf("A%d", i): ptime.New(row.TransactionDate).Format(config.JalaliDateTimeFormat),
			fmt.Sprintf("B%d", i): row.JournalId,
			fmt.Sprintf("C%d", i): row.Description,
			fmt.Sprintf("D%d", i): row.Debit,
			fmt.Sprintf("E%d", i): row.Credit,
		}

		for k, v := range result {
			f.SetCellValue(sheetName, k, v)
		}
	}

	utils.SetExcelCellWidth(f, sheetName)

	buffer, err := f.WriteToBuffer()
	if err != nil {
		return nil, err
	}
	return buffer.Bytes(), nil

}

func (*ReportService) GenerateTrialBalanceExcelReport(dto dtos.TrialBalanceReportDTO, level int, id int) ([]byte, error) {

	f := excelize.NewFile()
	sheetName := "report"
	f.DeleteSheet("Sheet1")
	// Create a new sheet.
	sheetIndex := f.NewSheet(sheetName)
	f.SetActiveSheet(sheetIndex)

	cols := []string{
		"کد حساب",
		"نام حساب",
		"گردش بدهکار",
		"گردش بستانکار",
		"مانده بدهکار",
		"مانده بستانکار",
	}

	if dto.IsSixColumn {
		cols = append(cols, "گردش بدهکار(ابتدای دوره)", "گردش بستانکار(ابتدای دوره)")
	}

	style, err := f.NewStyle(config.ExcelReportHeaderStyle)
	if err == nil {
		f.SetCellStyle(sheetName, "A1", "F1", style)
	}

	for _, col := range cols {
		f.InsertCol(sheetName, col)
	}

	err = f.SetSheetRow(sheetName, "A1", &cols)
	if err != nil {
		return nil, err
	}

	rowIdx := 1
	for _, record := range dto.Accounts {

		rowIdx++
		var debitBalanceStr = ""
		var creditBalance float64
		if record.Balance < 0 {
			debitBalanceStr = fmt.Sprintf("(%2.f)", math.Abs(record.Balance))

		} else {

			creditBalance = record.Balance
		}

		result := map[string]interface{}{
			fmt.Sprintf("A%d", rowIdx): record.AccountCode,
			fmt.Sprintf("B%d", rowIdx): record.AccountName,
			fmt.Sprintf("C%d", rowIdx): record.Debits,
			fmt.Sprintf("D%d", rowIdx): record.Credits,
			fmt.Sprintf("E%d", rowIdx): debitBalanceStr,
			fmt.Sprintf("F%d", rowIdx): creditBalance,
		}

		if dto.IsSixColumn {
			result[fmt.Sprintf("G%d", rowIdx)] = record.OpeningDebits
			result[fmt.Sprintf("H%d", rowIdx)] = record.OpeningCredits
		}

		for k, v := range result {
			f.SetCellValue(sheetName, k, v)
		}
	}

	utils.SetExcelCellWidth(f, sheetName)

	buffer, err := f.WriteToBuffer()

	if err != nil {
		return nil, err
	}

	return buffer.Bytes(), nil
}
