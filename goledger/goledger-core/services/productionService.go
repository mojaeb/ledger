package services

import (
	"errors"
	"time"

	"goledger/goledger-core/models"
	"goledger/goledger-core/schemaHelper"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var (
	ErrFormulaExists          = errors.New("this product already has an active formula; edit it to create a new version")
	ErrFormulaInactive        = errors.New("the formula is not active")
	ErrProductionOrderInvalid = errors.New("invalid production order: an existing formula, a positive quantity and two warehouses are required")
	ErrProductionNotDraft     = errors.New("only a draft production order can be finalized or canceled")
	ErrProductionMaterial     = errors.New("a consumed material is not part of the order")
)

// ProductionService manages formulas (versioned), estimates and production orders.
type ProductionService struct {
	DB *gorm.DB
}

func NewProductionService(db *gorm.DB) *ProductionService {
	return &ProductionService{DB: db}
}

func toFormula(f *models.ProductionFormula) Formula {
	out := Formula{ID: f.ID, ProductID: f.ProductId, OutputQty: f.OutputQty, LaborCost: f.LaborCost, OverheadCost: f.OverheadCost}
	for _, it := range f.Items {
		out.Items = append(out.Items, FormulaItem{MaterialProductID: it.MaterialProductId, Qty: it.Qty,
			AltGroup: it.AltGroup, WastePercent: it.WastePercent, Priority: it.Priority})
	}
	return out
}

// activeFormulas maps product -> its active formula (every formula of the book that is active).
func activeFormulas(tx *gorm.DB, bookID uint64) (map[uint64]Formula, error) {
	var list []*models.ProductionFormula
	if err := tx.Preload("Items").Where("book_id = ? AND is_active = ?", bookID, true).Find(&list).Error; err != nil {
		return nil, err
	}
	out := make(map[uint64]Formula, len(list))
	for _, f := range list {
		out[f.ProductId] = toFormula(f)
	}
	return out, nil
}

// reachableProducts lists the root's product ids and every material reachable through the formulas.
func reachableProducts(root Formula, formulas map[uint64]Formula) []uint64 {
	seen := map[uint64]bool{}
	var out []uint64
	var visit func(f Formula, depth int)
	visit = func(f Formula, depth int) {
		if depth > maxFormulaDepth {
			return
		}
		for _, it := range f.Items {
			if !seen[it.MaterialProductID] {
				seen[it.MaterialProductID] = true
				out = append(out, it.MaterialProductID)
				if sub, ok := formulas[it.MaterialProductID]; ok {
					visit(sub, depth+1)
				}
			}
		}
	}
	visit(root, 0)
	return out
}

func productCosts(tx *gorm.DB, ids []uint64) (map[uint64]float64, error) {
	out := map[uint64]float64{}
	if len(ids) == 0 {
		return out, nil
	}
	var rows []struct {
		ID   uint64
		Cost float64
	}
	if err := tx.Model(&models.Product{}).Select("id, COALESCE(cost_mean_amount,0) AS cost").Where("id IN ?", ids).Scan(&rows).Error; err != nil {
		return nil, err
	}
	for _, r := range rows {
		out[r.ID] = r.Cost
	}
	return out, nil
}

// ---- formulas -------------------------------------------------------------------------------

func (s *ProductionService) saveNewVersion(tx *gorm.DB, bookID uint64, f *models.ProductionFormula, rootID uint64, version int) error {
	f.ID, f.BookId, f.Version, f.IsActive, f.RootId = 0, bookID, version, true, rootID
	for _, it := range f.Items {
		it.ID, it.FormulaId = 0, 0
	}
	if err := tx.Omit("Product").Create(f).Error; err != nil {
		return err
	}
	if rootID == 0 {
		f.RootId = f.ID
		return tx.Model(f).Update("root_id", f.ID).Error
	}
	return nil
}

// CreateFormula stores the first version of a product's formula. Saving it must not create a loop of formulas.
func (s *ProductionService) CreateFormula(tenantID int64, bookID uint64, f *models.ProductionFormula) error {
	if f == nil {
		return ErrInvalidFormula
	}
	candidate := toFormula(f)
	tx := schemaHelper.Start(s.DB, tenantID)
	active, err := activeFormulas(tx, bookID)
	if err != nil {
		schemaHelper.Rollback(tx)
		return err
	}
	if _, exists := active[f.ProductId]; exists {
		schemaHelper.Rollback(tx)
		return ErrFormulaExists
	}
	if err := DetectFormulaCycle(candidate, active); err != nil {
		schemaHelper.Rollback(tx)
		return err
	}
	if err := s.saveNewVersion(tx, bookID, f, 0, 1); err != nil {
		schemaHelper.Rollback(tx)
		return err
	}
	return schemaHelper.Commit(tx).Error
}

// UpdateFormula never edits a saved formula: it saves the changes as the next version and retires the old one.
// Orders made earlier keep pointing at the version they used.
func (s *ProductionService) UpdateFormula(tenantID int64, bookID, id uint64, changes *models.ProductionFormula) (*models.ProductionFormula, error) {
	if changes == nil {
		return nil, ErrInvalidFormula
	}
	tx := schemaHelper.Start(s.DB, tenantID)
	var old models.ProductionFormula
	if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("book_id = ?", bookID).First(&old, id).Error; err != nil {
		schemaHelper.Rollback(tx)
		return nil, err
	}
	if !old.IsActive {
		schemaHelper.Rollback(tx)
		return nil, ErrFormulaInactive
	}
	changes.ProductId = old.ProductId // the product of a formula chain never changes
	candidate := toFormula(changes)
	active, err := activeFormulas(tx, bookID)
	if err != nil {
		schemaHelper.Rollback(tx)
		return nil, err
	}
	delete(active, old.ProductId) // the old version is being replaced
	if err := DetectFormulaCycle(candidate, active); err != nil {
		schemaHelper.Rollback(tx)
		return nil, err
	}
	if err := tx.Model(&old).Update("is_active", false).Error; err != nil {
		schemaHelper.Rollback(tx)
		return nil, err
	}
	root := old.RootId
	if root == 0 {
		root = old.ID
	}
	if err := s.saveNewVersion(tx, bookID, changes, root, old.Version+1); err != nil {
		schemaHelper.Rollback(tx)
		return nil, err
	}
	if err := schemaHelper.Commit(tx).Error; err != nil {
		return nil, err
	}
	return changes, nil
}

func (s *ProductionService) DeactivateFormula(tenantID int64, bookID, id uint64) error {
	tx := schemaHelper.Start(s.DB, tenantID)
	res := tx.Model(&models.ProductionFormula{}).Where("id = ? AND book_id = ?", id, bookID).Update("is_active", false)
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

func (s *ProductionService) ListFormulas(tenantID int64, bookID uint64, onlyActive bool) ([]models.ProductionFormula, error) {
	tx := schemaHelper.Start(s.DB, tenantID)
	defer schemaHelper.Rollback(tx)
	query := tx.Preload("Product").Where("book_id = ?", bookID)
	if onlyActive {
		query = query.Where("is_active = ?", true)
	}
	var list []models.ProductionFormula
	err := query.Order("product_id asc, version desc").Limit(500).Find(&list).Error
	return list, err
}

func (s *ProductionService) GetFormula(tenantID int64, bookID, id uint64) (*models.ProductionFormula, error) {
	tx := schemaHelper.Start(s.DB, tenantID)
	defer schemaHelper.Rollback(tx)
	var f models.ProductionFormula
	if err := tx.Preload("Product").Preload("Items", func(db *gorm.DB) *gorm.DB { return db.Order("id asc") }).
		Preload("Items.Material").Where("book_id = ?", bookID).First(&f, id).Error; err != nil {
		return nil, err
	}
	return &f, nil
}

// ---- estimate -------------------------------------------------------------------------------

// expandForOrder expands a formula for a quantity against the stock of a warehouse (used by estimate and orders).
func (s *ProductionService) expandForOrder(tx *gorm.DB, bookID uint64, f *models.ProductionFormula, qty float64, warehouseID uint64, expandSemis bool) (*Expansion, map[uint64]float64, map[uint64]float64, error) {
	formulas, err := activeFormulas(tx, bookID)
	if err != nil {
		return nil, nil, nil, err
	}
	root := toFormula(f)
	ids := reachableProducts(root, formulas)
	stock, err := warehouseStock(tx, bookID, warehouseID, ids)
	if err != nil {
		return nil, nil, nil, err
	}
	exp, err := ExpandFormula(root, qty, formulas, stock, expandSemis)
	if err != nil {
		return nil, nil, nil, err
	}
	costIDs := make([]uint64, 0, len(exp.Materials))
	for _, m := range exp.Materials {
		costIDs = append(costIDs, m.ProductID)
	}
	costs, err := productCosts(tx, costIDs)
	if err != nil {
		return nil, nil, nil, err
	}
	return exp, stock, costs, nil
}

// Estimate answers "what do I need to produce qty units, can I, and what will it cost" without changing anything.
func (s *ProductionService) Estimate(tenantID int64, bookID, formulaID uint64, qty float64, warehouseID uint64, expandSemis bool) (*Estimate, error) {
	f, err := s.GetFormula(tenantID, bookID, formulaID)
	if err != nil {
		return nil, err
	}
	tx := schemaHelper.Start(s.DB, tenantID)
	defer schemaHelper.Rollback(tx)
	exp, stock, costs, err := s.expandForOrder(tx, bookID, f, qty, warehouseID, expandSemis)
	if err != nil {
		return nil, err
	}
	return BuildEstimate(exp, qty, stock, costs)
}

// ---- orders ---------------------------------------------------------------------------------

// CreateOrder saves a draft order. The planned consumption comes from the formula version that is used now and
// is stored with the order, so a later change of the formula never rewrites it.
func (s *ProductionService) CreateOrder(tenantID int64, bookID uint64, o *models.ProductionOrder) error {
	if o == nil || o.FormulaId == 0 || o.Qty <= 0 || o.WarehouseOutId == 0 || o.WarehouseInId == 0 {
		return ErrProductionOrderInvalid
	}
	if o.Mode != models.ProductionModeVariable {
		o.Mode = models.ProductionModeFixed
	}
	f, err := s.GetFormula(tenantID, bookID, o.FormulaId)
	if err != nil {
		return err
	}
	if !f.IsActive {
		return ErrFormulaInactive
	}
	tx := schemaHelper.Start(s.DB, tenantID)
	exp, _, _, err := s.expandForOrder(tx, bookID, f, o.Qty, o.WarehouseOutId, o.ExpandSemis)
	if err != nil {
		schemaHelper.Rollback(tx)
		return err
	}
	o.ID, o.BookId, o.Status, o.Version = 0, bookID, models.ProductionDraft, 1
	o.FormulaVersion, o.ProductId = f.Version, f.ProductId
	o.DateTime = nowIfNil(o.DateTime)
	o.LaborCost, o.OverheadCost = exp.Labor, exp.Overhead
	o.ActualQty, o.MaterialCost, o.TotalCost, o.UnitCost = 0, 0, 0, 0
	o.ConsumeSheetId, o.ReceiptSheetId, o.JournalId = 0, 0, 0
	o.Items = nil
	for _, m := range exp.Materials {
		o.Items = append(o.Items, &models.ProductionOrderItem{MaterialProductId: m.ProductID, PlannedQty: m.Qty, ActualQty: m.Qty})
	}
	if err := tx.Create(o).Error; err != nil {
		schemaHelper.Rollback(tx)
		return err
	}
	return schemaHelper.Commit(tx).Error
}

func (s *ProductionService) GetOrder(tenantID int64, bookID, id uint64) (*models.ProductionOrder, error) {
	tx := schemaHelper.Start(s.DB, tenantID)
	defer schemaHelper.Rollback(tx)
	var o models.ProductionOrder
	if err := tx.Preload("Items", func(db *gorm.DB) *gorm.DB { return db.Order("id asc") }).Where("book_id = ?", bookID).First(&o, id).Error; err != nil {
		return nil, err
	}
	return &o, nil
}

func (s *ProductionService) ListOrders(tenantID int64, bookID uint64, status string) ([]models.ProductionOrder, error) {
	tx := schemaHelper.Start(s.DB, tenantID)
	defer schemaHelper.Rollback(tx)
	query := tx.Where("book_id = ?", bookID)
	if status != "" {
		query = query.Where("status = ?", status)
	}
	var list []models.ProductionOrder
	err := query.Order("id desc").Limit(200).Find(&list).Error
	return list, err
}

func (s *ProductionService) CancelOrder(tenantID int64, bookID, id uint64, version int) error {
	tx := schemaHelper.Start(s.DB, tenantID)
	var o models.ProductionOrder
	if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("book_id = ?", bookID).First(&o, id).Error; err != nil {
		schemaHelper.Rollback(tx)
		return err
	}
	if err := CheckVersion(o.Version, version, false); err != nil {
		schemaHelper.Rollback(tx)
		return err
	}
	if o.Status != models.ProductionDraft {
		schemaHelper.Rollback(tx)
		return ErrProductionNotDraft
	}
	if err := tx.Model(&o).Updates(map[string]interface{}{"status": models.ProductionCanceled, "version": o.Version + 1}).Error; err != nil {
		schemaHelper.Rollback(tx)
		return err
	}
	return schemaHelper.Commit(tx).Error
}

// FinalizeInput carries what really happened (used in variable mode; fixed mode books the plan).
type FinalizeInput struct {
	Version      int
	ActualQty    float64
	LaborCost    *float64
	OverheadCost *float64
	Items        []FinalizeItem
}

// FinalizeItem is the real consumption of one material.
type FinalizeItem struct {
	MaterialProductID uint64
	ActualQty         float64
}

// createRecordsSheet saves an inventory sheet with explicit records inside the caller's transaction.
func (s *ProductionService) createRecordsSheet(tx *gorm.DB, tenantID int64, bookID, warehouseID, sheetTypeID uint64,
	effect models.InventoryEffect, dt *time.Time, memo string, records []*models.InventoryRecord) (*models.InventorySheet, error) {
	if sheetTypeID == 0 {
		return nil, ErrSheetTypeNotConfigured
	}
	sheet := &models.InventorySheet{WarehouseId: warehouseID, DateTime: nowIfNil(dt), Description: memo,
		InventoryEffect: effect, SheetTypeId: sheetTypeID, BookId: bookID, Records: records}
	return NewInventoryService(s.DB).Create(sheet, tenantID, tx, false, false)
}

// FinalizeOrder books the production in one transaction:
//  1. the materials leave the material warehouse (inventory sheet; its journal debits work in process);
//  2. labor and overhead are charged to work in process (journal);
//  3. the finished goods enter the product warehouse at the full cost, which also updates the product's mean cost
//     (inventory sheet; its journal credits work in process).
//
// Everything is rolled back if any step fails.
func (s *ProductionService) FinalizeOrder(tenantID int64, bookID, id uint64, in FinalizeInput) (*models.ProductionOrder, error) {
	tx := schemaHelper.Start(s.DB, tenantID)
	var order models.ProductionOrder
	if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Preload("Items").Where("book_id = ?", bookID).First(&order, id).Error; err != nil {
		schemaHelper.Rollback(tx)
		return nil, err
	}
	if err := CheckVersion(order.Version, in.Version, false); err != nil {
		schemaHelper.Rollback(tx)
		return nil, err
	}
	if order.Status != models.ProductionDraft {
		schemaHelper.Rollback(tx)
		return nil, ErrProductionNotDraft
	}

	produced, labor, overhead := order.Qty, order.LaborCost, order.OverheadCost
	actual := map[uint64]float64{}
	for _, it := range order.Items {
		actual[it.MaterialProductId] = it.PlannedQty
	}
	if order.Mode == models.ProductionModeVariable {
		if in.ActualQty <= 0 {
			schemaHelper.Rollback(tx)
			return nil, ErrInvalidProduction
		}
		produced = in.ActualQty
		if in.LaborCost != nil {
			labor = *in.LaborCost
		}
		if in.OverheadCost != nil {
			overhead = *in.OverheadCost
		}
		for _, item := range in.Items {
			if _, ok := actual[item.MaterialProductID]; !ok {
				schemaHelper.Rollback(tx)
				return nil, ErrProductionMaterial
			}
			if item.ActualQty < 0 {
				schemaHelper.Rollback(tx)
				return nil, ErrInvalidProduction
			}
			actual[item.MaterialProductID] = item.ActualQty
		}
	}

	ids := make([]uint64, 0, len(order.Items))
	for _, it := range order.Items {
		ids = append(ids, it.MaterialProductId)
	}
	ids = append(ids, order.ProductId)
	if err := lockProducts(tx, ids); err != nil {
		schemaHelper.Rollback(tx)
		return nil, err
	}
	setting, err := NewSettingService(tx).FindByTenantId(uint(tenantID))
	if err != nil || setting == nil {
		schemaHelper.Rollback(tx)
		if err == nil {
			err = ErrSheetTypeNotConfigured
		}
		return nil, err
	}

	consume := make([]TransferQty, 0, len(order.Items))
	for _, it := range order.Items {
		if q := actual[it.MaterialProductId]; q > 0 {
			consume = append(consume, TransferQty{ProductID: it.MaterialProductId, Quantity: q})
		}
	}
	if !setting.ProductionAllowNegativeStock && len(consume) > 0 {
		available, err := warehouseStock(tx, bookID, order.WarehouseOutId, productIDsOf(consume))
		if err != nil {
			schemaHelper.Rollback(tx)
			return nil, err
		}
		if err := ValidateTransfer(order.WarehouseOutId, order.WarehouseOutId+1, consume, available); err != nil {
			schemaHelper.Rollback(tx)
			return nil, err
		}
	}

	costs, err := productCosts(tx, ids)
	if err != nil {
		schemaHelper.Rollback(tx)
		return nil, err
	}
	uses := make([]MaterialUse, 0, len(order.Items))
	for _, it := range order.Items {
		uses = append(uses, MaterialUse{ProductID: it.MaterialProductId, Qty: actual[it.MaterialProductId], UnitCost: costs[it.MaterialProductId]})
	}
	cost, err := ProductionCost(uses, labor, overhead, produced)
	if err != nil {
		schemaHelper.Rollback(tx)
		return nil, err
	}
	laborLines, err := productionLaborLines(cost.LaborCost, cost.OverheadCost,
		uint64(setting.ProductionWipAccountCode), uint64(setting.ProductionLaborAccountCode), uint64(setting.ProductionOverheadAccountCode))
	if err != nil {
		schemaHelper.Rollback(tx)
		return nil, err
	}

	// 1. consume the materials
	var consumeSheetID uint64
	if len(consume) > 0 {
		records := make([]*models.InventoryRecord, 0, len(consume))
		for _, c := range consume {
			records = append(records, &models.InventoryRecord{ProductId: c.ProductID, QuantityUnit: c.Quantity})
		}
		sheet, err := s.createRecordsSheet(tx, tenantID, bookID, order.WarehouseOutId, setting.ProductionConsumeSheetTypeId,
			models.InventoryEffectDecrease, order.DateTime, "مصرف مواد تولید", records)
		if err != nil {
			schemaHelper.Rollback(tx)
			return nil, err
		}
		consumeSheetID = sheet.ID
	}
	// 2. labor and overhead
	var journalID uint64
	if laborLines != nil {
		journal, err := postTreasuryJournal(tx, tenantID, bookID, order.DateTime, "دستمزد و سربار تولید", laborLines,
			map[string]interface{}{"production_order_id": order.ID})
		if err != nil {
			schemaHelper.Rollback(tx)
			return nil, err
		}
		journalID = journal.ID
	}
	// 3. receive the finished goods at their full cost
	receipt, err := s.createRecordsSheet(tx, tenantID, bookID, order.WarehouseInId, setting.ProductionReceiptSheetTypeId,
		models.InventoryEffectIncrease, order.DateTime, "رسید محصول تولیدشده",
		[]*models.InventoryRecord{{ProductId: order.ProductId, QuantityUnit: produced, UnitAmount: cost.UnitCost, Amount: cost.TotalCost}})
	if err != nil {
		schemaHelper.Rollback(tx)
		return nil, err
	}

	for _, it := range order.Items {
		if err := tx.Model(it).Updates(map[string]interface{}{"actual_qty": actual[it.MaterialProductId], "unit_cost": costs[it.MaterialProductId]}).Error; err != nil {
			schemaHelper.Rollback(tx)
			return nil, err
		}
		it.ActualQty, it.UnitCost = actual[it.MaterialProductId], costs[it.MaterialProductId]
	}
	updates := map[string]interface{}{
		"status": models.ProductionFinalized, "actual_qty": produced, "labor_cost": cost.LaborCost, "overhead_cost": cost.OverheadCost,
		"material_cost": cost.MaterialCost, "total_cost": cost.TotalCost, "unit_cost": cost.UnitCost,
		"consume_sheet_id": consumeSheetID, "receipt_sheet_id": receipt.ID, "journal_id": journalID, "version": order.Version + 1,
	}
	if err := tx.Model(&order).Updates(updates).Error; err != nil {
		schemaHelper.Rollback(tx)
		return nil, err
	}
	if err := schemaHelper.Commit(tx).Error; err != nil {
		return nil, err
	}
	order.Status, order.ActualQty, order.LaborCost, order.OverheadCost = models.ProductionFinalized, produced, cost.LaborCost, cost.OverheadCost
	order.MaterialCost, order.TotalCost, order.UnitCost = cost.MaterialCost, cost.TotalCost, cost.UnitCost
	order.ConsumeSheetId, order.ReceiptSheetId, order.JournalId, order.Version = consumeSheetID, receipt.ID, journalID, order.Version+1
	return &order, nil
}

// ---- report ---------------------------------------------------------------------------------

// ProductionProductRow summarizes the finalized production of one product.
type ProductionProductRow struct {
	ProductId    uint64  `json:"product_id"`
	Title        string  `json:"title"`
	Orders       int     `json:"orders"`
	Qty          float64 `json:"qty"`
	MaterialCost float64 `json:"material_cost"`
	LaborCost    float64 `json:"labor_cost"`
	OverheadCost float64 `json:"overhead_cost"`
	TotalCost    float64 `json:"total_cost"`
	UnitCost     float64 `json:"unit_cost"` // total cost / quantity
}

// ProductionReport is the production report of a period.
type ProductionReport struct {
	Products []ProductionProductRow `json:"products"`
	Variance []VarianceRow          `json:"variance"` // planned vs actual consumption per material
}

// Report summarizes finalized orders (cost per product) and the planned-vs-actual consumption per material.
func (s *ProductionService) Report(tenantID int64, bookID uint64, rng ReportRange) (*ProductionReport, error) {
	if err := rng.validate(); err != nil {
		return nil, err
	}
	from, to := rng.bounds()
	tx := schemaHelper.Start(s.DB, tenantID)
	defer schemaHelper.Rollback(tx)
	var rows []ProductionProductRow
	if err := tx.Raw(`SELECT o.product_id AS product_id, COALESCE(pr.title,'') AS title, COUNT(*) AS orders,
			COALESCE(SUM(o.actual_qty),0) AS qty, COALESCE(SUM(o.material_cost),0) AS material_cost,
			COALESCE(SUM(o.labor_cost),0) AS labor_cost, COALESCE(SUM(o.overhead_cost),0) AS overhead_cost,
			COALESCE(SUM(o.total_cost),0) AS total_cost
		FROM production_orders o LEFT JOIN products pr ON pr.id = o.product_id
		WHERE o.deleted_at IS NULL AND o.book_id = ? AND o.status = ? AND o.date_time >= ? AND o.date_time < ?
		GROUP BY o.product_id, pr.title ORDER BY total_cost DESC`, bookID, models.ProductionFinalized, from, to).Scan(&rows).Error; err != nil {
		return nil, err
	}
	for i := range rows {
		if rows[i].Qty > 0 {
			c, err := ProductionCost(nil, rows[i].TotalCost, 0, rows[i].Qty)
			if err == nil {
				rows[i].UnitCost = c.UnitCost
			}
		}
	}
	type itemRow struct {
		MaterialProductId uint64
		Planned           float64
		Actual            float64
		AvgCost           float64
	}
	var items []itemRow
	if err := tx.Raw(`SELECT i.material_product_id AS material_product_id, COALESCE(SUM(i.planned_qty),0) AS planned,
			COALESCE(SUM(i.actual_qty),0) AS actual,
			CASE WHEN SUM(i.actual_qty) > 0 THEN SUM(i.actual_qty * i.unit_cost) / SUM(i.actual_qty) ELSE 0 END AS avg_cost
		FROM production_order_items i JOIN production_orders o ON o.id = i.order_id AND o.deleted_at IS NULL
		WHERE i.deleted_at IS NULL AND o.book_id = ? AND o.status = ? AND o.date_time >= ? AND o.date_time < ?
		GROUP BY i.material_product_id`, bookID, models.ProductionFinalized, from, to).Scan(&items).Error; err != nil {
		return nil, err
	}
	planned, actual, unit := map[uint64]float64{}, map[uint64]float64{}, map[uint64]float64{}
	for _, it := range items {
		planned[it.MaterialProductId], actual[it.MaterialProductId], unit[it.MaterialProductId] = it.Planned, it.Actual, it.AvgCost
	}
	return &ProductionReport{Products: rows, Variance: VarianceRows(planned, actual, unit)}, nil
}
