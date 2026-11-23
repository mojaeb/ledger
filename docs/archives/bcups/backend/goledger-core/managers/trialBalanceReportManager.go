package managers

import (
	"database/sql"
	"fmt"
	"goledger/goledger-core/database"
	"goledger/goledger-core/dtos"
	"goledger/goledger-core/enums"
	"goledger/goledger-core/schemaHelper"
	"goledger/utils"
	"gorm.io/gorm"
)

type TrialBalanceReportManager struct {
	db *gorm.DB
}

func NewTrialBalanceReportManager(db *gorm.DB) *TrialBalanceReportManager {
	if db == nil {
		dbTmp, err := database.GetConnection()
		if err != nil {
			utils.Log("error", err.Error())
		} else {
			db = dbTmp
		}
	}

	return &TrialBalanceReportManager{db: db}
}

const (
	trialBalanceSelectColumnsForAllAccounts = "accounts.code as account_code,accounts.name as account_name , accounts.level as account_level,accounts.id as account_id,accounts.parent_id as parent_id,accounts.group_id as group_id, " +
		"SUM(t.debit) AS debits ,SUM(t.credit) AS credits, SUM(t.credit) - SUM(t.debit) AS balance  "

	trialBalanceSelectColumnsForAllExtraAccounts = "accounts.code as account_code,accounts.name as account_name ,accounts.id as account_id,accounts.extra_account_type_id as group_id, " +
		"SUM(t.debit) AS debits ,SUM(t.credit) AS credits, SUM(t.credit) - SUM(t.debit) AS balance "

	extraAccountsColumns = "accounts.code as account_code,accounts.name as account_name , " +
		"accounts.id as extra_account_id,accounts.extra_account_type_id as group_id," +
		" SUM(t.debit) AS debits ,SUM(t.credit) AS credits, SUM(t.credit) - SUM(t.debit) AS balance  "

	trialBalanceColumnsForAllGroups = "account_groups.id as account_id, account_groups.code as account_code,account_groups.name as account_name,SUM(t.debit) AS debits, SUM(t.credit) AS credits, SUM(t.credit) - sum(t.debit) AS balance "

	trialBalanceGroupByColumns = "accounts.name , accounts.name, accounts.code,accounts.level,accounts.id "
	trialBalanceOrderByColumns = "accounts.code ASC"

	// account levels to filter query
	allGroupsLevel      = 0
	generalAccountLevel = 1
	defaultAccountLevel = 2
	extraAccountLevel   = 3
)

func (tm *TrialBalanceReportManager) GetTrialBalanceReport(input dtos.TrialBalanceReportInput) (*dtos.TrialBalanceReportDTO, error) {

	if input.IsSixColumnReport {

		return tm.getSixColumnTrialBalanceReport(input)
	}

	return tm.getFourColumnTrialBalanceReport(input)
}

// getFourColumnTrialBalanceReport generates trailBalance four column report query
func (tm *TrialBalanceReportManager) getFourColumnTrialBalanceReport(input dtos.TrialBalanceReportInput) (*dtos.TrialBalanceReportDTO, error) {

	trialBalanceReport := dtos.TrialBalanceReportDTO{}
	db := tm.db
	query := tm.db

	transactionsTbl := utils.GetTableSchema(int64(input.TenantId), tables.Transactions)
	extraAccountsTbl := utils.GetTableSchema(int64(input.TenantId), tables.ExtraAccounts)
	extraAccountTypesAccountsTbl := utils.GetTableSchema(int64(input.TenantId), tables.ExtraAccountTypesAccountsRelations)
	journalsTbl := utils.GetTableSchema(int64(input.TenantId), tables.Journals)

	accountJoinField := "default_account_id"
	joinStr := " JOIN "
	mainTable := ""

	requestContainsId := false

	switch input.Level {
	case allGroupsLevel:
		accountJoinField = ""
		break
	case generalAccountLevel:
		accountJoinField = "general_account_id"
		mainTable = fmt.Sprintf("%s accounts", utils.GetTableSchema(int64(input.TenantId), tables.Accounts))
		break

	case defaultAccountLevel:
		accountJoinField = "default_account_id"
		mainTable = fmt.Sprintf("%s accounts", utils.GetTableSchema(int64(input.TenantId), tables.Accounts))
		break

	case extraAccountLevel:
		accountJoinField = "extra_account_id"
		mainTable = fmt.Sprintf("%s accounts", utils.GetTableSchema(int64(input.TenantId), tables.ExtraAccounts))
	}

	if input.ShowAllAccountsBalance {
		if input.Level != 3 {
			joinStr = " Left JOIN "
		} else {
			joinStr = " LEFT OUTER JOIN "
		}
	}

	if input.Id != 0 && input.Level != 0 {

		requestContainsId = true

		if input.Level == generalAccountLevel {

			joinQuery := fmt.Sprintf("%s %s t on accounts.id=t.%s AND t.book_id=%d ", joinStr, transactionsTbl, accountJoinField, input.BookId)
			query = db.Table(mainTable).Select(trialBalanceSelectColumnsForAllAccounts).Joins(joinQuery)
			query = query.Where("accounts.group_id=?", input.Id)
			query = query.Group(trialBalanceGroupByColumns).Order(trialBalanceOrderByColumns)

		} else if input.Level == defaultAccountLevel {

			joinQuery := fmt.Sprintf("%s %s t on accounts.id=t.%s AND t.book_id=%d ", joinStr, transactionsTbl, accountJoinField, input.BookId)
			query = db.Table(mainTable).Select(trialBalanceSelectColumnsForAllAccounts).Joins(joinQuery)
			query = query.Where("accounts.parent_id=?", input.Id)
			query = query.Group(trialBalanceGroupByColumns).Order(trialBalanceOrderByColumns)

		} else if input.Level == extraAccountLevel {

			query = db.Table(fmt.Sprintf("%s accounts", extraAccountsTbl)).Select(extraAccountsColumns).Joins(
				fmt.Sprintf("join %s exa on exa.extra_account_type_id = accounts.extra_account_type_id and exa.account_id=?", extraAccountTypesAccountsTbl), input.Id)
			transactionsJoinQuery := fmt.Sprintf("%s %s t ON t.extra_account_id = accounts.id and t.book_id=?  and t.default_account_id=%d", joinStr, transactionsTbl, input.Id)
			query = query.Joins(transactionsJoinQuery, input.BookId)

			query = query.Group("accounts.name, accounts.code,accounts.id")

			query = query.Order(trialBalanceOrderByColumns)
		}

	}

	if input.Level == allGroupsLevel && requestContainsId == false {

		accountGroupsTbl := utils.GetTableSchema(int64(input.TenantId), tables.AccountGroups)
		accountsTbl := utils.GetTableSchema(int64(input.TenantId), tables.Accounts)

		query = query.Table(accountGroupsTbl).Select(trialBalanceColumnsForAllGroups).Joins(fmt.Sprintf("JOIN  %s accounts ON accounts.group_id=account_groups.id ", accountsTbl))
		joinQuery := fmt.Sprintf("%s %s t ON accounts.id = t.general_account_id AND t.book_id =?", joinStr, transactionsTbl)
		query = query.Joins(joinQuery, input.BookId)
		query = query.Group(" account_groups.name, account_groups.code,account_groups.id").Order(" account_groups.code ASC")

	} else if input.Level == extraAccountLevel && !requestContainsId {

		joinQuery := fmt.Sprintf("%s %s t on accounts.id=t.%s AND t.book_id=%d", joinStr, transactionsTbl, accountJoinField, input.BookId)
		query = db.Table(mainTable).Select(trialBalanceSelectColumnsForAllExtraAccounts).Joins(joinQuery)
		query = query.Group(" accounts.name , accounts.name,accounts.id, accounts.code").Order(trialBalanceOrderByColumns)

	} else if (input.Level == generalAccountLevel || input.Level == defaultAccountLevel) && !requestContainsId {

		joinQuery := fmt.Sprintf("%s %s t on accounts.id=t.%s AND t.book_id=%d", joinStr, transactionsTbl, accountJoinField, input.BookId)
		query = db.Table(mainTable).Select(trialBalanceSelectColumnsForAllAccounts).Joins(joinQuery)
		query = query.Group(trialBalanceGroupByColumns).Order(trialBalanceOrderByColumns)

	}

	if input.IsSixColumnReport {
		query = query.Joins(fmt.Sprintf("JOIN %s ON %s.type=%d and t.journal_id = %s.id", journalsTbl, journalsTbl, enums.JournalTypes().StartJournal, journalsTbl))
	}

	//if input.Level == extraAccountLevel && input.Id > 0 {
	//	query = query.Where("t.default_account_id=?", input.Id)
	//}

	if input.Level == generalAccountLevel || input.Level == defaultAccountLevel {
		query = query.Where("accounts.level=?", input.Level)
	}

	if input.FromAccountCode != nil {
		query = query.Where("accounts.code >=?", input.FromAccountCode)
	}

	if input.ToAccountCode != nil {
		query = query.Where("accounts.code <= ?", input.ToAccountCode)
	}

	if input.FromDate != nil && !input.FromDate.IsZero() {

		query = query.Where("t.datetime::date >=?", input.FromDate)
	}

	if input.ToDate != nil && !input.ToDate.IsZero() {
		query = query.Where("t.datetime::date <= ?", input.ToDate)
	}
	query = query.Where(" t.deleted_at IS NULL and accounts.deleted_at IS NULL ")

	if input.Level == extraAccountLevel && requestContainsId == true {
		query = query.Where(" exa.deleted_at IS NULL ")
	}

	if err := query.Scan(&trialBalanceReport.Accounts).Error; err != nil {

		return nil, err
	}

	params := dtos.TrialBalanceReportInput{
		BookId: input.BookId,
		Level:  input.Level,
		Id:     input.Id,
	}

	trialBalanceReport.Params = params

	debits := 0.0
	credits := 0.0
	totalBalance := 0.0

	for x := range trialBalanceReport.Accounts {
		debits += trialBalanceReport.Accounts[x].Debits
		credits += trialBalanceReport.Accounts[x].Credits
		totalBalance += trialBalanceReport.Accounts[x].Balance
	}

	trialBalanceReport.TotalDebit = debits
	trialBalanceReport.TotalCredit = credits
	trialBalanceReport.Balance = totalBalance

	trialBalanceReport.FromAccountCode = input.FromAccountCode
	trialBalanceReport.ToAccountCode = input.ToAccountCode
	trialBalanceReport.FromDate = input.FromDate
	trialBalanceReport.ToDate = input.ToDate
	trialBalanceReport.IsSixColumn = input.IsSixColumnReport

	return &trialBalanceReport, nil

}

// getSixColumnTrialBalanceReport return six column trialBalance report.
func (tm *TrialBalanceReportManager) getSixColumnTrialBalanceReport(input dtos.TrialBalanceReportInput) (*dtos.TrialBalanceReportDTO, error) {

	db := schemaHelper.Start(tm.db, int64(input.TenantId))

	trialBalanceReport := dtos.TrialBalanceReportDTO{}

	accountJoinStr := ""
	accountLevel := 1
	if input.Level == defaultAccountLevel {
		accountJoinStr = "default_account_id "
		accountLevel = 2
	} else {
		accountJoinStr = "general_account_id"
		accountLevel = 1
	}

	//	fromDateQueryStr := ""
	//	toDateQueryStr := ""

	/*	if input.FromDate != nil && !input.FromDate.IsZero() {
			fromDateQueryStr = " AND t.datetime::date >=@fromDate"
		}

		if input.ToDate != nil && !input.ToDate.IsZero() {
			toDateQueryStr = " AND t.datetime::date <=@toDate"
		}*/

	rawQueryStr := `
			select  COALESCE(t1.account_id, t2.account_id) as account_id,
					COALESCE(t1.account_code, t2.account_code) as account_code, COALESCE(t1.account_name, t2.account_name) as account_name,
					COALESCE(t1.debits,0) as opening_debits,  COALESCE(t1.credits,0) as opening_credits,  COALESCE(t2.debits,0) as debits,  COALESCE(t2.credits,0) as credits,
					COALESCE (COALESCE(t1.credits,0) + COALESCE(t2.credits,0),0) -  COALESCE(COALESCE(t1.debits,0) + COALESCE(t2.debits,0), 0)  as balance
					,COALESCE(t1.credits - t1.debits,0)  as opening_balance

			from
				(select a.id as account_id,  a.code as account_code, a.name as account_name, sum(t.debit) as debits, sum(t.credit) as credits

 from (select id, code, name from accounts where level=%d) a left outer join  
		 ( select t.journal_id, t.general_account_id, t.default_account_id,debit, t.credit from transactions t join journals j on j.id = t.journal_id  where t.deleted_at is null and j.deleted_at is null and  j.type=1  and j.book_id=?) t 
		 on a.id =  t.%s
	      
		 group by  a.id, a.code, a.name) t1

					full outer join

					(select a.id as account_id,  a.code as account_code, a.name as account_name, sum(t.debit) as debits, sum(t.credit) as credits

 from (select id, code, name from accounts where level=%d) a left outer join  
		 ( select t.journal_id, t.general_account_id, t.default_account_id,debit, t.credit from transactions t join journals j on j.id = t.journal_id  where t.deleted_at is null and j.deleted_at is null and  j.type !=1  and j.book_id=?) t 
		 on a.id = t.%s
	      
		 group by  a.id, a.code, a.name) t2
					on
						t2.account_id = t1.account_id
		`

	/*	rawQueryStr := `
			select  COALESCE(t1.account_id, t2.account_id) as account_id,
					COALESCE(t1.account_code, t2.account_code) as account_code, COALESCE(t1.account_name, t2.account_name) as account_name,
					COALESCE(t1.debits,0) as opening_debits,  COALESCE(t1.credits,0) as opening_credits,  COALESCE(t2.debits,0) as debits,  COALESCE(t2.credits,0) as credits,
					COALESCE (COALESCE(t1.credits,0) + COALESCE(t2.credits,0)) - COALESCE(COALESCE(t1.debits,0) + COALESCE(t2.debits,0))  as balance
					,COALESCE(t1.credits - t1.debits,0)  as opening_balance

			from
				(select t.%s as account_id,  a.code as account_code, a.name as account_name, sum(t.debit) as debits, sum(t.credit) as credits
				 from transactions t join journals j on j.id = t.journal_id
				 join accounts a on a.id = t.%s
				 where j.type=1 AND t.book_id=? %s %s
				 group by  t.%s, a.code, a.name) t1

					full outer join

					(select t.%s as account_id, a.code as account_code, a.name as account_name,  sum(t.debit) as debits, sum(t.credit) as credits
					 from transactions t join journals j on j.id = t.journal_id
					 join accounts a on a.id = t.%s
					  where j.type !=1 AND t.book_id=? %s %s
					 group by  t.%s , a.code, a.name) t2
					on
						t2.account_id = t1.account_id
		`
	*/
	//queryStr := fmt.Sprintf(rawQueryStr, accountJoinStr, accountJoinStr, fromDateQueryStr, toDateQueryStr, accountJoinStr,
	//	accountJoinStr, accountJoinStr, fromDateQueryStr, toDateQueryStr, accountJoinStr)
	queryStr := fmt.Sprintf(rawQueryStr, accountLevel, accountJoinStr, accountLevel, accountJoinStr)
	query := db.Raw(queryStr, input.BookId, input.BookId, sql.Named("fromDate", input.FromDate),
		sql.Named("fromDate", input.FromDate), sql.Named("toDate", input.ToDate),
		sql.Named("toDate", input.ToDate))

	if err := query.Scan(&trialBalanceReport.Accounts).Error; err != nil {

		schemaHelper.Rollback(db)
		return nil, err
	}

	schemaHelper.Commit(db)
	params := dtos.TrialBalanceReportInput{
		BookId: input.BookId,
		Level:  input.Level,
		Id:     input.Id,
	}

	trialBalanceReport.Params = params

	debits := 0.0
	credits := 0.0
	totalBalance := 0.0

	openingDebits := 0.0
	openingCredits := 0.0
	openingTotalBalance := 0.0

	for x := range trialBalanceReport.Accounts {
		debits += trialBalanceReport.Accounts[x].Debits
		credits += trialBalanceReport.Accounts[x].Credits
		totalBalance += trialBalanceReport.Accounts[x].Balance

		openingDebits += trialBalanceReport.Accounts[x].OpeningDebits
		openingCredits += trialBalanceReport.Accounts[x].OpeningCredits
		openingTotalBalance += trialBalanceReport.Accounts[x].OpeningBalance
	}

	trialBalanceReport.TotalDebit = debits
	trialBalanceReport.TotalCredit = credits
	trialBalanceReport.Balance = totalBalance

	trialBalanceReport.OpeningTotalCredit = openingCredits
	trialBalanceReport.OpeningTotalDebit = openingDebits
	trialBalanceReport.OpeningBalance = openingTotalBalance

	trialBalanceReport.FromAccountCode = input.FromAccountCode
	trialBalanceReport.ToAccountCode = input.ToAccountCode
	trialBalanceReport.FromDate = input.FromDate
	trialBalanceReport.ToDate = input.ToDate
	trialBalanceReport.IsSixColumn = true

	return &trialBalanceReport, nil
}
