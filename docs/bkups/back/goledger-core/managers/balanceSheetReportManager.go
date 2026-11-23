package managers

import (
	"fmt"
	"goledger/goledger-core/database"
	"goledger/goledger-core/dtos"
	"goledger/goledger-core/enums"
	"goledger/goledger-core/models"
	"goledger/utils"
	"time"

	//"fmt"
	"gorm.io/gorm"
)

type BalanceSheetReportManager struct {
	DB *gorm.DB
}

func NewBalanceSheetReportManager(db *gorm.DB) *BalanceSheetReportManager {
	if db == nil {
		dbTmp, err := database.GetConnection()
		if err != nil {
			utils.Log("error", err.Error())
		} else {
			db = dbTmp
		}
	}

	return &BalanceSheetReportManager{DB: db}
}

const (
	//sum(t.debit) as debits,  sum(t.credit) as credits
	balanceSheetSelectColumns = " a.name as account_name, a.code as account_code, sum(t.credit) - sum(t.debit) as balance"

	balanceSheetGroupByColumns = "accounts.id, t.debit, g.type, t.credit,b.id,datetime,t.memo"
)

var (
	enum   = enums.AccountTypes()
	tables = enums.NewTables()
)

func (bs *BalanceSheetReportManager) GetBalanceSheetReport(tenantId int, bookId int, level int, fromDate string, toDate string) *dtos.BalanceSheetDTO {

	if level == 0 {
		level = 2
	}

	balanceSheetDTO := bs.getBalanceSheetReport(bs.DB, bookId, tenantId, level, "", "", "")

	return balanceSheetDTO
}

func (bs *BalanceSheetReportManager) getBalanceSheetReport(dbs *gorm.DB, bookId int, tenantId int, level int, accountType string, fromDate string, toDate string) *dtos.BalanceSheetDTO {
	db := bs.DB

	accountsTbl := utils.GetTableSchema(int64(tenantId), tables.Accounts)
	accountGroupsTbl := utils.GetTableSchema(int64(tenantId), tables.AccountGroups)
	transactionsTbl := utils.GetTableSchema(int64(tenantId), tables.Transactions)

	assetAccountGroups := make([]models.AccountGroup, 0)
	equityAccountGroups := make([]models.AccountGroup, 0)
	liabilityAccountGroups := make([]models.AccountGroup, 0)

	joinField := "general_account_id"
	if level == 2 {
		joinField = "default_account_id"
	}

	balanceSheetDTO := dtos.BalanceSheetDTO{}

	db.Table(accountGroupsTbl).Where("type=?", enum.Asset).Find(&assetAccountGroups)
	db.Table(accountGroupsTbl).Where("type=?", enum.Equity).Find(&equityAccountGroups)
	db.Table(accountGroupsTbl).Where("type=?", enum.Liability).Find(&liabilityAccountGroups)

	joinQuery := fmt.Sprintf("full outer join %s t on t.%s = a.id and t.book_id = ? ", transactionsTbl, joinField)

	for x := range assetAccountGroups {
		dto := make([]dtos.BalanceSheet, 0)

		query := db.Table(fmt.Sprintf("%s a", accountsTbl)).Select(balanceSheetSelectColumns)
		query = query.Joins(joinQuery, bookId)
		query = query.Where("a.level=? AND a.group_id=? ", level, assetAccountGroups[x].ID)
		query = query.Where(" t.deleted_at IS NULL ")
		query = query.Group("a.name ,a.code").Order("a.code ASC").Scan(&dto)
		for i := range dto {
			dto[i].GroupId = uint(assetAccountGroups[x].ID)
			dto[i].GroupName = assetAccountGroups[x].Name
			balanceSheetDTO.Assets = append(balanceSheetDTO.Assets, &dto[i])
		}
	}

	for x := range equityAccountGroups {
		dto := make([]dtos.BalanceSheet, 0)
		db.Table(fmt.Sprintf("%s a", accountsTbl)).Select(balanceSheetSelectColumns).
			Joins(joinQuery, bookId).
			Where("a.level=? AND a.group_id=?  ", level, equityAccountGroups[x].ID).
			Where(" t.deleted_at IS NULL ").
			Group("a.name ,a.code").Order("a.code ASC").Scan(&dto)
		for i := range dto {
			dto[i].GroupId = uint(equityAccountGroups[x].ID)
			dto[i].GroupName = equityAccountGroups[x].Name
			balanceSheetDTO.StockHolderEquities = append(balanceSheetDTO.StockHolderEquities, &dto[i])
		}
	}

	for x := 0; x < len(liabilityAccountGroups); x++ {
		dto := make([]dtos.BalanceSheet, 0)
		db.Table(fmt.Sprintf("%s a", accountsTbl)).Select(balanceSheetSelectColumns).
			Joins(joinQuery, bookId).
			Where(" a.level=? AND a.group_id=? ", level, liabilityAccountGroups[x].ID).
			Where(" t.deleted_at IS NULL ").
			Group("a.name ,a.code").Order("a.code ASC").Scan(&dto)

		for i := range dto {
			dto[i].GroupId = uint(liabilityAccountGroups[x].ID)
			dto[i].GroupName = liabilityAccountGroups[x].Name
			balanceSheetDTO.Liabilities = append(balanceSheetDTO.Liabilities, &dto[i])
		}

	}

	assetsBalance := 0.0
	for x := range balanceSheetDTO.Assets {
		assetsBalance = assetsBalance + balanceSheetDTO.Assets[x].Balance
	}
	balanceSheetDTO.TotalAssets = assetsBalance
	for x := range balanceSheetDTO.StockHolderEquities {
		balanceSheetDTO.TotalStockHolderEquities += balanceSheetDTO.StockHolderEquities[x].Balance
	}

	for x := range balanceSheetDTO.Liabilities {
		balanceSheetDTO.TotalLiabilities += balanceSheetDTO.Liabilities[x].Balance
	}

	balanceSheetDTO.Datetime = time.Now().UTC()

	return &balanceSheetDTO
}
