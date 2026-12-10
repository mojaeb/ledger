package models

import "time"

// PeriodLock forbids creating, editing or deleting journals dated on or before LockedUntil in one book.
// Opening and closing journals are exempt (they are produced by the fiscal-year operations).
type PeriodLock struct {
	Model
	BookId      uint64     `json:"book_id" gorm:"not null;uniqueIndex"`
	LockedUntil *time.Time `json:"locked_until"`
	Reason      string     `json:"reason"`
}

// Reconciliation issue severities and statuses
const (
	IssueError   = "error"
	IssueWarning = "warning"

	IssueOpen    = "open"
	IssueIgnored = "ignored"
)

// ReconciliationRun is one execution of the data-integrity rules on a book.
type ReconciliationRun struct {
	Model
	BookId     uint64                 `json:"book_id" gorm:"index"`
	FinishedAt *time.Time             `json:"finished_at"`
	IssueCount int                    `json:"issue_count"`
	Issues     []*ReconciliationIssue `json:"issues,omitempty" gorm:"foreignKey:RunId"`
}

// ReconciliationIssue is a problem found by a rule. Reconciliation only reports; nothing is changed.
type ReconciliationIssue struct {
	Model
	RunId    uint64 `json:"run_id" gorm:"index"`
	BookId   uint64 `json:"book_id" gorm:"index"`
	Rule     string `json:"rule" gorm:"type:varchar(60);index"`
	Severity string `json:"severity" gorm:"type:varchar(10)"`
	RefTable string `json:"ref_table" gorm:"type:varchar(60)"`
	RefId    uint64 `json:"ref_id"`
	Message  string `json:"message"`
	Status   string `json:"status" gorm:"type:varchar(10);default:open;index"`
}
