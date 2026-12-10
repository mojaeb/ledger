package services

import (
	"errors"
	"time"

	"goledger/goledger-core/enums"
	"goledger/goledger-core/models"
	"goledger/goledger-core/schemaHelper"
	"gorm.io/gorm"
)

var (
	ErrInvalidLockDate     = errors.New("a lock date is required")
	ErrFinalizeNeedsConfirm = errors.New("finalizing makes journals permanent and cannot be undone: send confirm=true")
)

type PeriodLockService struct {
	DB *gorm.DB
}

func NewPeriodLockService(db *gorm.DB) *PeriodLockService {
	return &PeriodLockService{DB: db}
}

func (s *PeriodLockService) Get(tenantID int64, bookID uint64) (*models.PeriodLock, error) {
	tx := schemaHelper.Start(s.DB, tenantID)
	var locks []models.PeriodLock
	if err := tx.Where("book_id = ?", bookID).Limit(1).Find(&locks).Error; err != nil {
		schemaHelper.Rollback(tx)
		return nil, err
	}
	schemaHelper.Commit(tx)
	if len(locks) == 0 {
		return nil, nil
	}
	return &locks[0], nil
}

// Set creates or replaces the lock of the book.
func (s *PeriodLockService) Set(tenantID int64, bookID uint64, until *time.Time, reason string) (*models.PeriodLock, error) {
	if until == nil || until.IsZero() {
		return nil, ErrInvalidLockDate
	}
	tx := schemaHelper.Start(s.DB, tenantID)
	var locks []models.PeriodLock
	if err := tx.Where("book_id = ?", bookID).Limit(1).Find(&locks).Error; err != nil {
		schemaHelper.Rollback(tx)
		return nil, err
	}
	lock := models.PeriodLock{BookId: bookID, LockedUntil: until, Reason: reason}
	if len(locks) == 1 {
		lock.ID = locks[0].ID
	}
	if err := tx.Save(&lock).Error; err != nil {
		schemaHelper.Rollback(tx)
		return nil, err
	}
	if err := schemaHelper.Commit(tx).Error; err != nil {
		return nil, err
	}
	return &lock, nil
}

func (s *PeriodLockService) Remove(tenantID int64, bookID uint64) error {
	tx := schemaHelper.Start(s.DB, tenantID)
	if err := tx.Unscoped().Where("book_id = ?", bookID).Delete(&models.PeriodLock{}).Error; err != nil {
		schemaHelper.Rollback(tx)
		return err
	}
	return schemaHelper.Commit(tx).Error
}

// FinalizeJournals turns accepted/pending journals dated up to `until` into permanent (absolute) ones.
// Drafts, rejected and voided journals are never touched. It cannot be undone, so it only counts the
// affected journals unless confirm is true.
func (s *PeriodLockService) FinalizeJournals(tenantID int64, bookID uint64, until time.Time, confirm bool) (int64, error) {
	tx := schemaHelper.Start(s.DB, tenantID)
	statuses := enums.JournalStatuses()
	query := tx.Model(&models.Journal{}).
		Where("book_id = ? AND datetime < ? AND status IN ? AND COALESCE(voided, false) = false",
			bookID, dateOnly(until).AddDate(0, 0, 1), []string{statuses.PENDING, statuses.ACCEPTED})
	if !confirm {
		var count int64
		if err := query.Count(&count).Error; err != nil {
			schemaHelper.Rollback(tx)
			return 0, err
		}
		schemaHelper.Rollback(tx)
		return count, ErrFinalizeNeedsConfirm
	}
	res := query.Update("status", statuses.ABSOLUTE)
	if res.Error != nil {
		schemaHelper.Rollback(tx)
		return 0, res.Error
	}
	if err := schemaHelper.Commit(tx).Error; err != nil {
		return 0, err
	}
	return res.RowsAffected, nil
}
