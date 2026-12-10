package services

import (
	"errors"
	"fmt"
	"time"

	"goledger/goledger-core/models"
	"goledger/goledger-core/schemaHelper"
	"gorm.io/gorm"
)

var (
	ErrUnknownGroupBy       = errors.New("unknown group_by value")
	ErrInvalidRange         = errors.New("the date range is invalid: from must not be after to")
	ErrInvalidReportRequest = errors.New("invalid report request")
)

// AdvancedReportService runs the read-only sales, profit, price-list and stock reports. Sales are net of returns (sale invoices minus sale returns);
// pre-invoices are never counted. Nothing here creates or changes any data.
type AdvancedReportService struct {
	DB *gorm.DB
}

func NewAdvancedReportService(db *gorm.DB) *AdvancedReportService {
	return &AdvancedReportService{DB: db}
}

// ReportRange is the inclusive date range of a report.
type ReportRange struct {
	From time.Time
	To   time.Time
}

// DefaultRange is the current Jalali month.
func DefaultRange(now time.Time) ReportRange {
	from, to := JalaliMonthRange(now)
	return ReportRange{From: from, To: to}
}

func (r ReportRange) validate() error {
	if r.From.IsZero() || r.To.IsZero() || dateOnly(r.From).After(dateOnly(r.To)) {
		return ErrInvalidRange
	}
	return nil
}

// bounds returns [from, to+1day) so the whole last day is included.
func (r ReportRange) bounds() (time.Time, time.Time) {
	return dateOnly(r.From), dateOnly(r.To).AddDate(0, 0, 1)
}

// salesDimension describes one group_by option. Only these fixed SQL fragments are ever used, so user
// input never reaches the query text.
type salesDimension struct {
	key, label, joins string
}

var salesDimensions = map[string]salesDimension{
	"customer": {key: "i.person_id", label: "COALESCE(p.name,'')", joins: "LEFT JOIN extra_accounts p ON p.id = i.person_id"},
	"visitor":  {key: "i.visitor_id", label: "COALESCE(v.name,'')", joins: "LEFT JOIN extra_accounts v ON v.id = i.visitor_id"},
	"product":  {key: "l.product_id", label: "COALESCE(pr.title,'')", joins: "LEFT JOIN products pr ON pr.id = l.product_id"},
	"category": {key: "COALESCE(pr.category_id,0)", label: "COALESCE(c.name,'')",
		joins: "LEFT JOIN products pr ON pr.id = l.product_id LEFT JOIN product_categories c ON c.id = pr.category_id"},
	"invoice": {key: "i.id", label: "CAST(i.serial AS text)", joins: ""},
}

// SalesRow is one group of the sales report.
type SalesRow struct {
	Key        uint64  `json:"key"`
	Label      string  `json:"label"`
	Quantity   float64 `json:"quantity"`
	Amount     float64 `json:"amount"`
	Invoices   int     `json:"invoices"`
	Commission float64 `json:"commission,omitempty"`
}

// SalesReport is a paged sales report.
type SalesReport struct {
	Rows        []SalesRow `json:"rows"`
	Total       int64      `json:"total"`
	Page        int        `json:"page"`
	PerPage     int        `json:"per_page"`
	TotalAmount float64    `json:"total_amount"`
	TotalQty    float64    `json:"total_quantity"`
}

const salesCore = `FROM invoice_lines l
	JOIN invoices i ON i.id = l.invoice_id AND i.deleted_at IS NULL
	%s
	WHERE l.deleted_at IS NULL AND i.book_id = ? AND i.invoice_type IN (1, 3) AND i.date_time >= ? AND i.date_time < ?`

func salesSelect(d salesDimension) string {
	return `SELECT ` + d.key + ` AS key, ` + d.label + ` AS label,
		COALESCE(SUM(CASE WHEN i.invoice_type = 3 THEN -l.quantity_unit ELSE l.quantity_unit END),0) AS quantity,
		COALESCE(SUM(CASE WHEN i.invoice_type = 3 THEN -l.amount_net ELSE l.amount_net END),0) AS amount,
		COUNT(DISTINCT i.id) AS invoices ` + fmt.Sprintf(salesCore, d.joins) + ` GROUP BY ` + d.key + `, ` + d.label
}

func visitorSalesSelect(d salesDimension) string {
	return `SELECT key, label, SUM(quantity) AS quantity, SUM(amount) AS amount,
		COUNT(*) AS invoices, SUM(commission) AS commission FROM (
		SELECT i.visitor_id AS key, COALESCE(v.name, '') AS label,
			COALESCE(SUM(CASE WHEN i.invoice_type = 3 THEN -l.quantity_unit ELSE l.quantity_unit END), 0) AS quantity,
			COALESCE(SUM(CASE WHEN i.invoice_type = 3 THEN -l.amount_net ELSE l.amount_net END), 0) AS amount,
			COALESCE(CASE WHEN i.invoice_type = 3 THEN -i.commission_amount ELSE i.commission_amount END, 0) AS commission ` +
		fmt.Sprintf(salesCore, d.joins) + ` GROUP BY i.id, v.name
	) invoices_by_visitor GROUP BY key, label`
}

// Sales groups net sales by customer, visitor, product, category or invoice. commissionPercent is only
// used for the visitor grouping.
func (s *AdvancedReportService) Sales(tenantID int64, bookID uint64, groupBy string, rng ReportRange, page, perPage int, commissionPercent float64) (*SalesReport, error) {
	dim, ok := salesDimensions[groupBy]
	if !ok {
		return nil, ErrUnknownGroupBy
	}
	if err := rng.validate(); err != nil {
		return nil, err
	}
	from, to := rng.bounds()
	limit, offset, page, perPage := NormalizePaging(page, perPage)
	inner := salesSelect(dim)
	if groupBy == "visitor" {
		inner = visitorSalesSelect(dim)
	}

	tx := schemaHelper.Start(s.DB, tenantID)
	defer schemaHelper.Rollback(tx) // read-only: nothing to commit

	var rows []SalesRow
	if err := tx.Raw(inner+` ORDER BY amount DESC, key ASC LIMIT ? OFFSET ?`, bookID, from, to, limit, offset).Scan(&rows).Error; err != nil {
		return nil, err
	}
	type totals struct {
		Total  int64
		Amount float64
		Qty    float64
	}
	var t totals
	if err := tx.Raw(`SELECT COUNT(*) AS total, COALESCE(SUM(amount),0) AS amount, COALESCE(SUM(quantity),0) AS qty FROM (`+inner+`) g`,
		bookID, from, to).Scan(&t).Error; err != nil {
		return nil, err
	}
	if groupBy == "visitor" && commissionPercent > 0 {
		for i := range rows {
			rows[i].Commission = CommissionOf(rows[i].Amount, commissionPercent)
		}
	}
	return &SalesReport{Rows: rows, Total: t.Total, Page: page, PerPage: perPage, TotalAmount: t.Amount, TotalQty: t.Qty}, nil
}

// SalesByJalaliMonth returns the monthly sales used by the dashboard chart.
func (s *AdvancedReportService) SalesByJalaliMonth(tenantID int64, bookID uint64, rng ReportRange) ([]PeriodAmount, error) {
	if err := rng.validate(); err != nil {
		return nil, err
	}
	from, to := rng.bounds()
	tx := schemaHelper.Start(s.DB, tenantID)
	defer schemaHelper.Rollback(tx)
	type dayRow struct {
		Day      time.Time
		Amount   float64
		Quantity float64
		Invoices int
	}
	var rows []dayRow
	err := tx.Raw(`SELECT CAST(i.date_time AS date) AS day,
			COALESCE(SUM(CASE WHEN i.invoice_type = 3 THEN -l.amount_net ELSE l.amount_net END),0) AS amount,
			COALESCE(SUM(CASE WHEN i.invoice_type = 3 THEN -l.quantity_unit ELSE l.quantity_unit END),0) AS quantity,
			COUNT(DISTINCT i.id) AS invoices
		FROM invoice_lines l JOIN invoices i ON i.id = l.invoice_id AND i.deleted_at IS NULL
		WHERE l.deleted_at IS NULL AND i.book_id = ? AND i.invoice_type IN (1, 3) AND i.date_time >= ? AND i.date_time < ?
		GROUP BY CAST(i.date_time AS date)`, bookID, from, to).Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	days := make([]DayAmount, 0, len(rows))
	for _, r := range rows {
		days = append(days, DayAmount{Date: r.Day, Amount: r.Amount, Quantity: r.Quantity, Count: r.Invoices})
	}
	return AggregateByJalaliMonth(days), nil
}

// ProfitReport is a paged profit report.
type ProfitReport struct {
	Rows                    []ProfitRow `json:"rows"`
	Total                   int         `json:"total"`
	Page                    int         `json:"page"`
	PerPage                 int         `json:"per_page"`
	TotalSales              float64     `json:"total_sales"`
	TotalCost               float64     `json:"total_cost"`
	TotalProfit             float64     `json:"total_profit"`
	UncalculatedCostRecords int64       `json:"uncalculated_cost_records"` // profit is incomplete while > 0
}

var profitKeys = map[string]string{
	"invoice":  "i.id",
	"product":  "r.product_id",
	"customer": "i.person_id",
}

// Profit = net sales - cost of the goods sold, per invoice, product or customer. The cost comes from the
// inventory records of the sale (cost_amount, filled by the cost calculation). Records whose cost was not
// calculated yet are counted so the screen can warn that the profit is not final.
func (s *AdvancedReportService) Profit(tenantID int64, bookID uint64, groupBy string, rng ReportRange, page, perPage int) (*ProfitReport, error) {
	costKey, ok := profitKeys[groupBy]
	if !ok {
		return nil, ErrUnknownGroupBy
	}
	if err := rng.validate(); err != nil {
		return nil, err
	}
	from, to := rng.bounds()
	dim := salesDimensions[groupBy]

	tx := schemaHelper.Start(s.DB, tenantID)
	defer schemaHelper.Rollback(tx)

	var salesRows []SalesRow
	if err := tx.Raw(salesSelect(dim), bookID, from, to).Scan(&salesRows).Error; err != nil {
		return nil, err
	}
	type costRow struct {
		Key          uint64
		Amount       float64
		Uncalculated int64
	}
	var costRows []costRow
	err := tx.Raw(`SELECT `+costKey+` AS key,
			COALESCE(SUM(r.cost_amount * -r.inventory_effect),0) AS amount,
			COALESCE(SUM(CASE WHEN r.cost_calculated THEN 0 ELSE 1 END),0) AS uncalculated
		FROM inventory_records r
		JOIN inventory_sheets s ON s.id = r.inventory_sheet_id AND s.deleted_at IS NULL
		JOIN invoices i ON i.id = s.invoice_id AND i.deleted_at IS NULL
		WHERE r.deleted_at IS NULL AND i.book_id = ? AND i.invoice_type IN (1, 3) AND i.date_time >= ? AND i.date_time < ?
		GROUP BY `+costKey, bookID, from, to).Scan(&costRows).Error
	if err != nil {
		return nil, err
	}

	sales := make([]KeyedAmount, 0, len(salesRows))
	for _, r := range salesRows {
		sales = append(sales, KeyedAmount{Key: r.Key, Label: r.Label, Amount: r.Amount})
	}
	costs := make([]KeyedAmount, 0, len(costRows))
	var uncalculated int64
	for _, r := range costRows {
		costs = append(costs, KeyedAmount{Key: r.Key, Amount: r.Amount})
		uncalculated += r.Uncalculated
	}
	merged := MergeProfit(sales, costs)
	report := &ProfitReport{Total: len(merged), UncalculatedCostRecords: uncalculated}
	for _, r := range merged {
		report.TotalSales = AddPayed(report.TotalSales, r.Sales)
		report.TotalCost = AddPayed(report.TotalCost, r.Cost)
		report.TotalProfit = AddPayed(report.TotalProfit, r.Profit)
	}
	_, _, report.Page, report.PerPage = NormalizePaging(page, perPage)
	report.Rows = pageOf(merged, page, perPage)
	return report, nil
}

// PriceListRow is one product of the price list.
type PriceListRow struct {
	ProductId    uint64  `json:"product_id"`
	Code         string  `json:"code"`
	Title        string  `json:"title"`
	Price        float64 `json:"price"`
	BigUnitPrice float64 `json:"big_unit_price"`
	MinPrice     float64 `json:"min_price"`
	MaxPrice     float64 `json:"max_price"`
}

// PriceList lists the prices of one price level (paged), ordered by product title.
func (s *AdvancedReportService) PriceList(tenantID int64, priceLevelID uint64, page, perPage int) ([]PriceListRow, int64, error) {
	if priceLevelID == 0 {
		return nil, 0, ErrInvalidReportRequest
	}
	limit, offset, _, _ := NormalizePaging(page, perPage)
	tx := schemaHelper.Start(s.DB, tenantID)
	defer schemaHelper.Rollback(tx)
	var total int64
	if err := tx.Table("product_prices pp").Joins("JOIN products pr ON pr.id = pp.product_id AND pr.deleted_at IS NULL").
		Where("pp.price_level_id = ? AND pp.deleted_at IS NULL", priceLevelID).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var rows []PriceListRow
	err := tx.Raw(`SELECT pr.id AS product_id, pr.code AS code, pr.title AS title, pp.price AS price,
			pp.big_unit_price AS big_unit_price, pp.min_price AS min_price, pp.max_price AS max_price
		FROM product_prices pp JOIN products pr ON pr.id = pp.product_id AND pr.deleted_at IS NULL
		WHERE pp.price_level_id = ? AND pp.deleted_at IS NULL
		ORDER BY pr.title ASC, pr.id ASC LIMIT ? OFFSET ?`, priceLevelID, limit, offset).Scan(&rows).Error
	return rows, total, err
}

// StockRow is the stock and its value (quantity * mean cost) of one product, optionally per warehouse.
type StockRow struct {
	ProductId   uint64  `json:"product_id"`
	Title       string  `json:"title"`
	WarehouseId uint64  `json:"warehouse_id,omitempty"`
	Quantity    float64 `json:"quantity"`
	UnitCost    float64 `json:"unit_cost"`
	Value       float64 `json:"value"`
}

// StockValuation lists products with a non-zero stock. warehouseID filters one warehouse; byWarehouse
// splits each product per warehouse.
func (s *AdvancedReportService) StockValuation(tenantID int64, bookID, warehouseID uint64, byWarehouse bool, page, perPage int) ([]StockRow, float64, error) {
	limit, offset, _, _ := NormalizePaging(page, perPage)
	tx := schemaHelper.Start(s.DB, tenantID)
	defer schemaHelper.Rollback(tx)

	args := []interface{}{bookID}
	where := `r.deleted_at IS NULL AND r.book_id = ?`
	if warehouseID != 0 {
		where += ` AND r.warehouse_id = ?`
		args = append(args, warehouseID)
	}
	warehouseSel, groupBy := `0`, `r.product_id, pr.title, pr.cost_mean_amount`
	if byWarehouse {
		warehouseSel, groupBy = `r.warehouse_id`, `r.product_id, pr.title, pr.cost_mean_amount, r.warehouse_id`
	}
	inner := `SELECT r.product_id AS product_id, pr.title AS title, ` + warehouseSel + ` AS warehouse_id,
			COALESCE(SUM(r.quantity * r.inventory_effect),0) AS quantity,
			COALESCE(pr.cost_mean_amount,0) AS unit_cost,
			COALESCE(SUM(r.quantity * r.inventory_effect),0) * COALESCE(pr.cost_mean_amount,0) AS value
		FROM inventory_records r JOIN products pr ON pr.id = r.product_id
		WHERE ` + where + ` GROUP BY ` + groupBy + ` HAVING COALESCE(SUM(r.quantity * r.inventory_effect),0) <> 0`

	var totalValue float64
	if err := tx.Raw(`SELECT COALESCE(SUM(value),0) FROM (`+inner+`) g`, args...).Scan(&totalValue).Error; err != nil {
		return nil, 0, err
	}
	var rows []StockRow
	pageArgs := append(append([]interface{}{}, args...), limit, offset)
	if err := tx.Raw(inner+` ORDER BY title ASC, product_id ASC LIMIT ? OFFSET ?`, pageArgs...).Scan(&rows).Error; err != nil {
		return nil, 0, err
	}
	return rows, totalValue, nil
}

// ---- saved reports ("my reports") ------------------------------------------------------------

func (s *AdvancedReportService) SaveReport(tenantID int64, bookID uint64, username string, r *models.SavedReport) error {
	if username == "" || r == nil || r.ReportKey == "" || r.Name == "" {
		return ErrInvalidReportRequest
	}
	r.ID, r.Username, r.BookId = 0, username, bookID
	tx := schemaHelper.Start(s.DB, tenantID)
	if err := tx.Create(r).Error; err != nil {
		schemaHelper.Rollback(tx)
		return err
	}
	return schemaHelper.Commit(tx).Error
}

func (s *AdvancedReportService) ListSavedReports(tenantID int64, bookID uint64, username, reportKey string) ([]models.SavedReport, error) {
	tx := schemaHelper.Start(s.DB, tenantID)
	defer schemaHelper.Rollback(tx)
	query := tx.Where("username = ? AND book_id = ?", username, bookID)
	if reportKey != "" {
		query = query.Where("report_key = ?", reportKey)
	}
	var list []models.SavedReport
	err := query.Order("name asc").Find(&list).Error
	return list, err
}

// DeleteSavedReport deletes only the caller's own saved report.
func (s *AdvancedReportService) DeleteSavedReport(tenantID int64, bookID uint64, username string, id uint64) error {
	tx := schemaHelper.Start(s.DB, tenantID)
	res := tx.Where("id = ? AND username = ? AND book_id = ?", id, username, bookID).Delete(&models.SavedReport{})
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
