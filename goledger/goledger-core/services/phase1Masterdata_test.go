package services

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"goledger/goledger-core/models"
)

// ---- price levels --------------------------------------------------------------------------

func TestNormalizePriceLevel_RequiresNameAndPurpose(t *testing.T) {
	assert.ErrorIs(t, normalizePriceLevel(&models.PriceLevel{Name: "  ", IsSale: true}), ErrInvalidPriceLevel)
	assert.ErrorIs(t, normalizePriceLevel(&models.PriceLevel{Name: "x"}), ErrInvalidPriceLevel)
	level := &models.PriceLevel{Name: "  عمده  ", IsSale: true}
	assert.NoError(t, normalizePriceLevel(level))
	assert.Equal(t, "عمده", level.Name)
}

func TestNormalizePriceLevel_DefaultFlags(t *testing.T) {
	// generic "default" becomes default for every purpose the level serves
	both := &models.PriceLevel{Name: "a", IsSale: true, IsPurchase: true, IsDefault: true}
	assert.NoError(t, normalizePriceLevel(both))
	assert.True(t, both.IsDefaultSale)
	assert.True(t, both.IsDefaultPurchase)

	saleOnly := &models.PriceLevel{Name: "a", IsSale: true, IsDefault: true}
	assert.NoError(t, normalizePriceLevel(saleOnly))
	assert.True(t, saleOnly.IsDefaultSale)
	assert.False(t, saleOnly.IsDefaultPurchase)

	// default for a purpose the level does not serve is rejected
	bad := &models.PriceLevel{Name: "a", IsSale: true, IsDefaultPurchase: true}
	assert.ErrorIs(t, normalizePriceLevel(bad), ErrInvalidPriceLevel)

	// IsDefault always mirrors the purpose-specific flags
	none := &models.PriceLevel{Name: "a", IsSale: true}
	assert.NoError(t, normalizePriceLevel(none))
	assert.False(t, none.IsDefault)
}

func TestParseExtraAccountExcelRows(t *testing.T) {
	accountType := &models.ExtraAccountType{
		Model: models.Model{ID: 1},
		MetaProperties: []models.MetaProperties{
			{Key: "person_type", Title: "نوع شخص", Required: true},
		},
	}
	rows := [][]string{
		{"نام", "کد", "نوع شخص"},
		{"  شخص نمونه  ", "  A-1 ", "حقیقی"},
		{"سطر ناقص"},
		{"تکراری", "A-1", "حقوقی"},
		{"شرکت", "A-2", "1"},
	}
	accounts, err := parseExtraAccountExcelRows(rows, accountType)
	if !assert.NoError(t, err) || !assert.Len(t, accounts, 2) {
		return
	}
	assert.Equal(t, "شخص نمونه", accounts[0].Name)
	assert.Equal(t, "A-1", accounts[0].ExternalCode)
	assert.Equal(t, "p", (*accounts[0].Meta)["person_type"])
	assert.Equal(t, "c", (*accounts[1].Meta)["person_type"])

	_, err = parseExtraAccountExcelRows(append(rows, []string{"ناقص", "A-3"}), accountType)
	if assert.Error(t, err) {
		assert.Contains(t, err.Error(), "row 6")
	}
}

func TestValidateProductPrice(t *testing.T) {
	seen := map[uint64]bool{}
	ok := &models.ProductPrice{PriceLevelID: 1, Price: 100, MinPrice: 50, MaxPrice: 200}
	assert.NoError(t, validateProductPrice(ok, seen))

	cases := map[string]*models.ProductPrice{
		"missing level":  {PriceLevelID: 0, Price: 1},
		"negative price": {PriceLevelID: 2, Price: -1},
		"negative min":   {PriceLevelID: 2, MinPrice: -1},
		"negative max":   {PriceLevelID: 2, MaxPrice: -1},
		"negative big":   {PriceLevelID: 2, BigUnitPrice: -1},
		"min above max":  {PriceLevelID: 2, MinPrice: 300, MaxPrice: 200},
	}
	for name, price := range cases {
		assert.ErrorIs(t, validateProductPrice(price, map[uint64]bool{}), ErrInvalidProductPrice, name)
	}
	// min without max is allowed (max 0 means unlimited)
	assert.NoError(t, validateProductPrice(&models.ProductPrice{PriceLevelID: 3, MinPrice: 300}, map[uint64]bool{}))
	// the same level twice for one product is rejected
	assert.ErrorIs(t, validateProductPrice(&models.ProductPrice{PriceLevelID: 1, Price: 5}, map[uint64]bool{1: true}), ErrInvalidProductPrice)
}

// ---- cheque books --------------------------------------------------------------------------

func TestValidateChequeBookRange(t *testing.T) {
	valid := &models.ChequeBook{BankExtraAccountID: 1, Series: "A", StartNumber: 100, EndNumber: 124}
	assert.NoError(t, validateChequeBookRange(valid))

	invalid := []models.ChequeBook{
		{Series: "A", StartNumber: 1, EndNumber: 2},                            // no bank
		{BankExtraAccountID: 1, StartNumber: 1, EndNumber: 2},                  // no series
		{BankExtraAccountID: 1, Series: "A", StartNumber: 0, EndNumber: 2},     // start must be positive
		{BankExtraAccountID: 1, Series: "A", StartNumber: 10, EndNumber: 9},    // descending range
		{BankExtraAccountID: 1, Series: "A", StartNumber: 1, EndNumber: 10001}, // more than 10000 leaves
	}
	for i := range invalid {
		assert.ErrorIs(t, validateChequeBookRange(&invalid[i]), ErrInvalidChequeBook)
	}
	// exactly 10000 leaves is the allowed maximum
	assert.NoError(t, validateChequeBookRange(&models.ChequeBook{BankExtraAccountID: 1, Series: "A", StartNumber: 1, EndNumber: 10000}))
}

func TestChequeLeafNumbersAreUniqueAndContiguous(t *testing.T) {
	numbers := chequeLeafNumbers(500, 509)
	assert.Len(t, numbers, 10)
	seen := map[int64]bool{}
	for _, n := range numbers {
		assert.False(t, seen[n], "duplicate leaf number %d", n)
		seen[n] = true
	}
	assert.Equal(t, int64(500), numbers[0])
	assert.Equal(t, int64(509), numbers[9])
}

func TestChequeRangesOverlap(t *testing.T) {
	assert.True(t, chequeRangesOverlap(1, 10, 10, 20), "touching at one number overlaps")
	assert.True(t, chequeRangesOverlap(5, 8, 1, 10), "contained range overlaps")
	assert.True(t, chequeRangesOverlap(1, 10, 5, 15))
	assert.False(t, chequeRangesOverlap(1, 10, 11, 20), "adjacent ranges do not overlap")
	assert.False(t, chequeRangesOverlap(21, 30, 1, 20))
}
