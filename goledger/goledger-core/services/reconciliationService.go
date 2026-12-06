package services

import (
	"time"

	"goledger/goledger-core/models"
	"goledger/goledger-core/schemaHelper"
	"gorm.io/gorm"
)

// ReconciliationService runs the integrity rules and stores the findings. It never corrects data.
type ReconciliationService struct {
	DB    *gorm.DB
	rules []ReconRule
}

func NewReconciliationService(db *gorm.DB) *ReconciliationService {
	return &ReconciliationService{DB: db, rules: defaultReconRules()}
}

// Run executes all rules on the book and stores the run with its issues.
func (s *ReconciliationService) Run(tenantID int64, bookID uint64) (*models.ReconciliationRun, error) {
	tx := schemaHelper.Start(s.DB, tenantID)
	issues := RunReconRules(tx, bookID, s.rules)
	now := time.Now()
	run := &models.ReconciliationRun{BookId: bookID, FinishedAt: &now, IssueCount: len(issues), Issues: issues}
	if err := tx.Create(run).Error; err != nil {
		schemaHelper.Rollback(tx)
		return nil, err
	}
	if err := schemaHelper.Commit(tx).Error; err != nil {
		return nil, err
	}
	return run, nil
}

// Issues lists the issues of a run (0 = the latest run of the book), optionally only the open ones.
func (s *ReconciliationService) Issues(tenantID int64, bookID, runID uint64, onlyOpen bool) ([]models.ReconciliationIssue, error) {
	tx := schemaHelper.Start(s.DB, tenantID)
	if runID == 0 {
		var runs []models.ReconciliationRun
		if err := tx.Where("book_id = ?", bookID).Order("id desc").Limit(1).Find(&runs).Error; err != nil {
			schemaHelper.Rollback(tx)
			return nil, err
		}
		if len(runs) == 0 {
			schemaHelper.Commit(tx)
			return []models.ReconciliationIssue{}, nil
		}
		runID = runs[0].ID
	}
	query := tx.Where("book_id = ? AND run_id = ?", bookID, runID)
	if onlyOpen {
		query = query.Where("status = ?", models.IssueOpen)
	}
	var issues []models.ReconciliationIssue
	if err := query.Order("severity asc, id asc").Limit(1000).Find(&issues).Error; err != nil {
		schemaHelper.Rollback(tx)
		return nil, err
	}
	schemaHelper.Commit(tx)
	return issues, nil
}

// Ignore marks an issue as acknowledged (the data is not changed).
func (s *ReconciliationService) Ignore(tenantID int64, bookID, issueID uint64) error {
	tx := schemaHelper.Start(s.DB, tenantID)
	res := tx.Model(&models.ReconciliationIssue{}).Where("id = ? AND book_id = ?", issueID, bookID).Update("status", models.IssueIgnored)
	if res.Error != nil {
		schemaHelper.Rollback(tx)
		return res.Error
	}
	if res.RowsAffected == 0 {
		schemaHelper.Rollback(tx)
		return gorm.ErrRecordNotFound
	}
	return schemaHelper.Commit(tx).Error
}
