package services

import (
	"fmt"

	"goledger/goledger-core/models"
	"gorm.io/gorm"
)

// ReconFinding is one problem found by a rule.
type ReconFinding struct {
	RefTable string
	RefID    uint64
	Message  string
}

// ReconRule is one data-integrity check. Adding a rule means adding one entry to defaultReconRules.
type ReconRule struct {
	Name     string
	Severity string
	Check    func(tx *gorm.DB, bookID uint64) ([]ReconFinding, error)
}

// RunReconRules runs every rule. A rule that fails to execute does not stop the run: it is reported as an
// error issue of its own, so a broken rule can never hide the findings of the others.
func RunReconRules(tx *gorm.DB, bookID uint64, rules []ReconRule) []*models.ReconciliationIssue {
	var issues []*models.ReconciliationIssue
	for _, rule := range rules {
		findings, err := rule.Check(tx, bookID)
		if err != nil {
			issues = append(issues, &models.ReconciliationIssue{
				BookId: bookID, Rule: rule.Name, Severity: models.IssueError, RefTable: "",
				Message: fmt.Sprintf("rule could not run: %v", err), Status: models.IssueOpen,
			})
			continue
		}
		for _, f := range findings {
			issues = append(issues, &models.ReconciliationIssue{
				BookId: bookID, Rule: rule.Name, Severity: rule.Severity,
				RefTable: f.RefTable, RefId: f.RefID, Message: f.Message, Status: models.IssueOpen,
			})
		}
	}
	return issues
}

type reconRow struct {
	ID   uint64
	Diff float64
}

func scanRows(tx *gorm.DB, query string, args ...interface{}) ([]reconRow, error) {
	var rows []reconRow
	if err := tx.Raw(query, args...).Scan(&rows).Error; err != nil {
		return nil, err
	}
	return rows, nil
}

func findingsFrom(rows []reconRow, table string, format func(r reconRow) string) []ReconFinding {
	out := make([]ReconFinding, 0, len(rows))
	for _, r := range rows {
		out = append(out, ReconFinding{RefTable: table, RefID: r.ID, Message: format(r)})
	}
	return out
}

// defaultReconRules are the built-in checks (PostgreSQL). They only read data.
func defaultReconRules() []ReconRule {
	return []ReconRule{
		{
			Name: "journal_unbalanced", Severity: models.IssueError,
			Check: func(tx *gorm.DB, bookID uint64) ([]ReconFinding, error) {
				rows, err := scanRows(tx, `SELECT journal_id AS id, SUM(debit) - SUM(credit) AS diff
					FROM transactions
					WHERE book_id = ? AND deleted_at IS NULL AND COALESCE(voided, false) = false
					GROUP BY journal_id
					HAVING ROUND(CAST(SUM(debit) - SUM(credit) AS numeric), 2) <> 0`, bookID)
				return findingsFrom(rows, "journals", func(r reconRow) string {
					return fmt.Sprintf("سند %d تراز نیست (اختلاف بدهکار و بستانکار: %v)", r.ID, r.Diff)
				}), err
			},
		},
		{
			Name: "journal_without_lines", Severity: models.IssueError,
			Check: func(tx *gorm.DB, bookID uint64) ([]ReconFinding, error) {
				rows, err := scanRows(tx, `SELECT j.id AS id, 0 AS diff FROM journals j
					WHERE j.book_id = ? AND j.deleted_at IS NULL AND NOT EXISTS (
						SELECT 1 FROM transactions t WHERE t.journal_id = j.id AND t.deleted_at IS NULL)`, bookID)
				return findingsFrom(rows, "journals", func(r reconRow) string {
					return fmt.Sprintf("سند %d هیچ ردیفی ندارد", r.ID)
				}), err
			},
		},
		{
			Name: "transaction_orphan", Severity: models.IssueError,
			Check: func(tx *gorm.DB, bookID uint64) ([]ReconFinding, error) {
				rows, err := scanRows(tx, `SELECT t.id AS id, 0 AS diff FROM transactions t
					LEFT JOIN journals j ON j.id = t.journal_id AND j.deleted_at IS NULL
					WHERE t.book_id = ? AND t.deleted_at IS NULL AND j.id IS NULL`, bookID)
				return findingsFrom(rows, "transactions", func(r reconRow) string {
					return fmt.Sprintf("ردیف %d به سندی که وجود ندارد متصل است", r.ID)
				}), err
			},
		},
		{
			Name: "invoice_without_journal", Severity: models.IssueWarning,
			Check: func(tx *gorm.DB, bookID uint64) ([]ReconFinding, error) {
				rows, err := scanRows(tx, `SELECT id, 0 AS diff FROM invoices
					WHERE book_id = ? AND deleted_at IS NULL AND (journal_id IS NULL OR journal_id = 0)`, bookID)
				return findingsFrom(rows, "invoices", func(r reconRow) string {
					return fmt.Sprintf("فاکتور %d سند حسابداری ندارد", r.ID)
				}), err
			},
		},
		{
			Name: "invoice_overpaid", Severity: models.IssueWarning,
			Check: func(tx *gorm.DB, bookID uint64) ([]ReconFinding, error) {
				rows, err := scanRows(tx, `SELECT id, payed_amount - amount AS diff FROM invoices
					WHERE book_id = ? AND deleted_at IS NULL AND payed_amount > amount`, bookID)
				return findingsFrom(rows, "invoices", func(r reconRow) string {
					return fmt.Sprintf("مبلغ تسویه‌شده‌ی فاکتور %d از مبلغ فاکتور بیشتر است (%v)", r.ID, r.Diff)
				}), err
			},
		},
		{
			Name: "asset_depreciation_mismatch", Severity: models.IssueError,
			Check: func(tx *gorm.DB, bookID uint64) ([]ReconFinding, error) {
				rows, err := scanRows(tx, `SELECT a.id AS id, a.accumulated_depreciation - COALESCE(SUM(d.amount), 0) AS diff
					FROM fixed_assets a LEFT JOIN asset_depreciations d ON d.asset_id = a.id AND d.deleted_at IS NULL
					WHERE a.book_id = ? AND a.deleted_at IS NULL
					GROUP BY a.id, a.accumulated_depreciation
					HAVING ROUND(CAST(a.accumulated_depreciation - COALESCE(SUM(d.amount), 0) AS numeric), 2) <> 0`, bookID)
				return findingsFrom(rows, "fixed_assets", func(r reconRow) string {
					return fmt.Sprintf("استهلاک انباشته‌ی دارایی %d با جمع استهلاک‌های ثبت‌شده برابر نیست (%v)", r.ID, r.Diff)
				}), err
			},
		},
		{
			Name: "installment_total_mismatch", Severity: models.IssueError,
			Check: func(tx *gorm.DB, bookID uint64) ([]ReconFinding, error) {
				rows, err := scanRows(tx, `SELECT c.id AS id, SUM(i.amount) - (c.total_amount - c.down_payment + c.interest_amount) AS diff
					FROM installment_contracts c JOIN installment_items i ON i.contract_id = c.id AND i.deleted_at IS NULL
					WHERE c.book_id = ? AND c.deleted_at IS NULL
					GROUP BY c.id, c.total_amount, c.down_payment, c.interest_amount
					HAVING ROUND(CAST(SUM(i.amount) - (c.total_amount - c.down_payment + c.interest_amount) AS numeric), 2) <> 0`, bookID)
				return findingsFrom(rows, "installment_contracts", func(r reconRow) string {
					return fmt.Sprintf("جمع اقساط قرارداد %d با مبلغ قرارداد و سود برابر نیست (%v)", r.ID, r.Diff)
				}), err
			},
		},
	}
}
