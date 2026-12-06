package services

import (
	"math"
	"testing"

	"github.com/stretchr/testify/assert"
	"goledger/goledger-core/models"
)

func TestAmountToPersianWords(t *testing.T) {
	cases := map[int64]string{
		0:          "صفر",
		5:          "پنج",
		11:         "یازده",
		21:         "بیست و یک",
		100:        "صد",
		105:        "صد و پنج",
		999:        "نهصد و نود و نه",
		1000:       "یک هزار",
		12345:      "دوازده هزار و سیصد و چهل و پنج",
		1250000:    "یک میلیون و دویست و پنجاه هزار",
		1000000000: "یک میلیارد",
		2000001:    "دو میلیون و یک",
		-7:         "منفی هفت",
	}
	for n, want := range cases {
		assert.Equal(t, want, AmountToPersianWords(n), "n=%d", n)
	}
	assert.NotEmpty(t, AmountToPersianWords(math.MaxInt64))
	assert.NotEmpty(t, AmountToPersianWords(math.MinInt64))
}

func TestGroupDigits(t *testing.T) {
	assert.Equal(t, "0", GroupDigits(0))
	assert.Equal(t, "999", GroupDigits(999))
	assert.Equal(t, "1,000", GroupDigits(1000))
	assert.Equal(t, "1,234,567", GroupDigits(1234567))
	assert.Equal(t, "-12,345", GroupDigits(-12345))
}

func printTemplate() *models.ChequePrintTemplate {
	return &models.ChequePrintTemplate{
		BankName: "ملی", WidthMm: 170, HeightMm: 70,
		Fields: `{"amount_digits":{"x":120,"y":10,"font_size":12},"amount_words":{"x":20,"y":25},"payee":{"x":20,"y":35,"hidden":true},"due_date":{"x":140,"y":50}}`,
	}
}

func TestBuildChequePrint(t *testing.T) {
	items, err := BuildChequePrint(printTemplate(), ChequePrintData{Amount: 1250000, Payee: "علی", DueDate: "1405/02/10"})
	assert.NoError(t, err)
	fields := []string{}
	for _, it := range items {
		fields = append(fields, it.Field)
	}
	// payee is hidden, other fields are not in the template
	assert.ElementsMatch(t, []string{"amount_digits", "amount_words", "due_date"}, fields)
	assert.Equal(t, "1,250,000", items[0].Text)
	assert.Equal(t, 12.0, items[0].FontSize)
	assert.Equal(t, 10.0, items[1].FontSize, "default font size")
	assert.Equal(t, "یک میلیون و دویست و پنجاه هزار ریال", items[1].Text)
}

func TestValidatePrintTemplate(t *testing.T) {
	assert.NoError(t, ValidatePrintTemplate(printTemplate()))
	bad := printTemplate()
	bad.WidthMm = 0
	assert.ErrorIs(t, ValidatePrintTemplate(bad), ErrInvalidPrintTemplate)
	bad = printTemplate()
	bad.Fields = `not json`
	assert.ErrorIs(t, ValidatePrintTemplate(bad), ErrInvalidPrintTemplate)
	bad = printTemplate()
	bad.Fields = `{"amount_digits":{"x":999,"y":10}}`
	assert.ErrorIs(t, ValidatePrintTemplate(bad), ErrInvalidPrintTemplate, "field outside the leaf")
	bad = printTemplate()
	bad.BankName = ""
	assert.ErrorIs(t, ValidatePrintTemplate(bad), ErrInvalidPrintTemplate)
}
