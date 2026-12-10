package invoice

import (
	"testing"

	"github.com/stretchr/testify/require"
	"goledger/goledger-core/commons"
	"goledger/goledger-core/models"
)

func TestInvoicePrintEscapesUserFieldsAndAppliesPaper(t *testing.T) {
	document := &models.Invoice{
		InvoiceType: models.InvoiceTypeSale, ShippingAmount: 14, Amount: 114,
		CounterpartyName: "<script>alert(1)</script>",
		Meta:             &commons.JSONB{"config": map[string]interface{}{"footer_message": "پایان <فاکتور>"}},
	}
	for name, size := range map[string]string{"a4": "A4", "A5": "A5", "thermal": "80mm 200mm"} {
		html, err := RenderInvoiceHTML(document, "فروشگاه", name)
		require.NoError(t, err)
		require.Contains(t, string(html), "size: "+size)
		require.Contains(t, string(html), "پایان &lt;فاکتور&gt;")
		require.Contains(t, string(html), "کرایه حمل")
		require.NotContains(t, string(html), "<script>")
	}
	_, err := RenderInvoiceHTML(document, "", "unsupported")
	require.ErrorIs(t, err, ErrInvoicePrintTemplate)
}

func TestInvoicePrintPresetControlsHeadingFooterAndColumns(t *testing.T) {
	document := &models.Invoice{
		InvoiceType: models.InvoiceTypeSale, Description: "hidden description", Amount: 100,
		Lines: []*models.InvoiceLine{{Description: "visible product", Quantity: 2, UnitPrice: 50, Amount: 100}},
		Meta:  &commons.JSONB{"config": map[string]interface{}{"footer_message": "old footer"}},
	}
	html, err := RenderInvoicePresetHTML(document, "hidden business", models.InvoicePrintPreset{
		Paper: "thermal", Title: "Title <script>", Footer: "Custom footer",
		HideBusiness: true, HideDescription: true, HideUnitPrice: true,
	})
	require.NoError(t, err)
	require.Contains(t, string(html), "Title &lt;script&gt;")
	require.Contains(t, string(html), "<footer>Custom footer</footer>")
	require.Contains(t, string(html), "visible product")
	require.NotContains(t, string(html), "hidden business")
	require.NotContains(t, string(html), "hidden description")
	require.NotContains(t, string(html), "بهای واحد")
	require.NotContains(t, string(html), "old footer")
}
