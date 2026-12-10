package services

import (
	"os"
	"testing"

	"github.com/stretchr/testify/require"
	"goledger/goledger-core/models"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func TestInvoicePrintPresetsRoundTripAndRespectDocumentType(t *testing.T) {
	dsn := os.Getenv("LEDGER_TEST_POSTGRES_DSN")
	if dsn == "" {
		t.Skip("set LEDGER_TEST_POSTGRES_DSN to run PostgreSQL integration tests")
	}
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	require.NoError(t, err)
	pool, err := db.DB()
	require.NoError(t, err)
	pool.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = pool.Close() })
	require.NoError(t, db.Exec(`CREATE TEMP TABLE print_templates (
		id bigserial PRIMARY KEY, created_at timestamptz DEFAULT now(), updated_at timestamptz DEFAULT now(), deleted_at timestamptz,
		doc_type text, name text, paper text, content text, footer text, is_default boolean
	)`).Error)
	require.NoError(t, db.Exec("INSERT INTO print_templates (id, doc_type, name) VALUES (10, 'receipt', 'Receipt')").Error)

	service := InvoicePrintPresets{DB: db}
	preset := models.InvoicePrintPreset{Name: "Compact", Paper: "thermal", Title: "فاکتور نمونه", Footer: "Footer", HideUnitPrice: true}
	require.NoError(t, service.Save(1, &preset))
	require.NotZero(t, preset.ID)
	preset.HideBusiness = true
	require.NoError(t, service.Save(1, &preset))
	list, err := service.List(1)
	require.NoError(t, err)
	require.Equal(t, []models.InvoicePrintPreset{preset}, list)
	loaded, err := service.Get(1, preset.ID)
	require.NoError(t, err)
	require.Equal(t, preset, loaded)
	_, err = service.Get(1, 10)
	require.ErrorIs(t, err, gorm.ErrRecordNotFound)
	require.ErrorIs(t, service.Delete(1, 10), gorm.ErrRecordNotFound)
	require.NoError(t, service.Delete(1, preset.ID))
	_, err = service.Get(1, preset.ID)
	require.ErrorIs(t, err, gorm.ErrRecordNotFound)
}
