package services

import (
	"encoding/json"
	"errors"
	"strconv"
	"strings"

	"goledger/goledger-core/models"
)

var (
	ErrInvalidPrintTemplate = errors.New("invalid cheque print template: size must be positive and the fields a valid JSON object")
	persianOnes             = []string{"صفر", "یک", "دو", "سه", "چهار", "پنج", "شش", "هفت", "هشت", "نه", "ده", "یازده", "دوازده", "سیزده", "چهارده", "پانزده", "شانزده", "هفده", "هجده", "نوزده"}
	persianTens             = []string{"", "", "بیست", "سی", "چهل", "پنجاه", "شصت", "هفتاد", "هشتاد", "نود"}
	persianHundreds         = []string{"", "صد", "دویست", "سیصد", "چهارصد", "پانصد", "ششصد", "هفتصد", "هشتصد", "نهصد"}
	persianScales           = []string{"", "هزار", "میلیون", "میلیارد", "تریلیون", "کوادریلیون", "کوینتیلیون"}
)

// threeDigitsToWords converts 1..999.
func threeDigitsToWords(n int) string {
	var parts []string
	if h := n / 100; h > 0 {
		parts = append(parts, persianHundreds[h])
	}
	rest := n % 100
	switch {
	case rest == 0:
	case rest < 20:
		parts = append(parts, persianOnes[rest])
	default:
		parts = append(parts, persianTens[rest/10])
		if u := rest % 10; u > 0 {
			parts = append(parts, persianOnes[u])
		}
	}
	return strings.Join(parts, " و ")
}

// AmountToPersianWords writes an integer amount in Persian words ("یک میلیون و دویست و پنجاه هزار").
func AmountToPersianWords(n int64) string {
	if n == 0 {
		return persianOnes[0]
	}
	negative := n < 0
	// work with uint64 so math.MinInt64 does not overflow when negated
	u := uint64(n)
	if negative {
		u = uint64(-(n + 1)) + 1
	}
	var groups []string
	for scale := 0; u > 0; scale++ {
		chunk := int(u % 1000)
		u /= 1000
		if chunk == 0 {
			continue
		}
		words := threeDigitsToWords(chunk)
		if persianScales[scale] != "" {
			words += " " + persianScales[scale]
		}
		groups = append([]string{words}, groups...)
	}
	result := strings.Join(groups, " و ")
	if negative {
		return "منفی " + result
	}
	return result
}

// GroupDigits formats 1234567 as "1,234,567".
func GroupDigits(n int64) string {
	s := strconv.FormatInt(n, 10)
	sign := ""
	if strings.HasPrefix(s, "-") {
		sign, s = "-", s[1:]
	}
	var out []byte
	for i := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			out = append(out, ',')
		}
		out = append(out, s[i])
	}
	return sign + string(out)
}

// FieldPosition is where one field is printed on the leaf (millimetres from the top-left corner).
type FieldPosition struct {
	X        float64 `json:"x"`
	Y        float64 `json:"y"`
	FontSize float64 `json:"font_size"`
	Width    float64 `json:"width,omitempty"`
	Hidden   bool    `json:"hidden,omitempty"`
}

// ChequePrintItem is one text to draw at a position.
type ChequePrintItem struct {
	Field    string  `json:"field"`
	Text     string  `json:"text"`
	X        float64 `json:"x"`
	Y        float64 `json:"y"`
	FontSize float64 `json:"font_size"`
	Width    float64 `json:"width,omitempty"`
}

// ChequePrintData is what is printed on the leaf.
type ChequePrintData struct {
	Amount       int64
	Payee        string
	DueDate      string // already formatted (Jalali) by the caller
	ChequeNumber string
	SayadId      string
	Description  string
}

// ValidatePrintTemplate checks size and the JSON layout.
func ValidatePrintTemplate(t *models.ChequePrintTemplate) error {
	if t.BankName == "" || t.WidthMm <= 0 || t.HeightMm <= 0 {
		return ErrInvalidPrintTemplate
	}
	var fields map[string]FieldPosition
	if err := json.Unmarshal([]byte(t.Fields), &fields); err != nil {
		return ErrInvalidPrintTemplate
	}
	for _, f := range fields {
		// everything must stay on the leaf
		if f.X < 0 || f.Y < 0 || f.X > t.WidthMm || f.Y > t.HeightMm || f.FontSize < 0 {
			return ErrInvalidPrintTemplate
		}
	}
	return nil
}

// BuildChequePrint resolves the template into draw items for the given cheque data.
// Fields missing from the template, hidden fields and empty texts are skipped; the order is stable.
func BuildChequePrint(t *models.ChequePrintTemplate, data ChequePrintData) ([]ChequePrintItem, error) {
	if err := ValidatePrintTemplate(t); err != nil {
		return nil, err
	}
	var fields map[string]FieldPosition
	_ = json.Unmarshal([]byte(t.Fields), &fields) // validated above
	texts := []struct{ field, text string }{
		{"amount_digits", GroupDigits(data.Amount)},
		{"amount_words", AmountToPersianWords(data.Amount) + " ریال"},
		{"payee", data.Payee},
		{"due_date", data.DueDate},
		{"cheque_number", data.ChequeNumber},
		{"sayad_id", data.SayadId},
		{"description", data.Description},
	}
	var items []ChequePrintItem
	for _, it := range texts {
		pos, ok := fields[it.field]
		if !ok || pos.Hidden || strings.TrimSpace(it.text) == "" {
			continue
		}
		size := pos.FontSize
		if size == 0 {
			size = 10
		}
		items = append(items, ChequePrintItem{Field: it.field, Text: it.text, X: pos.X, Y: pos.Y, FontSize: size, Width: pos.Width})
	}
	return items, nil
}
