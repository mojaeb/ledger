package services

import (
	"errors"
	"time"

	"github.com/shopspring/decimal"
	"goledger/goledger-core/enums"
	"goledger/goledger-core/models"
	"goledger/goledger-core/schemaHelper"
	"gorm.io/gorm"
)

var ErrOpeningPeriodNotFinalized = errors.New("the opening period must be finalized before regular operations")
var ErrOpeningJournalNotFound = errors.New("opening journal not found")
var ErrOpeningJournalUnbalanced = errors.New("opening journal must contain balanced transactions before finalization")
var ErrInvalidOpeningDate = errors.New("opening date must be within the fiscal book period")
var ErrBookNotInOpeningPeriod = errors.New("book is not in the opening period")
var ErrOpeningJournalLocked = errors.New("opening journal cannot be changed after the period starts")
var ErrBeforeOpeningDate = errors.New("journal date cannot precede the book opening date")

type OpeningSummary struct {
	BookID      uint64  `json:"book_id"`
	PeriodState string  `json:"period_state"`
	OpeningDate *string `json:"opening_date,omitempty"`
	JournalID   uint64  `json:"journal_id"`
	LineCount   int64   `json:"line_count"`
	TotalDebit  float64 `json:"total_debit"`
	TotalCredit float64 `json:"total_credit"`
	Balanced    bool    `json:"balanced"`
	Variance    float64 `json:"variance"`
}

type OpeningService struct {
	DB *gorm.DB
}

func NewOpeningService(db *gorm.DB) *OpeningService {
	return &OpeningService{DB: db}
}

func (s *OpeningService) Summary(tenantID int64, bookID uint64) (*OpeningSummary, error) {
	tx := schemaHelper.Start(s.DB, tenantID)

	var book models.Book
	if err := tx.First(&book, bookID).Error; err != nil {
		schemaHelper.Rollback(tx)
		return nil, err
	}
	var journal models.Journal
	if err := tx.Where("book_id = ? AND type = ?", bookID, enums.JournalTypes().StartJournal).First(&journal).Error; err != nil {
		schemaHelper.Rollback(tx)
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrOpeningJournalNotFound
		}
		return nil, err
	}
	totals, err := openingJournalTotals(tx, journal.ID)
	if err != nil {
		schemaHelper.Rollback(tx)
		return nil, err
	}
	if err := schemaHelper.Commit(tx).Error; err != nil {
		return nil, err
	}
	var openingDate *string
	if book.OpeningDate != nil {
		formatted := book.OpeningDate.Format("2006-01-02")
		openingDate = &formatted
	}
	return &OpeningSummary{
		BookID:      book.ID,
		PeriodState: book.PeriodState,
		OpeningDate: openingDate,
		JournalID:   journal.ID,
		LineCount:   totals.LineCount,
		TotalDebit:  totals.Debit,
		TotalCredit: totals.Credit,
		Balanced:    totals.LineCount > 0 && totals.Variance.IsZero(),
		Variance:    totals.Variance.InexactFloat64(),
	}, nil
}

func (s *OpeningService) Finalize(tenantID int64, bookID uint64, requestedDate *time.Time) (*OpeningSummary, error) {
	tx := schemaHelper.Start(s.DB, tenantID)
	var book models.Book
	if err := tx.First(&book, bookID).Error; err != nil {
		schemaHelper.Rollback(tx)
		return nil, err
	}
	if book.PeriodState != "opening" {
		schemaHelper.Rollback(tx)
		return nil, ErrBookNotInOpeningPeriod
	}
	openingDate := book.StartDate
	if requestedDate != nil {
		openingDate = *requestedDate
	}
	openingDate = openingDate.UTC()
	if openingDate.Truncate(24*time.Hour).Before(book.StartDate.Truncate(24*time.Hour)) || openingDate.Truncate(24*time.Hour).After(book.EndDate.Truncate(24*time.Hour)) {
		schemaHelper.Rollback(tx)
		return nil, ErrInvalidOpeningDate
	}
	var journal models.Journal
	if err := tx.Where("book_id = ? AND type = ?", bookID, enums.JournalTypes().StartJournal).First(&journal).Error; err != nil {
		schemaHelper.Rollback(tx)
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrOpeningJournalNotFound
		}
		return nil, err
	}
	totals, err := openingJournalTotals(tx, journal.ID)
	if err != nil {
		schemaHelper.Rollback(tx)
		return nil, err
	}
	if totals.LineCount == 0 || !totals.Variance.IsZero() {
		schemaHelper.Rollback(tx)
		return nil, ErrOpeningJournalUnbalanced
	}
	if err := tx.Model(&book).Updates(map[string]interface{}{
		"period_state": "running",
		"opening_date": openingDate,
	}).Error; err != nil {
		schemaHelper.Rollback(tx)
		return nil, err
	}
	if err := schemaHelper.Commit(tx).Error; err != nil {
		return nil, err
	}
	return s.Summary(tenantID, bookID)
}

type journalTotals struct {
	Debit     float64 `gorm:"column:debit"`
	Credit    float64 `gorm:"column:credit"`
	LineCount int64   `gorm:"column:line_count"`
	Variance  decimal.Decimal
}

func openingJournalTotals(tx *gorm.DB, journalID uint64) (journalTotals, error) {
	var rows []models.Transaction
	if err := tx.Where("journal_id = ? AND voided = ?", journalID, false).Find(&rows).Error; err != nil {
		return journalTotals{}, err
	}
	return summarizeOpeningTransactions(rows), nil
}

// summarizeOpeningTransactions sums debit/credit with exact decimal arithmetic (never float addition)
// and ignores voided rows, so the balance check cannot drift because of floating point errors.
func summarizeOpeningTransactions(rows []models.Transaction) journalTotals {
	debit, credit := decimal.Zero, decimal.Zero
	var count int64
	for _, row := range rows {
		if row.Voided {
			continue
		}
		debit = debit.Add(decimal.NewFromFloat(row.Debit))
		credit = credit.Add(decimal.NewFromFloat(row.Credit))
		count++
	}
	return journalTotals{
		Debit: debit.InexactFloat64(), Credit: credit.InexactFloat64(),
		LineCount: count, Variance: debit.Sub(credit),
	}
}
