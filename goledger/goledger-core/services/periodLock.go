package services

import (
	"errors"
	"time"

	"goledger/goledger-core/enums"
	"goledger/goledger-core/models"
	"gorm.io/gorm"
)

var (
	ErrPeriodLocked   = errors.New("the period is locked: journals dated on or before the lock date cannot be created, changed or deleted")
	ErrJournalAbsolute = errors.New("a permanent (absolute) journal cannot be changed or deleted")
)

// periodIsLocked is true when the date is on or before the lock date (calendar days, time of day ignored).
func periodIsLocked(lockedUntil *time.Time, date time.Time) bool {
	if lockedUntil == nil || lockedUntil.IsZero() {
		return false
	}
	return !dateOnly(date).After(dateOnly(*lockedUntil))
}

// journalExemptFromLock: opening and closing journals are produced by the fiscal-year operations.
func journalExemptFromLock(journalType int) bool {
	types := enums.JournalTypes()
	return journalType == types.StartJournal || journalType == types.EndJournal
}

// EnsurePeriodOpen returns ErrPeriodLocked when the book has a lock covering the date.
// It is called by JournalService for every create/update/delete, so every module (invoices, receipts,
// cheques, payroll, ...) is covered because they all post through journals.
func EnsurePeriodOpen(tx *gorm.DB, bookID uint64, date time.Time, journalType int) error {
	if bookID == 0 || journalExemptFromLock(journalType) {
		return nil
	}
	var locks []models.PeriodLock
	if err := tx.Where("book_id = ?", bookID).Limit(1).Find(&locks).Error; err != nil {
		return err
	}
	if len(locks) == 0 {
		return nil
	}
	if periodIsLocked(locks[0].LockedUntil, date) {
		return ErrPeriodLocked
	}
	return nil
}

// ensureJournalEditable blocks permanent journals.
func ensureJournalEditable(status string) error {
	if status == enums.JournalStatuses().ABSOLUTE {
		return ErrJournalAbsolute
	}
	return nil
}
