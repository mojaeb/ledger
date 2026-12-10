package services

import (
	"encoding/json"
	"errors"
	"math"

	"github.com/shopspring/decimal"
	"goledger/goledger-core/models"
	"goledger/goledger-core/schemaHelper"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var (
	ErrInvalidOrder     = errors.New("invalid order: type, person and at least one line with product, positive quantity and non-negative price are required")
	ErrOrderNotEditable = errors.New("order cannot be edited after a conversion started or once it is canceled/completed")
)

// OrderService manages customer and purchase orders. Orders never create journals.
type OrderService struct {
	DB *gorm.DB
}

func NewOrderService(db *gorm.DB) *OrderService {
	return &OrderService{DB: db}
}

// OrderFilter narrows the order list.
type OrderFilter struct {
	Type     string
	Status   string
	PersonID uint64
	Limit    int
}

// orderLineAmount is quantity*unitPrice minus the line discount, rounded to whole currency units.
func orderLineAmount(quantity, unitPrice, discount float64) float64 {
	amount := decimal.NewFromFloat(quantity).Mul(decimal.NewFromFloat(unitPrice)).Sub(decimal.NewFromFloat(discount)).Round(0)
	return amount.InexactFloat64()
}

// normalizeOrder validates the order and recalculates every amount on the server;
// amounts sent by the client are never trusted.
func normalizeOrder(order *models.Order) error {
	if (order.Type != models.OrderTypeSale && order.Type != models.OrderTypePurchase) || order.PersonId == 0 || len(order.Lines) == 0 {
		return ErrInvalidOrder
	}
	total := decimal.Zero
	for _, line := range order.Lines {
		if line == nil || line.ProductId == 0 || line.Quantity <= 0 || line.UnitPrice < 0 || line.DiscountAmount < 0 ||
			math.IsNaN(line.Quantity) || math.IsNaN(line.UnitPrice) || math.IsInf(line.Quantity, 0) || math.IsInf(line.UnitPrice, 0) {
			return ErrInvalidOrder
		}
		line.Amount = orderLineAmount(line.Quantity, line.UnitPrice, line.DiscountAmount)
		if line.Amount < 0 {
			return ErrInvalidOrder // discount larger than the line value
		}
		total = total.Add(decimal.NewFromFloat(line.Amount))
	}
	order.Amount = total.InexactFloat64()
	return nil
}

func lineQuantities(lines []*models.OrderLine) []OrderLineQty {
	out := make([]OrderLineQty, len(lines))
	for i, l := range lines {
		out[i] = OrderLineQty{Ordered: l.Quantity, Converted: l.ConvertedQuantity}
	}
	return out
}

func hasConversion(lines []*models.OrderLine) bool {
	for _, l := range lines {
		if l.ConvertedQuantity > 0 {
			return true
		}
	}
	return false
}

func (s *OrderService) List(tenantID int64, bookID uint64, filter OrderFilter) ([]models.Order, error) {
	tx := schemaHelper.Start(s.DB, tenantID)
	query := tx.Preload("Person").Where("book_id = ?", bookID)
	if filter.Type != "" {
		query = query.Where("type = ?", filter.Type)
	}
	if filter.Status != "" {
		query = query.Where("status = ?", filter.Status)
	}
	if filter.PersonID != 0 {
		query = query.Where("person_id = ?", filter.PersonID)
	}
	limit := filter.Limit
	if limit <= 0 || limit > 500 {
		limit = 200
	}
	var orders []models.Order
	if err := query.Order("id desc").Limit(limit).Find(&orders).Error; err != nil {
		schemaHelper.Rollback(tx)
		return nil, err
	}
	schemaHelper.Commit(tx)
	return orders, nil
}

func (s *OrderService) Get(tenantID int64, id uint64) (*models.Order, error) {
	tx := schemaHelper.Start(s.DB, tenantID)
	var order models.Order
	if err := tx.Preload("Person").Preload("Warehouse").Preload("Lines", func(db *gorm.DB) *gorm.DB { return db.Order("id asc") }).
		Preload("Lines.Product.Unit").Preload("Lines.Product.Taxes").First(&order, id).Error; err != nil {
		schemaHelper.Rollback(tx)
		return nil, err
	}
	schemaHelper.Commit(tx)
	return &order, nil
}

func (s *OrderService) Create(tenantID int64, bookID uint64, order *models.Order) error {
	if err := normalizeOrder(order); err != nil {
		return err
	}
	order.ID = 0
	order.BookId = bookID
	order.Status = models.OrderStatusNew
	order.Version = 1
	for _, line := range order.Lines {
		line.ID = 0
		line.OrderId = 0
		line.ConvertedQuantity = 0
		line.BookId = bookID
	}
	tx := schemaHelper.Start(s.DB, tenantID)
	var max uint64
	if err := tx.Model(&models.Order{}).Where("type = ? AND book_id = ?", order.Type, bookID).
		Select("COALESCE(MAX(serial),0)").Scan(&max).Error; err != nil {
		schemaHelper.Rollback(tx)
		return err
	}
	order.Serial = max + 1
	if err := tx.Create(order).Error; err != nil {
		schemaHelper.Rollback(tx)
		return err
	}
	return schemaHelper.Commit(tx).Error
}

// Update replaces the editable content of an order. The caller must send the version it loaded.
func (s *OrderService) Update(tenantID int64, order *models.Order) error {
	if err := normalizeOrder(order); err != nil {
		return err
	}
	tx := schemaHelper.Start(s.DB, tenantID)
	var current models.Order
	if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Preload("Lines").First(&current, order.ID).Error; err != nil {
		schemaHelper.Rollback(tx)
		return err
	}
	if err := CheckVersion(current.Version, order.Version, false); err != nil {
		schemaHelper.Rollback(tx)
		return err
	}
	if !CanConvertOrder(current.Status) || hasConversion(current.Lines) {
		schemaHelper.Rollback(tx)
		return ErrOrderNotEditable
	}
	status := current.Status
	if order.Status == models.OrderStatusNew || order.Status == models.OrderStatusInProgress {
		status = order.Status
	}
	if err := tx.Unscoped().Where("order_id = ?", current.ID).Delete(&models.OrderLine{}).Error; err != nil {
		schemaHelper.Rollback(tx)
		return err
	}
	for _, line := range order.Lines {
		line.ID = 0
		line.OrderId = current.ID
		line.ConvertedQuantity = 0
		line.BookId = current.BookId
		if err := tx.Create(line).Error; err != nil {
			schemaHelper.Rollback(tx)
			return err
		}
	}
	if err := tx.Model(&current).Updates(map[string]interface{}{
		"person_id":      order.PersonId,
		"warehouse_id":   order.WarehouseId,
		"price_level_id": order.PriceLevelId,
		"visitor_id":     order.VisitorId,
		"date_time":      order.DateTime,
		"due_date":       order.DueDate,
		"ref_number":     order.RefNumber,
		"description":    order.Description,
		"amount":         order.Amount,
		"status":         status,
		"version":        current.Version + 1,
	}).Error; err != nil {
		schemaHelper.Rollback(tx)
		return err
	}
	order.Version = current.Version + 1
	return schemaHelper.Commit(tx).Error
}

// Cancel cancels an order (the remaining quantity is simply abandoned; invoices already issued stay).
func (s *OrderService) Cancel(tenantID int64, id uint64, version int) error {
	tx := schemaHelper.Start(s.DB, tenantID)
	var current models.Order
	if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&current, id).Error; err != nil {
		schemaHelper.Rollback(tx)
		return err
	}
	if err := CheckVersion(current.Version, version, false); err != nil {
		schemaHelper.Rollback(tx)
		return err
	}
	if current.Status == models.OrderStatusCompleted || current.Status == models.OrderStatusCanceled {
		schemaHelper.Rollback(tx)
		return ErrOrderNotConvertible
	}
	if err := tx.Model(&current).Updates(map[string]interface{}{
		"status":  models.OrderStatusCanceled,
		"version": current.Version + 1,
	}).Error; err != nil {
		schemaHelper.Rollback(tx)
		return err
	}
	return schemaHelper.Commit(tx).Error
}

// proportionalDiscount keeps the discount proportional to the quantity that is actually invoiced.
func proportionalDiscount(discount, ordered, requested float64) float64 {
	if ordered <= 0 || requested <= 0 {
		return 0
	}
	return decimal.NewFromFloat(discount).Mul(decimal.NewFromFloat(requested)).Div(decimal.NewFromFloat(ordered)).Round(0).InexactFloat64()
}

// DraftInvoice builds a pre-filled invoice (not saved) for the requested quantities (one per order line,
// in line order). It validates the quantities against the remaining quantity of each line.
func (s *OrderService) DraftInvoice(tenantID int64, id uint64, requested []float64) (*models.Invoice, error) {
	order, err := s.Get(tenantID, id)
	if err != nil {
		return nil, err
	}
	if _, err := PlanOrderConversion(order.Status, lineQuantities(order.Lines), requested); err != nil {
		return nil, err
	}
	invoiceType := models.InvoiceTypeSale
	if order.Type == models.OrderTypePurchase {
		invoiceType = models.InvoiceTypePurchase
	}
	draft := &models.Invoice{
		InvoiceType:  invoiceType,
		Person:       order.Person,
		PersonId:     order.PersonId,
		Warehouse:    order.Warehouse,
		WarehouseId:  order.WarehouseId,
		PriceLevelId: order.PriceLevelId,
		VisitorId:    order.VisitorId,
		RefNumber:    order.RefNumber,
		Description:  order.Description,
		BookId:       order.BookId,
	}
	for i, line := range order.Lines {
		if requested[i] <= 0 {
			continue
		}
		draft.Lines = append(draft.Lines, &models.InvoiceLine{
			Product:        line.Product,
			ProductId:      line.ProductId,
			UnitId:         line.UnitId,
			Description:    line.Description,
			UnitPrice:      line.UnitPrice,
			QuantityUnit:   requested[i],
			DiscountAmount: proportionalDiscount(line.DiscountAmount, line.Quantity, requested[i]),
		})
	}
	return draft, nil
}

// MarkConverted records that an invoice was created from the order: it applies the validated
// quantities to the lines, links the invoice and derives the new status, all in one transaction.
func (s *OrderService) MarkConverted(tenantID int64, id uint64, invoiceID uint64, version int, requested []float64) (*models.Order, error) {
	if invoiceID == 0 {
		return nil, ErrInvalidOrder
	}
	tx := schemaHelper.Start(s.DB, tenantID)
	defer tx.Rollback()
	order, err := loadOrderForConversion(tx, id, version)
	if err != nil {
		return nil, err
	}
	if err := saveOrderConversion(tx, order, invoiceID, requested); err != nil {
		return nil, err
	}
	if err := schemaHelper.Commit(tx).Error; err != nil {
		return nil, err
	}
	return order, nil
}

type OrderConversion struct {
	OrderID    uint64    `json:"order_id"`
	Version    int       `json:"version"`
	Quantities []float64 `json:"quantities"`
}

func (conversion OrderConversion) validateInvoice(order *models.Order, invoice *models.Invoice) error {
	invoiceType := models.InvoiceTypeSale
	if order.Type == models.OrderTypePurchase {
		invoiceType = models.InvoiceTypePurchase
	}
	if invoice.BookId != order.BookId || invoice.PersonId != order.PersonId || invoice.InvoiceType != invoiceType {
		return ErrOrderConversionMismatch
	}
	if _, err := PlanOrderConversion(order.Status, lineQuantities(order.Lines), conversion.Quantities); err != nil {
		return err
	}
	position := 0
	for index, line := range order.Lines {
		requested := conversion.Quantities[index]
		if requested == 0 {
			continue
		}
		if position >= len(invoice.Lines) {
			return ErrOrderConversionMismatch
		}
		actual := invoice.Lines[position]
		if actual == nil || actual.ProductId != line.ProductId || actual.UnitId != line.UnitId ||
			actual.QuantityUnit != requested || actual.QuantityBigUnit != 0 {
			return ErrOrderConversionMismatch
		}
		position++
	}
	if position != len(invoice.Lines) {
		return ErrOrderConversionMismatch
	}
	return nil
}

func loadOrderForConversion(tx *gorm.DB, id uint64, version int) (*models.Order, error) {
	if id == 0 {
		return nil, ErrInvalidOrder
	}
	var order models.Order
	if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&order, id).Error; err != nil {
		return nil, err
	}
	if err := CheckVersion(order.Version, version, false); err != nil {
		return nil, err
	}
	if err := tx.Where("order_id = ?", order.ID).Order("id asc").Find(&order.Lines).Error; err != nil {
		return nil, err
	}
	return &order, nil
}

func saveOrderConversion(tx *gorm.DB, order *models.Order, invoiceID uint64, requested []float64) error {
	updated, err := PlanOrderConversion(order.Status, lineQuantities(order.Lines), requested)
	if err != nil {
		return err
	}
	for i, line := range order.Lines {
		if err := tx.Model(line).Update("converted_quantity", updated[i]).Error; err != nil {
			return err
		}
		line.ConvertedQuantity = updated[i]
	}
	var already int64
	if err := tx.Model(&models.OrderInvoice{}).Where("order_id = ? AND invoice_id = ?", order.ID, invoiceID).Count(&already).Error; err != nil {
		return err
	}
	if already > 0 {
		return ErrInvalidOrder
	}
	quantities, err := json.Marshal(requested)
	if err != nil {
		return err
	}
	link := models.OrderInvoice{OrderId: order.ID, InvoiceId: invoiceID, Quantities: string(quantities)}
	if err := tx.Create(&link).Error; err != nil {
		return err
	}
	status := OrderStatusFromLines(order.Status, lineQuantities(order.Lines))
	version := order.Version + 1
	if err := tx.Model(order).Updates(map[string]interface{}{
		"status":  status,
		"version": version,
	}).Error; err != nil {
		return err
	}
	order.Status = status
	order.Version = version
	return nil
}

// UndoConversion removes the link between an order and an invoice and gives the invoiced quantities
// back to the order lines (used before deleting an invoice that was created from the order).
func (s *OrderService) UndoConversion(tenantID int64, id uint64, invoiceID uint64, version int) (*models.Order, error) {
	tx := schemaHelper.Start(s.DB, tenantID)
	var order models.Order
	if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&order, id).Error; err != nil {
		schemaHelper.Rollback(tx)
		return nil, err
	}
	if err := CheckVersion(order.Version, version, false); err != nil {
		schemaHelper.Rollback(tx)
		return nil, err
	}
	var link models.OrderInvoice
	if err := tx.Where("order_id = ? AND invoice_id = ?", order.ID, invoiceID).First(&link).Error; err != nil {
		schemaHelper.Rollback(tx)
		return nil, err
	}
	var quantities []float64
	if err := json.Unmarshal([]byte(link.Quantities), &quantities); err != nil {
		schemaHelper.Rollback(tx)
		return nil, err
	}
	var lines []*models.OrderLine
	if err := tx.Where("order_id = ?", order.ID).Order("id asc").Find(&lines).Error; err != nil {
		schemaHelper.Rollback(tx)
		return nil, err
	}
	if len(quantities) != len(lines) {
		schemaHelper.Rollback(tx)
		return nil, ErrOrderConversionMismatch
	}
	for i, line := range lines {
		restored := AddPayed(line.ConvertedQuantity, -quantities[i])
		if restored < 0 {
			restored = 0
		}
		if err := tx.Model(line).Update("converted_quantity", restored).Error; err != nil {
			schemaHelper.Rollback(tx)
			return nil, err
		}
		line.ConvertedQuantity = restored
	}
	if err := tx.Unscoped().Delete(&link).Error; err != nil {
		schemaHelper.Rollback(tx)
		return nil, err
	}
	status := OrderStatusFromLines(order.Status, lineQuantities(lines))
	if order.Status == models.OrderStatusCompleted {
		status = OrderStatusFromLines(models.OrderStatusNew, lineQuantities(lines))
	}
	if err := tx.Model(&order).Updates(map[string]interface{}{"status": status, "version": order.Version + 1}).Error; err != nil {
		schemaHelper.Rollback(tx)
		return nil, err
	}
	if err := schemaHelper.Commit(tx).Error; err != nil {
		return nil, err
	}
	order.Status = status
	order.Version++
	order.Lines = lines
	return &order, nil
}
