package services

import (
	"testing"

	"github.com/stretchr/testify/require"
	"goledger/goledger-core/models"
)

func TestProformaConversionChecksSourceAndExistingInvoice(t *testing.T) {
	tx := openPostgresTestTransaction(t)
	require.NoError(t, tx.Exec(`CREATE TEMP TABLE invoices (
		id bigint PRIMARY KEY, book_id bigint, person_id bigint, invoice_type integer,
		version integer, source_proforma_id bigint, deleted_at timestamptz
	) ON COMMIT DROP`).Error)
	require.NoError(t, tx.Exec("INSERT INTO invoices (id, book_id, person_id, invoice_type, version) VALUES (10, 1, 3, 2, 4)").Error)

	convert := ProformaConversion{InvoiceID: 10, Version: 4}
	invoice := &models.Invoice{BookId: 2, PersonId: 3, InvoiceType: models.InvoiceTypeSale}
	require.ErrorIs(t, convert.linkInvoice(tx, invoice), ErrProformaMismatch)
	invoice.BookId = 1
	convert.Version = 3
	require.ErrorIs(t, convert.linkInvoice(tx, invoice), ErrVersionConflict)
	convert.Version = 4
	require.NoError(t, convert.linkInvoice(tx, invoice))
	require.EqualValues(t, 10, *invoice.SourceProformaID)

	require.NoError(t, tx.Exec("INSERT INTO invoices (id, source_proforma_id) VALUES (20, 10)").Error)
	require.ErrorIs(t, convert.linkInvoice(tx, invoice), ErrProformaConverted)
	require.NoError(t, tx.Exec("UPDATE invoices SET deleted_at = now() WHERE id = 20").Error)
	require.NoError(t, convert.linkInvoice(tx, invoice))
}
