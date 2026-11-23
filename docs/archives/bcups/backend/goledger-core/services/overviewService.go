package services

import (
	"fmt"
	"goledger/goledger-core/database"
	"goledger/goledger-core/dtos"
	"goledger/goledger-core/models"
	"goledger/goledger-core/schemaHelper"
	"goledger/utils"
	"gorm.io/gorm"
)

type OverviewService struct {
	DB *gorm.DB
}

func NewOverviewService(db *gorm.DB) *OverviewService {
	if db == nil {
		dbTmp, err := database.GetConnection()
		if err != nil {
			utils.Log("error", err.Error())
		} else {
			db = dbTmp

		}
	}

	return &OverviewService{DB: db}
}
func (overviewService *OverviewService) GetAccountOverview(accountId int64, extraAccountId int64, tenantId int64, bookId int) *dtos.AccountOverviewDTO {
	detail := dtos.AccountOverviewDTO{}
	tx := schemaHelper.Start(overviewService.DB, tenantId).Debug()
	accountService := NewAccountService(tx)
	//extraAccountService := NewExtraAccountService(overviewService.DB)

	whereCondition := ""

	if accountId != 0 {

		ac := accountService.FindById(uint64(accountId), int(tenantId))
		if ac != nil && ac.ID != 0 {
			if ac.IsRoot {
				whereCondition = fmt.Sprintf("general_account_id = %d", accountId)
			} else {
				whereCondition = fmt.Sprintf("default_account_id=%d", accountId)
			}
			detail.Account = ac

		}

	} else if extraAccountId != 0 {

		whereCondition = fmt.Sprintf("extra_account_id=%d", extraAccountId)
		ac := models.ExtraAccount{}
		query := tx

		query = query.Preload("ExtraAccountType")
		err := query.Model(&models.ExtraAccount{}).Where("id=? ", extraAccountId).Scan(&ac).Error
		if ac.ID != 0 && err == nil {
			detail.ExtraAccount = &ac
		} else {
			schemaHelper.Rollback(tx)
			utils.Log("error", err)
			return &detail
		}
	}

	if accountId != 0 && extraAccountId != 0 {

		detail.Account = accountService.FindById(uint64(accountId), int(tenantId))
		query2 := tx
		query2 = query2.Preload("ExtraAccountType")
		ex := models.ExtraAccount{}
		err := query2.Model(&models.ExtraAccount{}).Where("id=?", extraAccountId).Find(&ex).Error

		if err != nil {
			schemaHelper.Rollback(tx)
			utils.Log("error", err)
			return &detail
		}
		detail.ExtraAccount = &ex
		whereCondition = fmt.Sprintf("default_account_id=%d AND extra_account_id=%d and deleted_at IS NULL ", accountId, extraAccountId)
	}

	totalQuery := tx.Model(&models.Transaction{}).Select("SUM(debit) as total_debit, SUM(credit) as total_credit, SUM(credit) - sum(debit) as balance")
	totalQuery = totalQuery.Where(whereCondition)
	totalQuery = totalQuery.Where(" book_id=? ", bookId)
	totalQuery = totalQuery.Where(" deleted_at IS NULL ")
	totalQuery = totalQuery.Scan(&detail.Turnover)

	if totalQuery.Error != nil {
		schemaHelper.Rollback(tx)
		utils.Log("error", totalQuery.Error)
		return &detail
	}

	err := tx.Model(&models.Transaction{}).Where(whereCondition).Where("book_id=? and deleted_at IS NULL ", bookId).Count(&detail.TransactionCount).Error
	if err != nil {
		schemaHelper.Rollback(tx)
		utils.Log("error", err)
		return &detail
	}
	schemaHelper.Commit(tx)
	return &detail
}
