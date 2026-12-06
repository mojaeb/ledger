package services

import (
	"errors"
	"strconv"
	"strings"

	"github.com/shopspring/decimal"
	"goledger/goledger-core/models"
)

var (
	ErrTransferInvalid           = errors.New("invalid transfer: two different warehouses and at least one line with a positive quantity are required")
	ErrTransferInsufficientStock = errors.New("transfer quantity exceeds the stock of the source warehouse")
	ErrConsignmentInvalid        = errors.New("invalid consignment: direction, person and lines with positive quantity are required")
	ErrConsignmentReturnExceeds  = errors.New("returned quantity exceeds the quantity still held")
	ErrConsignmentNothingToReturn = errors.New("no quantity was selected for return")
	ErrStockTakeInvalid          = errors.New("invalid stock take: warehouse and counted lines (non-negative, one per product) are required")
	ErrStockTakeFinalized        = errors.New("the stock take is already finalized")
	ErrSheetTypeNotConfigured    = errors.New("the required inventory sheet type is not configured in the settings")
)

// TransferQty is the quantity of one product to move.
type TransferQty struct {
	ProductID uint64
	Quantity  float64
}

// MergeTransferLines sums quantities of the same product, keeping the first-appearance order.
func MergeTransferLines(lines []TransferQty) []TransferQty {
	index := map[uint64]int{}
	var out []TransferQty
	for _, l := range lines {
		if i, ok := index[l.ProductID]; ok {
			out[i].Quantity = decimal.NewFromFloat(out[i].Quantity).Add(decimal.NewFromFloat(l.Quantity)).InexactFloat64()
			continue
		}
		index[l.ProductID] = len(out)
		out = append(out, l)
	}
	return out
}

// ValidateTransfer checks the warehouses, quantities and that the merged quantity of every product
// is available in the source warehouse. available maps productID to the source stock.
func ValidateTransfer(fromWarehouse, toWarehouse uint64, lines []TransferQty, available map[uint64]float64) error {
	if fromWarehouse == 0 || toWarehouse == 0 || fromWarehouse == toWarehouse || len(lines) == 0 {
		return ErrTransferInvalid
	}
	for _, l := range lines {
		if l.ProductID == 0 || l.Quantity <= 0 {
			return ErrTransferInvalid
		}
	}
	for _, l := range MergeTransferLines(lines) {
		if decimal.NewFromFloat(l.Quantity).GreaterThan(decimal.NewFromFloat(available[l.ProductID])) {
			return ErrTransferInsufficientStock
		}
	}
	return nil
}

// PlanConsignmentReturn validates the quantities handed back (one per line) and returns the new
// returned quantity of each line.
func PlanConsignmentReturn(lines []OrderLineQty, requested []float64) ([]float64, error) {
	updated, err := PlanOrderConversion(models.OrderStatusNew, lines, requested)
	switch {
	case errors.Is(err, ErrOrderConversionExceeds):
		return nil, ErrConsignmentReturnExceeds
	case errors.Is(err, ErrOrderNothingToConvert):
		return nil, ErrConsignmentNothingToReturn
	case err != nil:
		return nil, ErrConsignmentInvalid
	}
	return updated, nil
}

// ConsignmentStatusFromLines: nothing returned -> open, everything returned -> returned, else partially_returned.
func ConsignmentStatusFromLines(lines []OrderLineQty) string {
	anyReturned, allReturned := false, len(lines) > 0
	for _, l := range lines {
		if l.Converted > 0 {
			anyReturned = true
		}
		if RemainingQuantity(l) > 0 {
			allReturned = false
		}
	}
	switch {
	case allReturned:
		return models.ConsignmentReturned
	case anyReturned:
		return models.ConsignmentPartiallyReturned
	}
	return models.ConsignmentOpen
}

// StockTakeCount is the physical count of one product compared with the system quantity.
type StockTakeCount struct {
	ProductID uint64
	System    float64
	Counted   float64
}

// StockDiff is a positive difference (surplus or shortage amount in absolute value).
type StockDiff struct {
	ProductID uint64
	Quantity  float64
}

// ComputeStockTakeDiffs splits the differences into surplus (counted > system) and shortage (counted < system).
func ComputeStockTakeDiffs(counts []StockTakeCount) (surplus, shortage []StockDiff) {
	for _, c := range counts {
		diff := decimal.NewFromFloat(c.Counted).Sub(decimal.NewFromFloat(c.System))
		switch {
		case diff.IsPositive():
			surplus = append(surplus, StockDiff{ProductID: c.ProductID, Quantity: diff.InexactFloat64()})
		case diff.IsNegative():
			shortage = append(shortage, StockDiff{ProductID: c.ProductID, Quantity: diff.Neg().InexactFloat64()})
		}
	}
	return surplus, shortage
}

// SuggestReorder proposes a purchase quantity: when the stock is at or below the minimum, order up to the
// maximum (or twice the minimum when no maximum is set). Returns 0 when no minimum is configured.
func SuggestReorder(inventory, minStock, maxStock float64) float64 {
	if minStock <= 0 || inventory > minStock {
		return 0
	}
	target := maxStock
	if target <= minStock {
		target = minStock * 2
	}
	return decimal.NewFromFloat(target).Sub(decimal.NewFromFloat(inventory)).InexactFloat64()
}

// ScaleBarcodeConfig describes the weighted-barcode layout of a scale: prefix + product code + value + check digit.
type ScaleBarcodeConfig struct {
	Prefix        string  // e.g. "2"
	ProductDigits int     // e.g. 5
	ValueDigits   int     // e.g. 5
	Divisor       float64 // value / divisor = kilograms (or money), e.g. 1000
	HasCheckDigit bool
}

// ParseScaleBarcode extracts the product code and the weight/price from a scale label.
func ParseScaleBarcode(code string, cfg ScaleBarcodeConfig) (productCode string, value float64, ok bool) {
	code = strings.TrimSpace(code)
	need := len(cfg.Prefix) + cfg.ProductDigits + cfg.ValueDigits
	if cfg.HasCheckDigit {
		need++
	}
	if cfg.ProductDigits <= 0 || cfg.ValueDigits <= 0 || cfg.Divisor <= 0 || len(code) != need || !strings.HasPrefix(code, cfg.Prefix) {
		return "", 0, false
	}
	for _, r := range code {
		if r < '0' || r > '9' {
			return "", 0, false
		}
	}
	start := len(cfg.Prefix)
	productCode = code[start : start+cfg.ProductDigits]
	raw, err := strconv.ParseInt(code[start+cfg.ProductDigits:start+cfg.ProductDigits+cfg.ValueDigits], 10, 64)
	if err != nil {
		return "", 0, false
	}
	return productCode, decimal.NewFromInt(raw).Div(decimal.NewFromFloat(cfg.Divisor)).InexactFloat64(), true
}

// EAN13CheckDigit computes the check digit of the first 12 digits of an EAN-13 barcode.
func EAN13CheckDigit(first12 string) (int, bool) {
	if len(first12) != 12 {
		return 0, false
	}
	sum := 0
	for i, r := range first12 {
		if r < '0' || r > '9' {
			return 0, false
		}
		d := int(r - '0')
		if i%2 == 1 {
			d *= 3
		}
		sum += d
	}
	return (10 - sum%10) % 10, true
}
