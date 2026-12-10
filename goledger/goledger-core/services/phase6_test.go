package services

import (
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"goledger/goledger-core/enums"
	"goledger/goledger-core/models"
	"gorm.io/gorm"
)

func TestPeriodIsLocked(t *testing.T) {
	lock := time.Date(2026, 3, 20, 15, 0, 0, 0, time.UTC)
	assert.True(t, periodIsLocked(&lock, time.Date(2026, 3, 20, 23, 59, 0, 0, time.UTC)), "the lock day itself is locked")
	assert.True(t, periodIsLocked(&lock, time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)))
	assert.False(t, periodIsLocked(&lock, time.Date(2026, 3, 21, 0, 0, 0, 0, time.UTC)))
	assert.False(t, periodIsLocked(nil, time.Now()))
	zero := time.Time{}
	assert.False(t, periodIsLocked(&zero, time.Now()))
}

func TestJournalExemptFromLock(t *testing.T) {
	types := enums.JournalTypes()
	assert.True(t, journalExemptFromLock(types.StartJournal))
	assert.True(t, journalExemptFromLock(types.EndJournal))
	assert.False(t, journalExemptFromLock(types.NormalJournal))
	assert.False(t, journalExemptFromLock(0))
}

func TestEnsureJournalEditable(t *testing.T) {
	s := enums.JournalStatuses()
	assert.ErrorIs(t, ensureJournalEditable(s.ABSOLUTE), ErrJournalAbsolute)
	for _, status := range []string{s.DRAFT, s.PENDING, s.ACCEPTED, s.REJECTED, ""} {
		assert.NoError(t, ensureJournalEditable(status), status)
	}
}

func TestEnsurePeriodOpenSkipsWithoutBook(t *testing.T) {
	// no database is touched when the book is unknown or the journal is exempt
	assert.NoError(t, EnsurePeriodOpen(nil, 0, time.Now(), enums.JournalTypes().NormalJournal))
	assert.NoError(t, EnsurePeriodOpen(nil, 5, time.Now(), enums.JournalTypes().StartJournal))
}

func TestRunReconRules_CollectsFindingsAndSurvivesBrokenRules(t *testing.T) {
	rules := []ReconRule{
		{Name: "a", Severity: models.IssueError, Check: func(*gorm.DB, uint64) ([]ReconFinding, error) {
			return []ReconFinding{{RefTable: "journals", RefID: 7, Message: "x"}, {RefTable: "journals", RefID: 8, Message: "y"}}, nil
		}},
		{Name: "broken", Severity: models.IssueWarning, Check: func(*gorm.DB, uint64) ([]ReconFinding, error) {
			return nil, errors.New("boom")
		}},
		{Name: "clean", Severity: models.IssueWarning, Check: func(*gorm.DB, uint64) ([]ReconFinding, error) { return nil, nil }},
		{Name: "b", Severity: models.IssueWarning, Check: func(_ *gorm.DB, book uint64) ([]ReconFinding, error) {
			return []ReconFinding{{RefTable: "invoices", RefID: book, Message: "z"}}, nil
		}},
	}
	issues := RunReconRules(nil, 42, rules)
	assert.Len(t, issues, 4)
	assert.Equal(t, "a", issues[0].Rule)
	assert.Equal(t, uint64(7), issues[0].RefId)
	assert.Equal(t, models.IssueError, issues[0].Severity)
	assert.Equal(t, "broken", issues[2].Rule)
	assert.Equal(t, models.IssueError, issues[2].Severity, "a rule that cannot run is itself an error")
	assert.Contains(t, issues[2].Message, "boom")
	assert.Equal(t, "b", issues[3].Rule)
	assert.Equal(t, uint64(42), issues[3].RefId, "the book id reaches the rule")
	for _, i := range issues {
		assert.Equal(t, uint64(42), i.BookId)
		assert.Equal(t, models.IssueOpen, i.Status)
	}
}

func TestDefaultReconRulesAreNamedAndUnique(t *testing.T) {
	seen := map[string]bool{}
	for _, r := range defaultReconRules() {
		assert.NotEmpty(t, r.Name)
		assert.NotNil(t, r.Check)
		assert.Contains(t, []string{models.IssueError, models.IssueWarning}, r.Severity)
		assert.False(t, seen[r.Name], "duplicate rule %s", r.Name)
		seen[r.Name] = true
	}
	assert.GreaterOrEqual(t, len(seen), 6)
}
