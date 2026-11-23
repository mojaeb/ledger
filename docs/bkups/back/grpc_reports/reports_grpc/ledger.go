package ledgerReport

import (
	"bytes"
	"context"
	"fmt"
	ptime "github.com/yaa110/go-persian-calendar"
	"goledger/config"
	"goledger/goledger-core/dtos"
	"goledger/goledger-core/models"
	"goledger/grpc_reports/invoice"
	"goledger/protos/ledger"
	"google.golang.org/grpc"
	"io"
	"os"
	"strings"
	"time"
)

func GetLedgerPdfReport(filter dtos.InvoiceLedgerInputDto, model dtos.InvoiceLedgerOutputDto, tenant *models.Tenant) ([]byte, error) {

	result := bytes.Buffer{}
	var conn *grpc.ClientConn

	var opts []grpc.DialOption
	opts = append(opts, grpc.WithInsecure())
	conn, err := grpc.Dial(os.Getenv("PRINT_SERVER_ADDR"), opts...)

	if err != nil {
		return nil, err
	}

	defer conn.Close()

	c := ledger.NewLedgerReporterClient(conn)
	report := ledger.LedgerReport{}

	if tenant != nil {
		report.CompanyName = tenant.Name
		if tenant.Setting != nil {
			report.Currency = tenant.Setting.BusinessCurrency
		}
	}

	report.LimitMessage = generateLedgerReportLimitMessage(filter)

	for _, ln := range model {

		line := &ledger.LedgerLine{
			InvoiceId:      int64(ln.InvoiceId),
			InvoiceType:    invoice.GetInvoiceTypeTitle(ln.InvoiceType),
			ProductName:    ln.ProductName,
			PersonName:     ln.PersonName,
			WarehouseName:  ln.WarehouseName,
			Description:    ln.Description,
			Quantity:       fmt.Sprint(ln.Quantity, " ", ln.BigUnitName),
			UnitPrice:      ln.UnitPrice,
			AmountDiscount: ln.AmountDiscount,
			AmountTax:      ln.AmountTax,
			Amount:         ln.Amount,
		}

		if ln.Datetime != nil {
			line.Datetime = ptime.New(*ln.Datetime).Format(config.JalaliDateTimeFormat)
		}

		report.Lines = append(report.Lines, line)
	}

	stream, err := c.GetLedgerRender(context.Background(), &report)

	if err != nil {
		return nil, err
	}

	for {

		req, err := stream.Recv()

		if err == io.EOF {
			break
		}

		if err != nil {
			return nil, err
		}

		chunk := req.GetChunk()
		result.Write(chunk)
	}

	return result.Bytes(), err
}

/***
generate limit message string to show in pdf report header.
sample: ازتاریخ: 1400/06/23
*/
func generateLedgerReportLimitMessage(filter dtos.InvoiceLedgerInputDto) string {

	result := ""
	const delimiter = "    "

	result += fmt.Sprintf("تاریخ گزارش: %s", ptime.New(time.Now()).Format(config.JalaliDateTimeFormat))

	result += delimiter

	if filter.FromDate != nil {
		result += fmt.Sprintf("از تاریخ: %s", ptime.New(*filter.FromDate).Format(config.JalaliDateTimeFormat)) + delimiter
	}

	if filter.ToDate != nil {
		result += fmt.Sprintf("تا تاریخ: %s", ptime.New(*filter.ToDate).Format(config.JalaliDateTimeFormat)) + delimiter
	}

	if strings.TrimSpace(filter.ProductName) != "" {
		result += fmt.Sprintf(" کالا: %s", filter.ProductName) + delimiter
	}

	if strings.TrimSpace(filter.PersonName) != "" {
		result += fmt.Sprintf("شخص: %s", filter.PersonName) + delimiter
	}

	if strings.TrimSpace(filter.WarehouseName) != "" {
		result += fmt.Sprintf("انبار: %s", filter.WarehouseName)
	}

	if filter.InvoiceType > 0 {
		result += fmt.Sprintf("نوع: %s", invoice.GetInvoiceTypeTitle(models.InvoiceType(filter.InvoiceType))) + delimiter
	}

	return result
}

func getLedgerDescription(description string) string {

	return description
	//if strings.TrimSpace(description) != "" {
	//
	//	if len(description) <= 20 {
	//		return description
	//	}
	//
	//	return description[0:20] + "..."
	//}
	//
	//return ""
}
