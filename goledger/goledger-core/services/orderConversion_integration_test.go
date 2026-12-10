package services

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"goledger/goledger-core/database"
	"goledger/goledger-core/models"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func TestOrderConversionRollsBackInvoiceWhenLinkFails(t *testing.T) {
	dsn := os.Getenv("LEDGER_TEST_POSTGRES_DSN")
	if dsn == "" {
		t.Skip("set LEDGER_TEST_POSTGRES_DSN to run PostgreSQL integration tests")
	}
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{DisableForeignKeyConstraintWhenMigrating: true})
	require.NoError(t, err)
	pool, err := db.DB()
	require.NoError(t, err)
	pool.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = pool.Close() })

	tenantID := time.Now().UnixNano()
	schema := fmt.Sprintf("tenant_%d", tenantID)
	require.NoError(t, db.Exec("CREATE SCHEMA "+schema).Error)
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		require.NoError(t, db.WithContext(ctx).Exec("DROP SCHEMA "+schema+" CASCADE").Error)
	})
	require.NoError(t, db.Exec("SET search_path TO "+schema).Error)
	previousDB := database.DB
	database.DB = db
	defer func() { database.DB = previousDB }()

	require.NoError(t, db.AutoMigrate(
		&models.Order{}, &models.OrderLine{}, &models.OrderInvoice{}, &models.Invoice{}, &models.InvoiceLine{},
		&models.InvoiceConfig{}, &models.Setting{}, &models.Product{},
	))
	for _, sql := range []string{
		"INSERT INTO settings (id) VALUES (1)",
		"INSERT INTO extra_accounts (id, name, code) VALUES (3, 'Customer', 1003)",
		"INSERT INTO products (id, title, is_service, extra_account_id) VALUES (5, 'Service', true, 0)",
		"INSERT INTO invoice_configs (id, invoice_type, payment_type, inventory_sheet_type_id, insert_journal) VALUES (1, 1, 0, 0, false)",
		"INSERT INTO orders (id, type, status, person_id, book_id, version) VALUES (7, 'sale', 'new', 3, 1, 1)",
		"INSERT INTO order_lines (id, order_id, product_id, unit_id, quantity, converted_quantity, book_id) VALUES (9, 7, 5, 0, 4, 0, 1)",
		"ALTER TABLE order_invoices ADD CONSTRAINT injected_order_link_failure CHECK (invoice_id = 0)",
	} {
		require.NoError(t, db.Exec(sql).Error)
	}

	service := NewInvoiceService(db)
	conversion := OrderConversion{OrderID: 7, Version: 1, Quantities: []float64{2}}
	create := func(quant float64) (*models.Invoice, error) {
		date := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
		return service.CreateFromOrder(&models.Invoice{
			Model: models.Model{TenantId: tenantID}, BookId: 1, PersonId: 3, InvoiceType: models.InvoiceTypeSale,
			DateTime: &date, Lines: []*models.InvoiceLine{{ProductId: 5, QuantityUnit: quant, UnitPrice: 75}},
		}, 1, tenantID, false, conversion)
	}
	tables := []string{"orders", "order_lines", "order_invoices", "invoices", "invoice_lines"}
	before := snapshotDocumentTables(t, db, schema, tables)

	_, err = create(1)
	require.ErrorIs(t, err, ErrOrderConversionMismatch)
	_, err = create(2)
	require.Error(t, err)
	require.Contains(t, err.Error(), "injected_order_link_failure")
	require.Equal(t, before, snapshotDocumentTables(t, db, schema, tables))

	require.NoError(t, db.Exec("ALTER TABLE "+schema+".order_invoices DROP CONSTRAINT injected_order_link_failure").Error)
	invoice, err := create(2)
	require.NoError(t, err)
	require.NotZero(t, invoice.ID)
	order, err := NewOrderService(db).Get(tenantID, 7)
	require.NoError(t, err)
	require.Equal(t, models.OrderStatusPartiallyDelivered, order.Status)
	require.Equal(t, 2, order.Version)
	require.EqualValues(t, 2, order.Lines[0].ConvertedQuantity)

	saved := snapshotDocumentTables(t, db, schema, tables)
	_, err = create(2)
	require.ErrorIs(t, err, ErrVersionConflict)
	require.Equal(t, saved, snapshotDocumentTables(t, db, schema, tables))

	conversion.Version = order.Version
	lastInvoice, err := create(2)
	require.NoError(t, err)
	require.NotEqual(t, invoice.ID, lastInvoice.ID)
	order, err = NewOrderService(db).Get(tenantID, 7)
	require.NoError(t, err)
	require.Equal(t, models.OrderStatusCompleted, order.Status)
	require.EqualValues(t, 4, order.Lines[0].ConvertedQuantity)

	t.Run("persist proforma reference", func(t *testing.T) {
		require.NoError(t, db.Exec("INSERT INTO "+schema+".invoices (id, invoice_type, person_id, book_id, version) VALUES (100, 2, 3, 1, 1)").Error)
		converted := func() (*models.Invoice, error) {
			date := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
			return service.CreateFromProforma(&models.Invoice{
				Model: models.Model{TenantId: tenantID}, BookId: 1, PersonId: 3, InvoiceType: models.InvoiceTypeSale,
				DateTime: &date, Lines: []*models.InvoiceLine{{ProductId: 5, QuantityUnit: 2, UnitPrice: 75}},
			}, 1, tenantID, false, ProformaConversion{InvoiceID: 100, Version: 1})
		}
		sale, err := converted()
		require.NoError(t, err)
		var sourceID uint64
		require.NoError(t, db.Table(schema+".invoices").Select("source_proforma_id").Where("id = ?", sale.ID).Row().Scan(&sourceID))
		require.EqualValues(t, 100, sourceID)
		_, err = converted()
		require.ErrorIs(t, err, ErrProformaConverted)
	})

	t.Run("use form settings for rounding and footer", func(t *testing.T) {
		configService := NewInvoiceConfigService(db)
		require.NoError(t, db.Exec("SET search_path TO "+schema).Error)
		require.NoError(t, db.AutoMigrate(&models.Account{}))
		require.NoError(t, db.Exec("INSERT INTO accounts (id, name, code, has_children) VALUES (10, 'Goods', 110, false), (11, 'Parent', 120, true)").Error)
		require.ErrorIs(t, configService.UpdateFormSettings(tenantID, models.InvoiceTypeSale, InvoiceFormSettings{
			GoodsAccountCode: 120, DecimalRoundType: models.DecimalRoundRound,
		}), ErrInvoiceFormSettings)
		require.NoError(t, configService.UpdateFormSettings(tenantID, models.InvoiceTypeSale, InvoiceFormSettings{
			GoodsAccountCode: 110, DecimalRoundType: models.DecimalRoundTruncate, FooterMessage: "  Footer text  ",
		}))
		current, err := configService.FirstByInvoiceType(models.InvoiceTypeSale, int(tenantID))
		require.NoError(t, err)
		require.EqualValues(t, 110, current.GoodsAccountCode)
		date := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
		sale, err := service.Create(&models.Invoice{
			Model: models.Model{TenantId: tenantID}, BookId: 1, PersonId: 3, InvoiceType: models.InvoiceTypeSale,
			DateTime: &date, Lines: []*models.InvoiceLine{{ProductId: 5, QuantityUnit: 1.5, UnitPrice: 5}},
		}, 1, tenantID, false, false)
		require.NoError(t, err)
		require.EqualValues(t, 7, sale.Amount)
		var footer string
		require.NoError(t, db.Table(schema+".invoices").Select("meta->'config'->>'footer_message'").
			Where("id = ?", sale.ID).Row().Scan(&footer))
		require.Equal(t, "Footer text", footer)
	})

	t.Run("quick sale rolls back when the receipt fails", func(t *testing.T) {
		require.NoError(t, db.Exec("SET search_path TO "+schema).Error)
		require.NoError(t, db.AutoMigrate(&models.Book{}, &models.Payment{}, &models.PaymentLine{}, &models.Journal{}, &models.Transaction{}, &models.PeriodLock{}, &models.ExtraAccountType{}))
		for _, sql := range []string{
			"INSERT INTO books (id, name, status, start_date, end_date) VALUES (1, 'Test', 'active', '2026-01-01', '2026-12-31')",
			"INSERT INTO extra_account_types (id, key, name, code) VALUES (1, 'person', 'Person', 10), (2, 'cash', 'Cash', 12)",
			"UPDATE extra_accounts SET extra_account_type_id = 1 WHERE id = 3",
			"INSERT INTO extra_accounts (id, name, code, extra_account_type_id) VALUES (4, 'Cashbox', 1004, 2)",
			"INSERT INTO accounts (id, name, code, parent_id, has_children) VALUES (101, 'Cash', 101, 0, false), (102, 'Receivable', 102, 0, false)",
			"UPDATE accounts SET parent_id = 0 WHERE code = 110",
			"INSERT INTO extra_account_types_accounts (extra_account_type_id, account_id) VALUES (1, 102), (2, 101)",
			"UPDATE settings SET cash_account_code = 101, receivable_account_code = 102 WHERE id = 1",
			"INSERT INTO inventory_sheet_types (id, title, effect) VALUES (1, 'Sale', -1)",
			"UPDATE invoice_configs SET insert_journal = true, inventory_sheet_type_id = 1, payment_type = 1, default_cash_extra_account_code = 1004, services_account_code = 110 WHERE id = 1",
			"ALTER TABLE payments ADD CONSTRAINT injected_receipt_failure CHECK (amount < 0)",
		} {
			require.NoError(t, db.Exec(sql).Error)
		}
		createCash := func() (*models.Invoice, error) {
			date := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
			return service.CreateQuickSale(&models.Invoice{
				Model: models.Model{TenantId: tenantID}, BookId: 1, PersonId: 3, InvoiceType: models.InvoiceTypeSale,
				DateTime: &date, Lines: []*models.InvoiceLine{{ProductId: 5, QuantityUnit: 2, UnitPrice: 75}},
			}, tenantID)
		}
		tables := []string{"invoices", "invoice_lines", "payments", "payment_lines", "journals", "transactions"}
		before := snapshotDocumentTables(t, db, schema, tables)
		_, err := createCash()
		require.Error(t, err)
		require.Contains(t, err.Error(), "injected_receipt_failure")
		require.Equal(t, before, snapshotDocumentTables(t, db, schema, tables))

		require.NoError(t, db.Exec("ALTER TABLE "+schema+".payments DROP CONSTRAINT injected_receipt_failure").Error)
		sale, err := createCash()
		require.NoError(t, err)
		require.NotZero(t, sale.PaymentId)
		require.NotZero(t, sale.JournalId)
		require.True(t, sale.IsCleared)
		require.EqualValues(t, 150, sale.PayedAmount)
		var receipt models.Payment
		require.NoError(t, db.Table(schema+".payments").First(&receipt, sale.PaymentId).Error)
		require.Equal(t, sale.ID, receipt.InvoiceId)
		require.Equal(t, models.RECEIVE, receipt.PaymentType)
		require.EqualValues(t, sale.Amount, receipt.Amount)
		require.NotZero(t, receipt.JournalId)

		require.NoError(t, db.Exec("INSERT INTO "+schema+".orders (id, type, status, person_id, book_id, version) VALUES (8, 'sale', 'new', 3, 1, 1)").Error)
		require.NoError(t, db.Exec("INSERT INTO "+schema+".order_lines (id, order_id, product_id, unit_id, quantity, converted_quantity, unit_price, book_id) VALUES (10, 8, 5, 0, 3, 0, 75, 1)").Error)
		orders := NewOrderService(db)
		order, err := orders.Get(tenantID, 8)
		require.NoError(t, err)
		quantities := []float64{order.Lines[0].Quantity}
		draft, err := orders.DraftInvoice(tenantID, order.ID, quantities)
		require.NoError(t, err)
		date := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
		draft.DateTime = &date
		draft.TenantId = tenantID
		orderSale, err := service.CreateFromOrder(draft, 1, tenantID, true,
			OrderConversion{OrderID: order.ID, Version: order.Version, Quantities: quantities})
		require.NoError(t, err)
		require.NotZero(t, orderSale.PaymentId)
		var orderReceipt models.Payment
		require.NoError(t, db.Table(schema+".payments").First(&orderReceipt, orderSale.PaymentId).Error)
		require.Equal(t, orderSale.ID, orderReceipt.InvoiceId)
		require.Equal(t, order.PersonId, orderReceipt.PersonId)
		require.EqualValues(t, 225, orderReceipt.Amount)
		order, err = orders.Get(tenantID, 8)
		require.NoError(t, err)
		require.Equal(t, models.OrderStatusCompleted, order.Status)
	})

	t.Run("purchase landed cost reaches inventory valuation", func(t *testing.T) {
		require.NoError(t, db.Exec("SET search_path TO "+schema).Error)
		require.NoError(t, db.AutoMigrate(&models.InventorySheet{}, &models.InventoryRecord{}, &models.Warehouse{}))
		for _, sql := range []string{
			"INSERT INTO accounts (id, name, code, parent_id, has_children) VALUES (103, 'Payable', 103, 0, false)",
			"INSERT INTO extra_account_types_accounts (extra_account_type_id, account_id) VALUES (1, 103)",
			"UPDATE settings SET payable_account_code = 103 WHERE id = 1",
			"INSERT INTO warehouses (id, name) VALUES (1, 'Main')",
			"INSERT INTO products (id, title, is_service, extra_account_id, inventory) VALUES (6, 'Inventory item', false, 0, 0)",
			"INSERT INTO inventory_sheet_types (id, title, effect) VALUES (2, 'Purchase', 1)",
			"INSERT INTO invoice_configs (id, invoice_type, payment_type, inventory_sheet_type_id, insert_journal, goods_account_code) VALUES (2, 4, 0, 2, true, 110)",
		} {
			require.NoError(t, db.Exec(sql).Error)
		}

		date := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
		purchase, err := service.Create(&models.Invoice{
			Model: models.Model{TenantId: tenantID}, BookId: 1, PersonId: 3, InvoiceType: models.InvoiceTypePurchase,
			WarehouseId: 1, DateTime: &date, ExtraCostAmount: 30,
			Lines: []*models.InvoiceLine{{ProductId: 6, QuantityUnit: 2, UnitPrice: 100}},
		}, 2, tenantID, false, false)
		require.NoError(t, err)
		require.NotZero(t, purchase.InventorySheetId)
		require.NotZero(t, purchase.JournalId)
		require.EqualValues(t, 230, purchase.Amount)
		require.Empty(t, NewInventoryService(db).CalculateCostAmounts(tenantID, 1, 6, nil))

		var record models.InventoryRecord
		require.NoError(t, db.Table(schema+".inventory_records").Where("inventory_sheet_id = ? AND product_id = ?", purchase.InventorySheetId, 6).First(&record).Error)
		require.True(t, record.CostCalculated)
		require.EqualValues(t, 2, record.Inventory)
		require.EqualValues(t, 230, record.CostAmount)
		require.EqualValues(t, 115, record.CostUnitAmount)
	})
}
