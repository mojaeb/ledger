package validators

import (
	"testing"

	"goledger/goledger-core/models"
)

func TestJournalValidatorRequiresBalancedSingleSidedLines(t *testing.T) {
	validator := JournalValidator{}

	tests := []struct {
		name         string
		transactions []*models.Transaction
		wantError    bool
	}{
		{
			name: "balanced decimal amounts",
			transactions: []*models.Transaction{
				{Debit: 0.1},
				{Debit: 0.2},
				{Credit: 0.3},
			},
		},
		{
			name: "unbalanced amounts",
			transactions: []*models.Transaction{
				{Debit: 10},
				{Credit: 9},
			},
			wantError: true,
		},
		{
			name: "both sides on one line",
			transactions: []*models.Transaction{
				{Debit: 10, Credit: 10},
			},
			wantError: true,
		},
		{
			name: "negative amount",
			transactions: []*models.Transaction{
				{Debit: -10},
				{Credit: -10},
			},
			wantError: true,
		},
		{
			name: "nil line",
			transactions: []*models.Transaction{
				nil,
			},
			wantError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			journal := &models.Journal{BookID: 1, Transactions: tt.transactions}
			err := validator.Validate(journal)
			if (err != nil) != tt.wantError {
				t.Fatalf("Validate() error = %v, wantError %v", err, tt.wantError)
			}
		})
	}
}
