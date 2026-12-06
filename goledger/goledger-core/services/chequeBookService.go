package services

import (
	"errors"
	"fmt"

	"goledger/goledger-core/models"
	"goledger/goledger-core/schemaHelper"
	"gorm.io/gorm"
)

var ErrInvalidChequeBook = errors.New("invalid cheque book range or bank account")
var ErrChequeLeafNotAvailable = errors.New("cheque leaf is not unused")
var ErrInvalidChequeLeaf = errors.New("selected cheque leaf is unavailable or belongs to a closed cheque book")
var ErrChequeBookInUse = errors.New("cheque book contains issued cheque leaves")
var ErrChequeRangeOverlap = errors.New("cheque number range overlaps an existing cheque book of the same bank account and series")

type ChequeBookService struct {
	DB *gorm.DB
}

func NewChequeBookService(db *gorm.DB) *ChequeBookService {
	return &ChequeBookService{DB: db}
}

func (s *ChequeBookService) List(tenantID int64) ([]models.ChequeBook, error) {
	tx := schemaHelper.Start(s.DB, tenantID)
	var books []models.ChequeBook
	if err := tx.Order("id").Find(&books).Error; err != nil {
		schemaHelper.Rollback(tx)
		return nil, err
	}
	schemaHelper.Commit(tx)
	return books, nil
}

func (s *ChequeBookService) Create(tenantID int64, book *models.ChequeBook) error {
	if err := validateChequeBookRange(book); err != nil {
		return err
	}
	tx := schemaHelper.Start(s.DB, tenantID)
	var bank models.ExtraAccount
	if err := tx.First(&bank, book.BankExtraAccountID).Error; err != nil {
		schemaHelper.Rollback(tx)
		return ErrInvalidChequeBook
	}
	var accountType models.ExtraAccountType
	if err := tx.First(&accountType, bank.ExtraAccountTypeId).Error; err != nil || accountType.Key != "bank" {
		schemaHelper.Rollback(tx)
		return ErrInvalidChequeBook
	}
	// leaf numbers are only unique per cheque book, so two books of the same bank account and
	// series must never cover the same numbers (that would let one cheque number be issued twice)
	var overlapping int64
	if err := tx.Model(&models.ChequeBook{}).
		Where("bank_extra_account_id = ? AND series = ? AND start_number <= ? AND end_number >= ?",
			book.BankExtraAccountID, book.Series, book.EndNumber, book.StartNumber).
		Count(&overlapping).Error; err != nil {
		schemaHelper.Rollback(tx)
		return err
	}
	if overlapping > 0 {
		schemaHelper.Rollback(tx)
		return ErrChequeRangeOverlap
	}
	book.LeavesCount = int(book.EndNumber - book.StartNumber + 1)
	if book.Status == "" {
		book.Status = "active"
	}
	if err := tx.Create(book).Error; err != nil {
		schemaHelper.Rollback(tx)
		return err
	}
	leaves := make([]models.ChequeLeaf, 0, book.LeavesCount)
	for number := book.StartNumber; number <= book.EndNumber; number++ {
		leaves = append(leaves, models.ChequeLeaf{ChequeBookID: book.ID, Number: number, Status: "unused"})
	}
	if err := tx.Create(&leaves).Error; err != nil {
		schemaHelper.Rollback(tx)
		return fmt.Errorf("create cheque leaves: %w", err)
	}
	schemaHelper.Commit(tx)
	return nil
}

func (s *ChequeBookService) Update(tenantID int64, book *models.ChequeBook) error {
	if book.ID == 0 || book.BankExtraAccountID == 0 || book.Series == "" || (book.Status != "active" && book.Status != "closed") {
		return ErrInvalidChequeBook
	}
	tx := schemaHelper.Start(s.DB, tenantID)
	var current models.ChequeBook
	if err := tx.First(&current, book.ID).Error; err != nil {
		schemaHelper.Rollback(tx)
		return err
	}
	if current.StartNumber != book.StartNumber || current.EndNumber != book.EndNumber {
		schemaHelper.Rollback(tx)
		return ErrInvalidChequeBook
	}
	var bank models.ExtraAccount
	if err := tx.First(&bank, book.BankExtraAccountID).Error; err != nil {
		schemaHelper.Rollback(tx)
		return ErrInvalidChequeBook
	}
	var accountType models.ExtraAccountType
	if err := tx.First(&accountType, bank.ExtraAccountTypeId).Error; err != nil || accountType.Key != "bank" {
		schemaHelper.Rollback(tx)
		return ErrInvalidChequeBook
	}
	if err := tx.Model(&current).Updates(map[string]interface{}{
		"bank_extra_account_id": book.BankExtraAccountID,
		"series":                book.Series,
		"status":                book.Status,
	}).Error; err != nil {
		schemaHelper.Rollback(tx)
		return err
	}
	schemaHelper.Commit(tx)
	return nil
}

func (s *ChequeBookService) Leaves(tenantID int64, bookID uint64) ([]models.ChequeLeaf, error) {
	tx := schemaHelper.Start(s.DB, tenantID)
	var leaves []models.ChequeLeaf
	err := tx.Where("cheque_book_id = ?", bookID).Order("number").Find(&leaves).Error
	if err != nil {
		schemaHelper.Rollback(tx)
		return nil, err
	}
	schemaHelper.Commit(tx)
	return leaves, nil
}

func (s *ChequeBookService) VoidLeaf(tenantID int64, bookID uint64, number int64) error {
	tx := schemaHelper.Start(s.DB, tenantID)
	result := tx.Model(&models.ChequeLeaf{}).
		Where("cheque_book_id = ? AND number = ? AND status = ? AND cheque_id IS NULL", bookID, number, "unused").
		Update("status", "void")
	if result.Error != nil {
		schemaHelper.Rollback(tx)
		return result.Error
	}
	if result.RowsAffected == 0 {
		schemaHelper.Rollback(tx)
		return ErrChequeLeafNotAvailable
	}
	schemaHelper.Commit(tx)
	return nil
}

func (s *ChequeBookService) IssueLeaf(tenantID int64, bookID uint64, number int64, chequeID uint64) error {
	tx := schemaHelper.Start(s.DB, tenantID)
	var book models.ChequeBook
	if err := tx.First(&book, bookID).Error; err != nil || book.Status != "active" {
		schemaHelper.Rollback(tx)
		return ErrChequeLeafNotAvailable
	}
	var cheque models.Cheque
	if err := tx.First(&cheque, chequeID).Error; err != nil {
		schemaHelper.Rollback(tx)
		return err
	}
	if cheque.ChequeType != models.PayableCheque {
		schemaHelper.Rollback(tx)
		return ErrInvalidChequeLeaf
	}
	if cheque.ChequeLeafID != nil {
		schemaHelper.Rollback(tx)
		return ErrChequeLeafNotAvailable
	}
	var leaf models.ChequeLeaf
	if err := tx.Where("cheque_book_id = ? AND number = ? AND status = ? AND cheque_id IS NULL", bookID, number, "unused").First(&leaf).Error; err != nil {
		schemaHelper.Rollback(tx)
		return ErrChequeLeafNotAvailable
	}
	result := tx.Model(&models.ChequeLeaf{}).
		Where("id = ? AND status = ? AND cheque_id IS NULL", leaf.ID, "unused").
		Updates(map[string]interface{}{"status": "issued", "cheque_id": cheque.ID})
	if result.Error != nil {
		schemaHelper.Rollback(tx)
		return result.Error
	}
	if result.RowsAffected == 0 {
		schemaHelper.Rollback(tx)
		return ErrChequeLeafNotAvailable
	}
	result = tx.Model(&models.Cheque{}).Where("id = ? AND cheque_leaf_id IS NULL", cheque.ID).Updates(map[string]interface{}{
		"cheque_leaf_id": leaf.ID,
		"cheque_book_id": bookID,
	})
	if result.Error != nil {
		schemaHelper.Rollback(tx)
		return result.Error
	}
	if result.RowsAffected == 0 {
		schemaHelper.Rollback(tx)
		return ErrChequeLeafNotAvailable
	}
	schemaHelper.Commit(tx)
	return nil
}

func (s *ChequeBookService) Delete(tenantID int64, bookID uint64) error {
	tx := schemaHelper.Start(s.DB, tenantID)
	var issued int64
	if err := tx.Model(&models.ChequeLeaf{}).Where("cheque_book_id = ? AND (cheque_id IS NOT NULL OR status IN ?)", bookID, []string{"issued", "returned"}).Count(&issued).Error; err != nil {
		schemaHelper.Rollback(tx)
		return err
	}
	if issued > 0 {
		schemaHelper.Rollback(tx)
		return ErrChequeBookInUse
	}
	if err := tx.Unscoped().Where("cheque_book_id = ?", bookID).Delete(&models.ChequeLeaf{}).Error; err != nil {
		schemaHelper.Rollback(tx)
		return err
	}
	if err := tx.Delete(&models.ChequeBook{}, bookID).Error; err != nil {
		schemaHelper.Rollback(tx)
		return err
	}
	schemaHelper.Commit(tx)
	return nil
}

// validateChequeBookRange validates the structural fields of a new cheque book:
// a bank account and a series are required and the leaf range must be a positive,
// ascending range of at most 10000 leaves.
func validateChequeBookRange(book *models.ChequeBook) error {
	if book.BankExtraAccountID == 0 || book.Series == "" || book.StartNumber <= 0 ||
		book.EndNumber < book.StartNumber || book.EndNumber-book.StartNumber > 9999 {
		return ErrInvalidChequeBook
	}
	return nil
}

// chequeLeafNumbers returns every leaf number of a cheque book range; numbers are unique by construction.
func chequeLeafNumbers(start, end int64) []int64 {
	numbers := make([]int64, 0, end-start+1)
	for n := start; n <= end; n++ {
		numbers = append(numbers, n)
	}
	return numbers
}

// chequeRangesOverlap reports whether two inclusive number ranges share at least one number.
func chequeRangesOverlap(aStart, aEnd, bStart, bEnd int64) bool {
	return aStart <= bEnd && bStart <= aEnd
}
