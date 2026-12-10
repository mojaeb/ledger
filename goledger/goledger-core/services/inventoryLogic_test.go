package services

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"goledger/goledger-core/models"
)

func TestValidateTransfer(t *testing.T) {
	stock := map[uint64]float64{1: 10, 2: 5}
	assert.NoError(t, ValidateTransfer(1, 2, []TransferQty{{1, 10}, {2, 5}}, stock))
	assert.ErrorIs(t, ValidateTransfer(1, 1, []TransferQty{{1, 1}}, stock), ErrTransferInvalid, "same warehouse")
	assert.ErrorIs(t, ValidateTransfer(0, 2, []TransferQty{{1, 1}}, stock), ErrTransferInvalid)
	assert.ErrorIs(t, ValidateTransfer(1, 2, nil, stock), ErrTransferInvalid)
	assert.ErrorIs(t, ValidateTransfer(1, 2, []TransferQty{{1, 0}}, stock), ErrTransferInvalid)
	assert.ErrorIs(t, ValidateTransfer(1, 2, []TransferQty{{1, 11}}, stock), ErrTransferInsufficientStock)
	assert.ErrorIs(t, ValidateTransfer(1, 2, []TransferQty{{9, 1}}, stock), ErrTransferInsufficientStock, "unknown product has no stock")
}

func TestValidateTransfer_SplitLinesOfOneProductAreSummed(t *testing.T) {
	stock := map[uint64]float64{1: 10}
	// each line fits, together they do not
	assert.ErrorIs(t, ValidateTransfer(1, 2, []TransferQty{{1, 6}, {1, 6}}, stock), ErrTransferInsufficientStock)
	assert.NoError(t, ValidateTransfer(1, 2, []TransferQty{{1, 6}, {1, 4}}, stock))
	assert.Equal(t, []TransferQty{{1, 10}}, MergeTransferLines([]TransferQty{{1, 6}, {1, 4}}))
}

func TestPlanConsignmentReturn(t *testing.T) {
	lines := []OrderLineQty{{Ordered: 10}, {Ordered: 4, Converted: 1}}
	updated, err := PlanConsignmentReturn(lines, []float64{3, 3})
	assert.NoError(t, err)
	assert.Equal(t, []float64{3, 4}, updated)
	_, err = PlanConsignmentReturn(lines, []float64{11, 0})
	assert.ErrorIs(t, err, ErrConsignmentReturnExceeds)
	_, err = PlanConsignmentReturn(lines, []float64{0, 4})
	assert.ErrorIs(t, err, ErrConsignmentReturnExceeds, "only 3 left on the second line")
	_, err = PlanConsignmentReturn(lines, []float64{0, 0})
	assert.ErrorIs(t, err, ErrConsignmentNothingToReturn)
	_, err = PlanConsignmentReturn(lines, []float64{1})
	assert.ErrorIs(t, err, ErrConsignmentInvalid)
}

func TestConsignmentStatusFromLines(t *testing.T) {
	assert.Equal(t, models.ConsignmentOpen, ConsignmentStatusFromLines([]OrderLineQty{{Ordered: 5}}))
	assert.Equal(t, models.ConsignmentPartiallyReturned, ConsignmentStatusFromLines([]OrderLineQty{{Ordered: 5, Converted: 2}}))
	assert.Equal(t, models.ConsignmentReturned, ConsignmentStatusFromLines([]OrderLineQty{{Ordered: 5, Converted: 5}, {Ordered: 1, Converted: 1}}))
	assert.Equal(t, models.ConsignmentOpen, ConsignmentStatusFromLines(nil))
}

func TestComputeStockTakeDiffs(t *testing.T) {
	surplus, shortage := ComputeStockTakeDiffs([]StockTakeCount{
		{ProductID: 1, System: 10, Counted: 12},
		{ProductID: 2, System: 10, Counted: 7.5},
		{ProductID: 3, System: 4, Counted: 4},
		{ProductID: 4, System: 0.3, Counted: 0.1 + 0.2}, // equal counts produce no difference
	})
	assert.Equal(t, []StockDiff{{1, 2}}, surplus)
	assert.Equal(t, []StockDiff{{2, 2.5}}, shortage)
}

func TestSuggestReorder(t *testing.T) {
	assert.Equal(t, 0.0, SuggestReorder(50, 10, 100), "above minimum")
	assert.Equal(t, 0.0, SuggestReorder(1, 0, 100), "no minimum configured")
	assert.Equal(t, 95.0, SuggestReorder(5, 10, 100))
	assert.Equal(t, 10.0, SuggestReorder(10, 10, 0), "no maximum: order up to twice the minimum")
	assert.Equal(t, 15.0, SuggestReorder(5, 10, 8), "maximum not above minimum is ignored")
}

func TestParseScaleBarcode(t *testing.T) {
	cfg := ScaleBarcodeConfig{Prefix: "21", ProductDigits: 5, ValueDigits: 5, Divisor: 1000, HasCheckDigit: true}
	product, weight, ok := ParseScaleBarcode("2112345012345", cfg)
	assert.True(t, ok)
	assert.Equal(t, "12345", product)
	assert.Equal(t, 1.234, weight)

	for _, bad := range []string{"", "3112345012345", "211234501234", "21123450123456", "21123450123a5"} {
		_, _, ok := ParseScaleBarcode(bad, cfg)
		assert.False(t, ok, bad)
	}
	_, _, ok = ParseScaleBarcode("2112345012345", ScaleBarcodeConfig{Prefix: "21", ProductDigits: 5, ValueDigits: 5, HasCheckDigit: true})
	assert.False(t, ok, "divisor is required")
}

func TestEAN13CheckDigit(t *testing.T) {
	d, ok := EAN13CheckDigit("400638133393")
	assert.True(t, ok)
	assert.Equal(t, 1, d)
	d, ok = EAN13CheckDigit("590123412345")
	assert.True(t, ok)
	assert.Equal(t, 7, d)
	_, ok = EAN13CheckDigit("123")
	assert.False(t, ok)
	_, ok = EAN13CheckDigit("40063813339x")
	assert.False(t, ok)
}
