package services

import (
	"time"

	"goledger/goledger-core/models"
	"goledger/goledger-core/schemaHelper"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// InventoryOpsService implements warehouse transfers, consignments, stock takes and expensed goods
// on top of InventoryService (inventory sheets), so costing and the product stock keep working as before.
type InventoryOpsService struct {
	DB *gorm.DB
}

func NewInventoryOpsService(db *gorm.DB) *InventoryOpsService {
	return &InventoryOpsService{DB: db}
}

// warehouseStock is the stock of every product in one warehouse (inside the transaction).
func warehouseStock(tx *gorm.DB, bookID, warehouseID uint64, productIDs []uint64) (map[uint64]float64, error) {
	type row struct {
		ProductId uint64
		Stock     float64
	}
	var rows []row
	err := tx.Model(&models.InventoryRecord{}).
		Select("product_id, COALESCE(SUM(quantity * inventory_effect),0) AS stock").
		Where("book_id = ? AND warehouse_id = ? AND product_id IN ?", bookID, warehouseID, productIDs).
		Group("product_id").Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	stock := map[uint64]float64{}
	for _, r := range rows {
		stock[r.ProductId] = r.Stock
	}
	return stock, nil
}

// lockProducts serialises concurrent stock-changing operations on the same products.
func lockProducts(tx *gorm.DB, productIDs []uint64) error {
	var products []models.Product
	return tx.Clauses(clause.Locking{Strength: "UPDATE"}).Select("id").Where("id IN ?", productIDs).Find(&products).Error
}

func productIDsOf(lines []TransferQty) []uint64 {
	seen := map[uint64]bool{}
	var ids []uint64
	for _, l := range lines {
		if !seen[l.ProductID] {
			seen[l.ProductID] = true
			ids = append(ids, l.ProductID)
		}
	}
	return ids
}

// createSheet saves one inventory sheet inside the caller's transaction.
func (s *InventoryOpsService) createSheet(tx *gorm.DB, tenantID int64, bookID, warehouseID, sheetTypeID uint64,
	effect models.InventoryEffect, dt *time.Time, memo string, lines []TransferQty, ignoreJournal bool) (*models.InventorySheet, error) {
	if sheetTypeID == 0 {
		return nil, ErrSheetTypeNotConfigured
	}
	sheet := &models.InventorySheet{
		WarehouseId:     warehouseID,
		DateTime:        nowIfNil(dt),
		Description:     memo,
		InventoryEffect: effect,
		SheetTypeId:     sheetTypeID,
		BookId:          bookID,
	}
	for _, l := range lines {
		sheet.Records = append(sheet.Records, &models.InventoryRecord{ProductId: l.ProductID, QuantityUnit: l.Quantity})
	}
	return NewInventoryService(s.DB).Create(sheet, tenantID, tx, ignoreJournal, false)
}

func transferQtys(lines []*models.WarehouseTransferLine) []TransferQty {
	out := make([]TransferQty, 0, len(lines))
	for _, l := range lines {
		out = append(out, TransferQty{ProductID: l.ProductId, Quantity: l.Quantity})
	}
	return out
}

// ---- warehouse transfers --------------------------------------------------------------------

func (s *InventoryOpsService) CreateTransfer(tenantID int64, bookID uint64, t *models.WarehouseTransfer) error {
	if t == nil {
		return ErrTransferInvalid
	}
	lines := transferQtys(t.Lines)
	tx := schemaHelper.Start(s.DB, tenantID)
	if len(lines) > 0 {
		if err := lockProducts(tx, productIDsOf(lines)); err != nil {
			schemaHelper.Rollback(tx)
			return err
		}
	}
	available, err := warehouseStock(tx, bookID, t.FromWarehouseId, productIDsOf(lines))
	if err != nil {
		schemaHelper.Rollback(tx)
		return err
	}
	if err := ValidateTransfer(t.FromWarehouseId, t.ToWarehouseId, lines, available); err != nil {
		schemaHelper.Rollback(tx)
		return err
	}
	setting, err := NewSettingService(tx).FindByTenantId(uint(tenantID))
	if err != nil || setting == nil {
		schemaHelper.Rollback(tx)
		if err == nil {
			err = ErrSheetTypeNotConfigured
		}
		return err
	}
	merged := MergeTransferLines(lines)
	out, err := s.createSheet(tx, tenantID, bookID, t.FromWarehouseId, setting.TransferOutSheetTypeId,
		models.InventoryEffectDecrease, t.DateTime, "حواله‌ی انبار - "+t.Description, merged, true)
	if err != nil {
		schemaHelper.Rollback(tx)
		return err
	}
	t.ID, t.BookId, t.Status, t.Version = 0, bookID, models.TransferStatusSent, 1
	t.DateTime = nowIfNil(t.DateTime)
	t.SheetOutId, t.SheetInId, t.ReceivedAt = out.ID, 0, nil
	for _, l := range t.Lines {
		l.ID, l.TransferId = 0, 0
	}
	if err := tx.Create(t).Error; err != nil {
		schemaHelper.Rollback(tx)
		return err
	}
	return schemaHelper.Commit(tx).Error
}

// ReceiveTransfer books the goods into the destination warehouse.
func (s *InventoryOpsService) ReceiveTransfer(tenantID int64, bookID, id uint64, version int) (*models.WarehouseTransfer, error) {
	tx := schemaHelper.Start(s.DB, tenantID)
	var t models.WarehouseTransfer
	if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Preload("Lines").Where("book_id = ?", bookID).First(&t, id).Error; err != nil {
		schemaHelper.Rollback(tx)
		return nil, err
	}
	if err := CheckVersion(t.Version, version, false); err != nil {
		schemaHelper.Rollback(tx)
		return nil, err
	}
	if t.Status != models.TransferStatusSent {
		schemaHelper.Rollback(tx)
		return nil, ErrTransferInvalid
	}
	setting, err := NewSettingService(tx).FindByTenantId(uint(tenantID))
	if err != nil || setting == nil {
		schemaHelper.Rollback(tx)
		if err == nil {
			err = ErrSheetTypeNotConfigured
		}
		return nil, err
	}
	in, err := s.createSheet(tx, tenantID, bookID, t.ToWarehouseId, setting.TransferInSheetTypeId,
		models.InventoryEffectIncrease, nil, "رسید حواله‌ی انبار - "+t.Description, MergeTransferLines(transferQtys(t.Lines)), true)
	if err != nil {
		schemaHelper.Rollback(tx)
		return nil, err
	}
	now := time.Now()
	if err := tx.Model(&t).Updates(map[string]interface{}{
		"status": models.TransferStatusReceived, "sheet_in_id": in.ID, "received_at": &now, "version": t.Version + 1,
	}).Error; err != nil {
		schemaHelper.Rollback(tx)
		return nil, err
	}
	if err := schemaHelper.Commit(tx).Error; err != nil {
		return nil, err
	}
	t.Status, t.SheetInId, t.ReceivedAt, t.Version = models.TransferStatusReceived, in.ID, &now, t.Version+1
	return &t, nil
}

func (s *InventoryOpsService) ListTransfers(tenantID int64, bookID uint64, status string) ([]models.WarehouseTransfer, error) {
	tx := schemaHelper.Start(s.DB, tenantID)
	query := tx.Preload("Lines").Where("book_id = ?", bookID)
	if status != "" {
		query = query.Where("status = ?", status)
	}
	var transfers []models.WarehouseTransfer
	if err := query.Order("id desc").Limit(200).Find(&transfers).Error; err != nil {
		schemaHelper.Rollback(tx)
		return nil, err
	}
	schemaHelper.Commit(tx)
	return transfers, nil
}

// ---- consignments ---------------------------------------------------------------------------

func (s *InventoryOpsService) CreateConsignment(tenantID int64, bookID uint64, c *models.Consignment) error {
	if c == nil || (c.Direction != models.ConsignmentIn && c.Direction != models.ConsignmentOut) || c.PersonId == 0 || len(c.Lines) == 0 {
		return ErrConsignmentInvalid
	}
	for _, l := range c.Lines {
		if l == nil || l.ProductId == 0 || l.Quantity <= 0 {
			return ErrConsignmentInvalid
		}
		l.ID, l.ConsignmentId, l.ReturnedQuantity = 0, 0, 0
	}
	c.ID, c.BookId, c.Status, c.Version = 0, bookID, models.ConsignmentOpen, 1
	c.DateTime = nowIfNil(c.DateTime)
	tx := schemaHelper.Start(s.DB, tenantID)
	if err := tx.Create(c).Error; err != nil {
		schemaHelper.Rollback(tx)
		return err
	}
	return schemaHelper.Commit(tx).Error
}

func consignmentQtys(lines []*models.ConsignmentLine) []OrderLineQty {
	out := make([]OrderLineQty, len(lines))
	for i, l := range lines {
		out[i] = OrderLineQty{Ordered: l.Quantity, Converted: l.ReturnedQuantity}
	}
	return out
}

// ReturnConsignment records goods handed back (one quantity per line, in line order).
func (s *InventoryOpsService) ReturnConsignment(tenantID int64, bookID, id uint64, version int, requested []float64) (*models.Consignment, error) {
	tx := schemaHelper.Start(s.DB, tenantID)
	var c models.Consignment
	if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("book_id = ?", bookID).First(&c, id).Error; err != nil {
		schemaHelper.Rollback(tx)
		return nil, err
	}
	if err := CheckVersion(c.Version, version, false); err != nil {
		schemaHelper.Rollback(tx)
		return nil, err
	}
	var lines []*models.ConsignmentLine
	if err := tx.Where("consignment_id = ?", c.ID).Order("id asc").Find(&lines).Error; err != nil {
		schemaHelper.Rollback(tx)
		return nil, err
	}
	updated, err := PlanConsignmentReturn(consignmentQtys(lines), requested)
	if err != nil {
		schemaHelper.Rollback(tx)
		return nil, err
	}
	for i, l := range lines {
		if err := tx.Model(l).Update("returned_quantity", updated[i]).Error; err != nil {
			schemaHelper.Rollback(tx)
			return nil, err
		}
		l.ReturnedQuantity = updated[i]
	}
	status := ConsignmentStatusFromLines(consignmentQtys(lines))
	if err := tx.Model(&c).Updates(map[string]interface{}{"status": status, "version": c.Version + 1}).Error; err != nil {
		schemaHelper.Rollback(tx)
		return nil, err
	}
	if err := schemaHelper.Commit(tx).Error; err != nil {
		return nil, err
	}
	c.Status, c.Version, c.Lines = status, c.Version+1, lines
	return &c, nil
}

func (s *InventoryOpsService) ListConsignments(tenantID int64, bookID uint64, direction, status string) ([]models.Consignment, error) {
	tx := schemaHelper.Start(s.DB, tenantID)
	query := tx.Preload("Lines").Where("book_id = ?", bookID)
	if direction != "" {
		query = query.Where("direction = ?", direction)
	}
	if status != "" {
		query = query.Where("status = ?", status)
	}
	var list []models.Consignment
	if err := query.Order("id desc").Limit(200).Find(&list).Error; err != nil {
		schemaHelper.Rollback(tx)
		return nil, err
	}
	schemaHelper.Commit(tx)
	return list, nil
}

// ---- expensed goods -------------------------------------------------------------------------

// ExpenseGoods issues goods from a warehouse for internal consumption. The journal (debit the chosen
// expense / credit inventory) comes from the configured sheet type.
func (s *InventoryOpsService) ExpenseGoods(tenantID int64, bookID, warehouseID uint64, dt *time.Time, memo string, lines []TransferQty) (*models.InventorySheet, error) {
	if warehouseID == 0 || len(lines) == 0 {
		return nil, ErrTransferInvalid
	}
	tx := schemaHelper.Start(s.DB, tenantID)
	if err := lockProducts(tx, productIDsOf(lines)); err != nil {
		schemaHelper.Rollback(tx)
		return nil, err
	}
	available, err := warehouseStock(tx, bookID, warehouseID, productIDsOf(lines))
	if err != nil {
		schemaHelper.Rollback(tx)
		return nil, err
	}
	// source and destination are only needed to reuse the transfer validation: use distinct dummy ids
	if err := ValidateTransfer(warehouseID, warehouseID+1, lines, available); err != nil {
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
	sheet, err := s.createSheet(tx, tenantID, bookID, warehouseID, setting.ExpenseGoodsSheetTypeId,
		models.InventoryEffectDecrease, dt, "کالای هزینه‌شده - "+memo, MergeTransferLines(lines), false)
	if err != nil {
		schemaHelper.Rollback(tx)
		return nil, err
	}
	if err := schemaHelper.Commit(tx).Error; err != nil {
		return nil, err
	}
	return sheet, nil
}

// ---- stock takes ----------------------------------------------------------------------------

func (s *InventoryOpsService) CreateStockTake(tenantID int64, bookID uint64, st *models.StockTake) error {
	if err := validateStockTakeLines(st); err != nil {
		return err
	}
	st.ID, st.BookId, st.Status, st.Version = 0, bookID, models.StockTakeDraft, 1
	st.SurplusSheetId, st.ShortageSheetId = 0, 0
	st.DateTime = nowIfNil(st.DateTime)
	for _, l := range st.Lines {
		l.ID, l.StockTakeId, l.SystemQty, l.Diff = 0, 0, 0, 0
	}
	tx := schemaHelper.Start(s.DB, tenantID)
	if err := tx.Create(st).Error; err != nil {
		schemaHelper.Rollback(tx)
		return err
	}
	return schemaHelper.Commit(tx).Error
}

func validateStockTakeLines(st *models.StockTake) error {
	if st == nil || st.WarehouseId == 0 || len(st.Lines) == 0 {
		return ErrStockTakeInvalid
	}
	seen := map[uint64]bool{}
	for _, l := range st.Lines {
		if l == nil || l.ProductId == 0 || l.CountedQty < 0 || seen[l.ProductId] {
			return ErrStockTakeInvalid
		}
		seen[l.ProductId] = true
	}
	return nil
}

// FinalizeStockTake compares the counts with the current system stock and books surplus and shortage
// as inventory sheets (their journals come from the configured sheet types). A finalized take is final.
func (s *InventoryOpsService) FinalizeStockTake(tenantID int64, bookID, id uint64, version int) (*models.StockTake, error) {
	tx := schemaHelper.Start(s.DB, tenantID)
	var st models.StockTake
	if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Preload("Lines").Where("book_id = ?", bookID).First(&st, id).Error; err != nil {
		schemaHelper.Rollback(tx)
		return nil, err
	}
	if err := CheckVersion(st.Version, version, false); err != nil {
		schemaHelper.Rollback(tx)
		return nil, err
	}
	if st.Status == models.StockTakeFinalized {
		schemaHelper.Rollback(tx)
		return nil, ErrStockTakeFinalized
	}
	var ids []uint64
	for _, l := range st.Lines {
		ids = append(ids, l.ProductId)
	}
	if err := lockProducts(tx, ids); err != nil {
		schemaHelper.Rollback(tx)
		return nil, err
	}
	system, err := warehouseStock(tx, bookID, st.WarehouseId, ids)
	if err != nil {
		schemaHelper.Rollback(tx)
		return nil, err
	}
	counts := make([]StockTakeCount, 0, len(st.Lines))
	for _, l := range st.Lines {
		counts = append(counts, StockTakeCount{ProductID: l.ProductId, System: system[l.ProductId], Counted: l.CountedQty})
	}
	surplus, shortage := ComputeStockTakeDiffs(counts)

	setting, err := NewSettingService(tx).FindByTenantId(uint(tenantID))
	if err != nil || setting == nil {
		schemaHelper.Rollback(tx)
		if err == nil {
			err = ErrSheetTypeNotConfigured
		}
		return nil, err
	}
	toQty := func(diffs []StockDiff) []TransferQty {
		out := make([]TransferQty, 0, len(diffs))
		for _, d := range diffs {
			out = append(out, TransferQty{ProductID: d.ProductID, Quantity: d.Quantity})
		}
		return out
	}
	var surplusID, shortageID uint64
	if len(surplus) > 0 {
		sheet, err := s.createSheet(tx, tenantID, bookID, st.WarehouseId, setting.StockTakeSurplusSheetTypeId,
			models.InventoryEffectIncrease, st.DateTime, "اضافات انبارگردانی", toQty(surplus), false)
		if err != nil {
			schemaHelper.Rollback(tx)
			return nil, err
		}
		surplusID = sheet.ID
	}
	if len(shortage) > 0 {
		sheet, err := s.createSheet(tx, tenantID, bookID, st.WarehouseId, setting.StockTakeShortageSheetTypeId,
			models.InventoryEffectDecrease, st.DateTime, "کسورات انبارگردانی", toQty(shortage), false)
		if err != nil {
			schemaHelper.Rollback(tx)
			return nil, err
		}
		shortageID = sheet.ID
	}
	for i, l := range st.Lines {
		diff := counts[i].Counted - counts[i].System
		if err := tx.Model(l).Updates(map[string]interface{}{"system_qty": counts[i].System, "diff": diff}).Error; err != nil {
			schemaHelper.Rollback(tx)
			return nil, err
		}
		l.SystemQty, l.Diff = counts[i].System, diff
	}
	if err := tx.Model(&st).Updates(map[string]interface{}{
		"status": models.StockTakeFinalized, "surplus_sheet_id": surplusID, "shortage_sheet_id": shortageID, "version": st.Version + 1,
	}).Error; err != nil {
		schemaHelper.Rollback(tx)
		return nil, err
	}
	if err := schemaHelper.Commit(tx).Error; err != nil {
		return nil, err
	}
	st.Status, st.SurplusSheetId, st.ShortageSheetId, st.Version = models.StockTakeFinalized, surplusID, shortageID, st.Version+1
	return &st, nil
}

func (s *InventoryOpsService) ListStockTakes(tenantID int64, bookID uint64) ([]models.StockTake, error) {
	tx := schemaHelper.Start(s.DB, tenantID)
	var list []models.StockTake
	if err := tx.Preload("Lines").Where("book_id = ?", bookID).Order("id desc").Limit(200).Find(&list).Error; err != nil {
		schemaHelper.Rollback(tx)
		return nil, err
	}
	schemaHelper.Commit(tx)
	return list, nil
}
