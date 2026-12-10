package services

import (
	"errors"
	"fmt"
	"goledger/goledger-core/dtos"
	"goledger/goledger-core/enums"
	"goledger/goledger-core/error_messages"
	"goledger/goledger-core/models"
	"goledger/goledger-core/schemaHelper"
	"gorm.io/gorm"
	"math"
	"strings"
)

type FiscalService struct {
	DB             *gorm.DB
	journalService *JournalService
}

func NewFiscalService(db *gorm.DB) *FiscalService {

	return &FiscalService{DB: db, journalService: NewJournalService(db)}
}

func (s *FiscalService) CloseFiscalYear(input dtos.EndingOperationDto) error {

	tx := schemaHelper.Start(s.DB, int64(input.TenantId))

	sett, err := NewSettingService(tx).FindByTenantId(uint(input.TenantId))
	if err != nil {
		schemaHelper.Rollback(tx)
		return err
	}

	if sett.ID <= 0 {
		err = errors.New(error_messages.SettingsIsNull)
		schemaHelper.Rollback(tx)
		return err

	}

	err = s.CloseTemporaryAccounts(input, sett, tx)
	if err != nil {
		schemaHelper.Rollback(tx)
		return err
	}

	if input.CloseBalanceSheetAccounts == true {
		err = s.CloseBalanceSheetAccounts(input, sett, tx)
		if err != nil {
			schemaHelper.Rollback(tx)
			return err
		}
	}
	if err := lockClosedFiscalYear(tx, input.BookId); err != nil {
		schemaHelper.Rollback(tx)
		return err
	}

	schemaHelper.Commit(tx)
	return nil
}

func lockClosedFiscalYear(tx *gorm.DB, bookID uint64) error {
	var book models.Book
	if err := tx.Select("id", "end_date").First(&book, bookID).Error; err != nil {
		return err
	}
	lockedUntil := book.EndDate
	var locks []models.PeriodLock
	if err := tx.Where("book_id = ?", bookID).Limit(1).Find(&locks).Error; err != nil {
		return err
	}
	lock := models.PeriodLock{BookId: bookID, LockedUntil: &lockedUntil, Reason: "fiscal year closed"}
	if len(locks) > 0 {
		lock.ID = locks[0].ID
		if locks[0].LockedUntil != nil && locks[0].LockedUntil.After(lockedUntil) {
			lock.LockedUntil = locks[0].LockedUntil
		}
	}
	return tx.Save(&lock).Error
}

func (s *FiscalService) reorderJournalsSerial(bookId uint64, tenantId uint64, db *gorm.DB) error {

	var result int64
	err := db.Raw("select reorder_journals(?,?);", bookId, tenantId).Scan(&result).Error
	if err != nil {
		return err
	}

	return nil
}

func (s *FiscalService) CloseTemporaryAccounts(input dtos.EndingOperationDto, setting *models.Setting, db *gorm.DB) error {

	if setting == nil {
		sett, err := NewSettingService(db).FindByTenantId(uint(input.TenantId))
		if err != nil {
			return err
		}

		if sett.ID > 0 {
			setting = sett
		} else {
			err = errors.New(error_messages.SettingsIsNull)
			return err

		}
	}

	var tx *gorm.DB
	if db == nil {
		tx = schemaHelper.Start(s.DB, int64(input.TenantId))
	} else {
		tx = db
	}

	err := s.reorderJournalsSerial(input.BookId, input.TenantId, tx)
	if err != nil {
		return err
	}

	err = s.deleteExistsEndingJournals(input.BookId, tx)
	if err != nil {
		if db == nil {
			schemaHelper.Rollback(tx)
		}
		return err
	}

	var EarningSummaryAccount models.Account

	err = tx.Model(&models.Account{}).Where("code = ? ", setting.EarningSummaryAccountCode).Find(&EarningSummaryAccount).Error
	if err != nil {
		if db == nil {
			schemaHelper.Rollback(tx)
		}
		return err
	}

	if EarningSummaryAccount.ID == 0 {
		err = errors.New(error_messages.AccountNotFound)
		if db == nil {
			schemaHelper.Rollback(tx)
		}
		return err
	}

	var tempAccountBalances []dtos.TemporaryAccountsBalanceDto
	query := `select 
				t.default_account_id as account_id, 
                t.extra_account_id as extra_account_id, 
                sum(debit) as debits, sum(credit) as credits,  
                (sum(credit) - sum(debit) ) as balance  
				from "transactions" t 
				join "accounts" a on a.id = t.default_account_id
				where a.type= ? and t.book_id = ?  and  t.deleted_at is null group by t.default_account_id, t.extra_account_id
				order by t.default_account_id `

	err = tx.Raw(query, "Income", input.BookId).Scan(&tempAccountBalances).Error
	if err != nil {
		if db == nil {
			schemaHelper.Rollback(tx)
		}
		return err
	}

	journal := models.Journal{
		BookID:      input.BookId,
		Datetime:    input.Datetime,
		Status:      enums.JournalStatuses().ACCEPTED,
		Type:        enums.JournalTypes().EndJournal,
		Memo:        "عملیات پایان دوره: بستن حساب های موقت (درآمد ها)",
		IsAutomatic: true,
	}

	totalAmount := float64(0)
	for _, row := range tempAccountBalances {
		tnx := &models.Transaction{
			Datetime:         journal.Datetime,
			BookID:           journal.BookID,
			DefaultAccountID: row.AccountId,
			ExtraAccountID:   row.ExtraAccountId,
			Memo:             journal.Memo,
		}

		if row.Balance > 0 {
			tnx.Credit = 0
			tnx.Debit = row.Balance
			journal.Transactions = append(journal.Transactions, tnx)
		} else if row.Balance < 0 {
			tnx.Debit = 0
			tnx.Credit = row.Balance * -1
			journal.Transactions = append(journal.Transactions, tnx)
		}
		totalAmount += row.Balance
	}
	earningTnx := &models.Transaction{
		Datetime:         journal.Datetime,
		BookID:           journal.BookID,
		Debit:            0,
		Credit:           totalAmount,
		DefaultAccountID: EarningSummaryAccount.ID,
		Memo:             journal.Memo,
	}

	if totalAmount < 0 {
		earningTnx.Credit = 0
		earningTnx.Debit = totalAmount * -1
	}

	if totalAmount != 0 {
		journal.Transactions = append(journal.Transactions, earningTnx)

	}
	totalAmount = 0
	journal.TenantId = int64(input.TenantId)
	if journal.Transactions != nil && len(journal.Transactions) > 0 {
		_, err = s.journalService.Create(journal, tx)
		if err != nil {
			if db == nil {
				schemaHelper.Rollback(tx)
			}
			return err
		}
	}

	journal2 := models.Journal{
		BookID:      input.BookId,
		Datetime:    input.Datetime,
		Status:      enums.JournalStatuses().ACCEPTED,
		Type:        enums.JournalTypes().EndJournal,
		IsAutomatic: true,
		Memo:        "عملیات پایان دوره: بستن حساب های موقت (هزینه ها)",
	}
	var expenseBalances []dtos.TemporaryAccountsBalanceDto
	err = tx.Raw(query, "Expense", input.BookId).Scan(&expenseBalances).Error
	if err != nil {
		if db == nil {
			schemaHelper.Rollback(tx)
		}
		return err
	}

	for _, row := range expenseBalances {
		tnx := &models.Transaction{
			Datetime:         journal2.Datetime,
			BookID:           journal2.BookID,
			DefaultAccountID: row.AccountId,
			ExtraAccountID:   row.ExtraAccountId,
			Memo:             journal2.Memo,
		}

		if row.Balance > 0 {
			tnx.Credit = 0
			tnx.Debit = row.Balance
			journal2.Transactions = append(journal2.Transactions, tnx)
		} else if row.Balance < 0 {
			tnx.Debit = 0
			tnx.Credit = row.Balance * -1
			journal2.Transactions = append(journal2.Transactions, tnx)
		}
		totalAmount += row.Balance * -1
	}
	earningTnx = &models.Transaction{
		Datetime:         journal2.Datetime,
		BookID:           journal2.BookID,
		Debit:            totalAmount,
		Credit:           0,
		DefaultAccountID: EarningSummaryAccount.ID,
		Memo:             journal2.Memo,
	}

	if totalAmount < 0 {
		earningTnx.Debit = 0
		earningTnx.Credit = totalAmount * -1
	}

	if totalAmount != 0 {
		journal2.Transactions = append(journal2.Transactions, earningTnx)
	}

	journal2.TenantId = int64(input.TenantId)
	if journal2.Transactions != nil && len(journal2.Transactions) > 0 {
		_, err = s.journalService.Create(journal2, tx)
		if err != nil {
			if db == nil {
				schemaHelper.Rollback(tx)
			}
			return err
		}
	}

	err = s.transferSummaryBenefitToRetainedBenefit(input, setting, tx)
	if err != nil {
		schemaHelper.Rollback(tx)
		return err
	}

	if db == nil {
		schemaHelper.Commit(tx)
	}

	return nil
}

func (s *FiscalService) deleteExistsEndingJournals(bookId uint64, tx *gorm.DB) error {
	var ids []uint64
	err := tx.Model(&models.Journal{}).Where("type=? and book_id = ?", enums.JournalTypes().EndJournal, bookId).Pluck("id", &ids).Error
	if err != nil {

		return err
	}

	err = tx.Where("id in (?)", ids).Delete(&models.Journal{}).Error
	if err != nil {

		return err
	}
	err = tx.Where("journal_id in (?)", ids).Delete(&models.Transaction{}).Error
	if err != nil {

		return err
	}
	return nil
}

func (s *FiscalService) transferSummaryBenefitToRetainedBenefit(input dtos.EndingOperationDto, setting *models.Setting, db *gorm.DB) error {

	var tx *gorm.DB

	if db == nil {
		tx = schemaHelper.Start(s.DB, int64(input.TenantId))
	} else {
		tx = db
	}

	if setting == nil {
		sett, err := NewSettingService(tx).FindByTenantId(uint(input.TenantId))
		if err != nil {
			return err
		}

		if sett.ID > 0 {
			setting = sett
		} else {
			err = errors.New(error_messages.SettingsIsNull)
			return err

		}
	}

	var EarningSummaryAccount models.Account

	err := tx.Model(&models.Account{}).Where("code=?", setting.EarningSummaryAccountCode).Find(&EarningSummaryAccount).Error
	if err != nil {
		if db == nil {
			schemaHelper.Rollback(tx)

		}
		return err
	}

	if EarningSummaryAccount.ID == 0 {
		err = errors.New(error_messages.AccountNotFound)
		if db == nil {
			schemaHelper.Rollback(tx)

		}
		return err
	}

	var RetainedBenefitAccount models.Account

	err = tx.Model(&models.Account{}).Where("code=?", setting.RetainedEarningAccountCode).Find(&RetainedBenefitAccount).Error
	if err != nil {
		if db == nil {
			schemaHelper.Rollback(tx)

		}
		return err
	}

	if RetainedBenefitAccount.ID == 0 {
		err = errors.New(error_messages.AccountNotFound)
		if db == nil {
			schemaHelper.Rollback(tx)

		}
		return err
	}

	var benefitAmount float64

	err = tx.
		Raw(`select coalesce(sum(credit) - sum(debit), 0) as benefit_amount from transactions 
                 where default_account_id= ?  
				 and deleted_at is null and book_id= ? `, EarningSummaryAccount.ID, input.BookId).
		Scan(&benefitAmount).Error

	if err != nil {
		if db == nil {
			schemaHelper.Rollback(tx)

		}
		return err
	}

	if benefitAmount == 0 {
		if db == nil {
			schemaHelper.Rollback(tx)

		}
		return nil
	}
	memo := "انتقال خلاصه سود/زیان سال جاری به حساب سود/زیان انباشته"
	var creditAccountId uint64
	var debitAccountId uint64

	if benefitAmount > 0 {
		debitAccountId = EarningSummaryAccount.ID
		creditAccountId = RetainedBenefitAccount.ID
		if input.UseDefaultTaxPercent == true {
			input.TaxAmount = math.Round(benefitAmount * 0.25)
		}
	} else {
		input.TaxAmount = 0.00
		creditAccountId = EarningSummaryAccount.ID
		debitAccountId = RetainedBenefitAccount.ID
		benefitAmount = benefitAmount * -1
	}

	journal := models.Journal{
		BookID:      input.BookId,
		Datetime:    input.Datetime,
		Status:      enums.JournalStatuses().ACCEPTED,
		Type:        enums.JournalTypes().EndJournal,
		IsAutomatic: true,
		Memo:        memo,
	}

	articleDebit := models.Transaction{
		BookID:           journal.BookID,
		Datetime:         journal.Datetime,
		Credit:           0,
		Debit:            benefitAmount,
		Memo:             memo,
		DefaultAccountID: debitAccountId,
	}

	journal.Transactions = append(journal.Transactions, &articleDebit)

	articleCredit := models.Transaction{
		BookID:           journal.BookID,
		Datetime:         journal.Datetime,
		Credit:           benefitAmount,
		Debit:            0,
		Memo:             memo,
		DefaultAccountID: creditAccountId,
	}

	journal.Transactions = append(journal.Transactions, &articleCredit)

	journal.TenantId = int64(input.TenantId)
	if journal.Transactions != nil && len(journal.Transactions) > 0 && benefitAmount > 0 {
		_, err = s.journalService.Create(journal, tx)
		if err != nil {
			if db == nil {
				schemaHelper.Rollback(tx)
			}
			return err
		}
	}

	if input.TaxAmount > 0 {

		var taxAccount models.Account

		err = tx.Model(&models.Account{}).Where("code=?", setting.OperationalTaxAccountCode).Find(&taxAccount).Error
		if err != nil {
			if db == nil {
				schemaHelper.Rollback(tx)

			}
			return err
		}

		if taxAccount.ID == 0 {
			err = errors.New(error_messages.AccountNotFound)
			if db == nil {
				schemaHelper.Rollback(tx)

			}
			return err
		}

		taxJournal := models.Journal{
			BookID:      input.BookId,
			Datetime:    input.Datetime,
			Status:      enums.JournalStatuses().ACCEPTED,
			Type:        enums.JournalTypes().EndJournal,
			IsAutomatic: true,
			Memo:        " ذخیره مالیات عملکرد ",
		}

		articleTaxDebit := models.Transaction{
			BookID:           taxJournal.BookID,
			Datetime:         taxJournal.Datetime,
			Credit:           0.00,
			Debit:            input.TaxAmount,
			Memo:             taxJournal.Memo,
			DefaultAccountID: RetainedBenefitAccount.ID,
		}

		taxJournal.Transactions = append(taxJournal.Transactions, &articleTaxDebit)

		articleTaxCredit := models.Transaction{
			BookID:           taxJournal.BookID,
			Datetime:         taxJournal.Datetime,
			Credit:           input.TaxAmount,
			Debit:            0.00,
			Memo:             taxJournal.Memo,
			DefaultAccountID: taxAccount.ID,
		}

		taxJournal.Transactions = append(taxJournal.Transactions, &articleTaxCredit)

		taxJournal.TenantId = int64(input.TenantId)
		if taxJournal.Transactions != nil && len(taxJournal.Transactions) > 0 {
			_, err = s.journalService.Create(taxJournal, tx)
			if err != nil {
				if db == nil {
					schemaHelper.Rollback(tx)
				}
				return err
			}
		}
	}

	if db == nil {
		schemaHelper.Commit(tx)
	}

	return nil
}

func (s *FiscalService) CloseBalanceSheetAccounts(input dtos.EndingOperationDto, setting *models.Setting, db *gorm.DB) error {

	var tx *gorm.DB
	if db == nil {
		tx = schemaHelper.Start(s.DB, int64(input.TenantId))
	} else {
		tx = db
	}

	if setting == nil {
		sett, err := NewSettingService(tx).FindByTenantId(uint(input.TenantId))
		if err != nil {
			return err
		}

		if sett.ID > 0 {
			setting = sett
		} else {
			err = errors.New(error_messages.SettingsIsNull)
			return err

		}
	}

	var endingAccount models.Account

	err := tx.Model(&models.Account{}).Where("code=?", setting.EndingAccountCode).Find(&endingAccount).Error
	if err != nil {
		if db == nil {
			schemaHelper.Rollback(tx)
			return err
		}
	}

	var tempAccountBalances []dtos.TemporaryAccountsBalanceDto
	query := `select 
				t.default_account_id as account_id, 
                t.extra_account_id as extra_account_id, 
                (sum(credit) - sum(debit) ) as balance  
				from "transactions" t 
				join "accounts" a on a.id = t.default_account_id
				join "account_groups" ag on ag.id = a.group_id
				where ag.group_type=1 and t.book_id = ?  and  t.deleted_at is null group by t.default_account_id, t.extra_account_id
				order by t.default_account_id  `

	err = tx.Raw(query, input.BookId).Scan(&tempAccountBalances).Error
	if err != nil {
		if db == nil {
			schemaHelper.Rollback(tx)
		}
		return err
	}
	memo := "عملیات پایان دوره: بستن حساب های دایمی (ترازنامه ای)"
	journal := models.Journal{
		BookID:      input.BookId,
		Datetime:    input.Datetime,
		Status:      enums.JournalStatuses().ACCEPTED,
		Type:        enums.JournalTypes().EndJournal,
		Memo:        memo,
		IsAutomatic: true,
	}

	totalAmount := float64(0)
	totalDebits := float64(0)
	totalCredits := float64(0)

	for _, row := range tempAccountBalances {
		tnx := &models.Transaction{
			Datetime:         journal.Datetime,
			BookID:           journal.BookID,
			DefaultAccountID: row.AccountId,
			ExtraAccountID:   row.ExtraAccountId,
			Memo:             journal.Memo,
		}

		if row.Balance > 0 {
			tnx.Credit = 0
			tnx.Debit = row.Balance
			totalDebits += tnx.Debit
			journal.Transactions = append(journal.Transactions, tnx)
		} else if row.Balance < 0 {
			tnx.Debit = 0
			tnx.Credit = row.Balance * -1
			totalCredits += tnx.Credit
			journal.Transactions = append(journal.Transactions, tnx)
		}
		totalAmount += row.Balance
	}

	articleEnding := models.Transaction{
		BookID:           journal.BookID,
		Datetime:         journal.Datetime,
		Memo:             memo,
		DefaultAccountID: endingAccount.ID,
	}

	if totalDebits != totalCredits {

		diff := totalCredits - totalDebits
		if diff > 0 {
			articleEnding.Debit = diff
			articleEnding.Credit = 0.00

		} else {
			articleEnding.Credit = diff * -1
			articleEnding.Debit = 0.00
		}

		journal.Transactions = append(journal.Transactions, &articleEnding)
	}

	journal.TenantId = int64(input.TenantId)
	if journal.Transactions != nil && len(journal.Transactions) > 0 {
		_, err = s.journalService.Create(journal, tx)
		if err != nil {
			if db == nil {
				schemaHelper.Rollback(tx)
			}
			return err
		}
	}

	err = tx.Model(&models.Journal{}).Where("book_id = ?", input.BookId).Select("Approved", "Status").Updates(map[string]interface{}{
		"Status":   enums.JournalStatuses().ABSOLUTE,
		"Approved": true,
	}).Error
	if err != nil {
		if db == nil {
			schemaHelper.Rollback(tx)
		}
		return err
	}
	var book models.Book
	input.NewBookName = strings.Trim(input.NewBookName, " ")
	if input.CreateNewBook == true {
		if input.StartDate == nil || input.EndDate == nil {
			err = errors.New(error_messages.InvalidBookDateRange)
			if db == nil {
				schemaHelper.Rollback(tx)
			}
			return err
		}

		if input.NewBookName == "" {
			err = errors.New(error_messages.EmptyBookName)
			if db == nil {
				schemaHelper.Rollback(tx)
			}
			return err
		}

		book = models.Book{
			Status:    enums.BookStatuses().ACTIVE,
			StartDate: input.StartDate.UTC(),
			EndDate:   input.EndDate.UTC(),
			Name:      input.NewBookName,
		}

		err = tx.Model(&models.Book{}).Create(&book).Error
		if err != nil {
			if db == nil {
				schemaHelper.Rollback(tx)
			}
			return err
		}

		tx.SavePoint("book_created")

	} else if input.NewBookId > 0 {
		err = tx.Model(&models.Book{}).Where("id=?", input.NewBookId).Find(&book).Error
		if err != nil {
			if db == nil {
				schemaHelper.Rollback(tx)
				return err
			}
		}
		if book.ID == 0 {
			err = errors.New(error_messages.BookNotFound)
			if db == nil {
				schemaHelper.Rollback(tx)
				return err
			}
		}

		var openingId uint64
		err = tx.Model(&models.Journal{}).Where("type=? and book_id = ?", enums.JournalTypes().StartJournal, input.NewBookId).Pluck("id", &openingId).Error
		if err != nil {
			if db == nil {
				schemaHelper.Rollback(tx)
				return err
			}
		}

		if openingId > 0 {
			err = tx.Model(&models.Journal{}).Where("id = ?", openingId).Delete(models.Journal{}).Error
			if err != nil {
				if db == nil {
					schemaHelper.Rollback(tx)
					return err
				}
			}

			err = tx.Model(&models.Transaction{}).Where("journal_id = ?", openingId).Delete(models.Transaction{}).Error
			if err != nil {
				if db == nil {
					schemaHelper.Rollback(tx)
					return err
				}
			}
		}

	} else {
		if db == nil {
			schemaHelper.Commit(tx)
		}
		return nil
	}

	var openingAccount models.Account

	err = tx.Model(&models.Account{}).Where("code=?", setting.OpeningAccountCode).Find(&openingAccount).Error
	if err != nil {
		if db == nil {
			schemaHelper.Rollback(tx)
			return err
		}
	}

	openingJournal := models.Journal{
		BookID:      book.ID,
		IsAutomatic: false,
		Type:        enums.JournalTypes().StartJournal,
		Approved:    true,
		Datetime:    &book.StartDate,
		Seq:         1,
		Status:      enums.JournalStatuses().ACCEPTED,
		Memo:        fmt.Sprintf("سند افتتاحیه %s", book.Name),
	}

	totalOpeningAmount := float64(0)
	for _, row := range tempAccountBalances {
		tnx := &models.Transaction{
			Datetime:         openingJournal.Datetime,
			BookID:           openingJournal.BookID,
			DefaultAccountID: row.AccountId,
			ExtraAccountID:   row.ExtraAccountId,
			Memo:             openingJournal.Memo,
		}

		if row.Balance > 0 {
			tnx.Debit = 0
			tnx.Credit = row.Balance
			openingJournal.Transactions = append(openingJournal.Transactions, tnx)
		} else if row.Balance < 0 {
			tnx.Credit = 0
			tnx.Debit = row.Balance * -1
			openingJournal.Transactions = append(openingJournal.Transactions, tnx)
		}
		totalOpeningAmount += row.Balance
	}

	articleOpening := models.Transaction{
		BookID:           openingJournal.BookID,
		Datetime:         openingJournal.Datetime,
		Memo:             memo,
		DefaultAccountID: openingAccount.ID,
	}

	if totalOpeningAmount > 0 {
		articleOpening.Debit = totalOpeningAmount
		articleOpening.Credit = 0.00
	} else if totalOpeningAmount < 0 {
		articleOpening.Credit = totalOpeningAmount
		articleOpening.Debit = 0.00
	}

	if totalOpeningAmount != 0 {
		openingJournal.Transactions = append(openingJournal.Transactions, &articleOpening)
	}

	openingJournal.TenantId = int64(input.TenantId)
	if openingJournal.Transactions != nil && len(openingJournal.Transactions) > 0 {
		_, err = s.journalService.Create(openingJournal, tx)
		if err != nil {
			if db == nil {
				schemaHelper.Rollback(tx)
			}
			return err
		}
	}

	if db == nil {
		schemaHelper.Commit(tx)
	}

	return nil
}
