package invoice

import (
	"bytes"
	"context"
	"fmt"
	ptime "github.com/yaa110/go-persian-calendar"
	"goledger/config"
	"goledger/goledger-core/dtos"
	"goledger/goledger-core/models"
	"goledger/protos/invoice/invoiceList"
	"goledger/utils"
	"google.golang.org/grpc"
	"io"
	"os"
	"time"
)

func GetInvoiceListPdfReport(request *[]models.Invoice, tenant *models.Tenant, filter dtos.ReportFilter, invoiceType models.InvoiceType) ([]byte, error) {

	addr := os.Getenv("PRINT_SERVER_ADDR")

	result := bytes.Buffer{}
	var conn *grpc.ClientConn

	var opts []grpc.DialOption
	opts = append(opts, grpc.WithInsecure())
	conn, err := grpc.Dial(addr, opts...)

	if err != nil {
		utils.Log("error", err.Error())
		return nil, err
	}
	defer conn.Close()
	c := invoiceList.NewInvoiceListerClient(conn)

	list := invoiceList.InvoiceList{}
	if invoiceType != 0 {
		list.ReportTitle = fmt.Sprintf("لیست %s", GetInvoiceTypeTitle(invoiceType))
	}
	for _, invoice := range *request {
		line := invoiceList.Line{
			Id:          invoice.ID,
			JournalId:   invoice.JournalId,
			Description: invoice.Description,
			Discount:    invoice.DiscountAmount,
			Tax:         invoice.TaxAmount,
			Amount:      invoice.Amount,
		}

		if invoice.DateTime != nil {
			line.Datetime = ptime.New(*invoice.DateTime).Format(config.JalaliDateTimeFormat)
		}

		if invoice.Person != nil {
			line.Person = invoice.Person.Name
		}

		list.Lines = append(list.Lines, &line)
	}

	list.ReportDatetime = ptime.New(time.Now()).Format(config.JalaliDateTimeFormat)
	if tenant.Setting != nil {
		list.CurrencyFormat = tenant.Setting.BusinessCurrency
		list.CompanyName = tenant.Name
	}

	list.LimitMessage = GetLimitMessage(filter)

	stream, err := c.GetInvoiceListRender(context.Background(), &list)

	if err != nil {
		utils.Log("error", err.Error())
		return nil, err
	}

	for {
		req, err := stream.Recv()
		if err == io.EOF {
			break
		}

		if err != nil {
			utils.Log("error", err.Error())
			return nil, err
		}

		chunk := req.GetChunk()

		result.Write(chunk)

	}

	return result.Bytes(), err

}

func GetLimitMessage(filter dtos.ReportFilter) string {

	var result = ""

	if filter.Id != "" && filter.Id != "0" {
		result += fmt.Sprintf("شناسه: %s", filter.Id)
		result += "  "
	}

	if filter.JournalId != nil {
		result += fmt.Sprintf("شناسه سند: %d", filter.JournalId)
		result += "  "
	}

	if filter.Datetime != nil {
		result += fmt.Sprintf("از تاریخ: %s", ptime.New(*filter.Datetime).Format(config.JalaliDateTimeFormat))
		result += "  "
	}

	if filter.PersonName != "" {
		result += fmt.Sprintf("شخص: %s", filter.PersonName)
		result += "  "
	}

	if filter.Description != "" {
		result += fmt.Sprintf("شرح: %s", filter.Description)
		result += "  "
	}

	return result
}

func GetInvoiceTypeTitle(invoiceTypes models.InvoiceType) string {

	res := ""

	switch invoiceTypes {

	case models.InvoiceTypeSale:
		res = "فاکتور فروش"
		break

	case models.InvoiceTypePerSale:
		res = "پیش فاکتور"
		break

	case models.InvoiceTypePurchase:
		res = "فاکتور خرید"
		break

	case models.InvoiceTypeReturnPurchase:
		res = "فاکتور برگشت از خرید"
		break

	case models.InvoiceTypeReturnSale:
		res = "فاکتور برگشت از فروش"
		break
	}

	return res
}
