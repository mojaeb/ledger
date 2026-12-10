package invoice

import (
	"bytes"
	"context"
	_ "embed"
	"errors"
	"fmt"
	"html/template"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	ptime "github.com/yaa110/go-persian-calendar"
	"goledger/goledger-core/models"
)

var (
	ErrInvoicePrintTemplate = errors.New("unknown invoice print template")
	ErrInvoicePDFRenderer   = errors.New("invoice PDF renderer is unavailable")
	//go:embed print.html
	invoicePrintHTML string
)

type invoicePrintLayout struct {
	Page    template.CSS
	Thermal bool
}

var invoicePrintLayouts = map[string]invoicePrintLayout{
	"a4":      {Page: "@page { size: A4; margin: 14mm; }"},
	"a5":      {Page: "@page { size: A5; margin: 9mm; }"},
	"thermal": {Page: "@page { size: 80mm 200mm; margin: 4mm; }", Thermal: true},
}

var invoicePrintTemplate = template.Must(template.New("invoice").Funcs(template.FuncMap{
	"number": func(number float64) string { return strconv.FormatFloat(number, 'f', -1, 64) },
}).Parse(invoicePrintHTML))

func RenderInvoiceHTML(invoice *models.Invoice, businessName, layoutName string) ([]byte, error) {
	return RenderInvoicePresetHTML(invoice, businessName, models.InvoicePrintPreset{Paper: layoutName})
}

func RenderInvoicePresetHTML(invoice *models.Invoice, businessName string, preset models.InvoicePrintPreset) ([]byte, error) {
	if preset.Paper == "" {
		preset.Paper = "a4"
	}
	layout, ok := invoicePrintLayouts[strings.ToLower(preset.Paper)]
	if !ok {
		return nil, ErrInvoicePrintTemplate
	}
	titles := map[models.InvoiceType]string{
		models.InvoiceTypeSale:           "فاکتور فروش",
		models.InvoiceTypePerSale:        "پیش‌فاکتور فروش",
		models.InvoiceTypeReturnSale:     "فاکتور برگشت از فروش",
		models.InvoiceTypePurchase:       "فاکتور خرید",
		models.InvoiceTypeReturnPurchase: "فاکتور برگشت از خرید",
	}
	data := struct {
		invoicePrintLayout
		Preset   models.InvoicePrintPreset
		Invoice  *models.Invoice
		Business string
		Title    string
		Date     string
		Person   string
		Footer   string
	}{invoicePrintLayout: layout, Preset: preset, Invoice: invoice, Business: businessName, Title: titles[invoice.InvoiceType]}
	if preset.Title != "" {
		data.Title = preset.Title
	}
	if invoice.DateTime != nil {
		data.Date = ptime.New(*invoice.DateTime).Format("yyyy/MM/dd")
	}
	data.Person = invoice.CounterpartyName
	if data.Person == "" && invoice.Person != nil {
		data.Person = invoice.Person.Name
	}
	if invoice.Meta != nil {
		switch config := (*invoice.Meta)["config"].(type) {
		case map[string]interface{}:
			data.Footer, _ = config["footer_message"].(string)
		case *models.InvoiceConfig:
			if config != nil {
				data.Footer = config.FooterMessage
			}
		}
	}
	if preset.Footer != "" {
		data.Footer = preset.Footer
	}
	var result bytes.Buffer
	if err := invoicePrintTemplate.Execute(&result, data); err != nil {
		return nil, err
	}
	return result.Bytes(), nil
}

func RenderInvoicePDF(ctx context.Context, html []byte) ([]byte, error) {
	browser := os.Getenv("INVOICE_PDF_BROWSER")
	if browser == "" {
		for _, name := range []string{"chromium", "chromium-browser", "google-chrome", "msedge"} {
			if path, err := exec.LookPath(name); err == nil {
				browser = path
				break
			}
		}
	}
	if browser == "" {
		return nil, ErrInvoicePDFRenderer
	}

	dir, err := os.MkdirTemp("", "ledger-invoice-print-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(dir)
	htmlPath := filepath.Join(dir, "invoice.html")
	pdfPath := filepath.Join(dir, "invoice.pdf")
	if err := os.WriteFile(htmlPath, html, 0600); err != nil {
		return nil, err
	}
	sourcePath := filepath.ToSlash(htmlPath)
	if !strings.HasPrefix(sourcePath, "/") {
		sourcePath = "/" + sourcePath
	}
	source := url.URL{Scheme: "file", Path: sourcePath}

	ctx, cancel := context.WithTimeout(ctx, 25*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, browser, "--headless", "--disable-gpu", "--no-first-run",
		"--disable-extensions", "--disable-sync", "--disable-background-networking", "--no-pdf-header-footer",
		"--user-data-dir="+filepath.Join(dir, "profile"), "--print-to-pdf="+pdfPath, source.String())
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvoicePDFRenderer, err)
	}
	result, err := os.ReadFile(pdfPath)
	if err != nil || !bytes.HasPrefix(result, []byte("%PDF-")) {
		return nil, ErrInvoicePDFRenderer
	}
	return result, nil
}
