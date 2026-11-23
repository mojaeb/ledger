package invoice

import (
	"bytes"
	"context"
	"fmt"
	ptime "github.com/yaa110/go-persian-calendar"
	"goledger/config"
	"goledger/goledger-core/models"
	"goledger/protos/invoice/invoiceDetails"
	"goledger/utils"
	"google.golang.org/grpc"
	"io"
	"os"
)

func GetInvoiceDetailsPdfReport(request *models.Invoice, tenant *models.Tenant) ([]byte, error) {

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

	c := invoiceDetails.NewInvoiceDetailerClient(conn)

	invoice := invoiceDetails.Invoice{}

	switch request.InvoiceType {

	case models.InvoiceTypeSale:
		invoice.InvoiceType = "فاکتور فروش"
		break

	case models.InvoiceTypePerSale:
		invoice.InvoiceType = "فاکتور قبل از فروش"
		break

	case models.InvoiceTypePurchase:
		invoice.InvoiceType = "فاکتور خرید"
		break

	case models.InvoiceTypeReturnPurchase:
		invoice.InvoiceType = "فاکتور بازگشت از خرید"
		break

	case models.InvoiceTypeReturnSale:
		invoice.InvoiceType = "فاکتور بازگشت از فروش"
		break
	}

	// fill the invoice fields
	invoice.Id = request.ID
	invoice.Amount = request.Amount
	invoice.TaxAmount = request.TaxAmount
	invoice.DiscountAmount = request.DiscountAmount
	invoice.RoundAmount = request.RoundAmount
	invoice.TotalGoodsAmount = request.TotalGoodsAmount
	invoice.TotalServiceAmount = request.TotalServiceAmount
	invoice.Description = request.Description
	invoice.JournalId = request.JournalId
	invoice.Serial = request.Serial
	invoice.RefNumber = request.RefNumber
	invoice.ContactName = request.ContactName
	invoice.ContactPhone = request.ContactPhone
	/// end ////

	for _, line := range request.Lines {

		ln := invoiceDetails.Line{
			Description:    line.Description,
			TaxAmount:      line.TaxAmount,
			DiscountAmount: line.DiscountAmount,
			//UnitPrice:       line.UnitPrice,
			//BigUnitPrice:    line.BigUnitPrice,
			Quantity:        line.Quantity,
			QuantityUnit:    line.QuantityUnit,
			QuantityBigUnit: line.QuantityBigUnit,
			AmountNet:       line.AmountNet,
			Amount:          line.Amount,
			ProductCode:     fmt.Sprintf("%d", line.ProductId),
		}

		if line.Unit != nil {
			ln.UnitName = line.Unit.Name
		}

		if line.QuantityBigUnit > 0 {
			ln.UnitPrice = line.BigUnitPrice
		} else if line.QuantityUnit > 0 {
			ln.UnitPrice = line.UnitPrice
		}

		ln.TotalAmountBeforeDiscount = line.BeforeDiscountAmount
		ln.TotalAmountAfterDiscount = line.AfterDiscountAmount

		invoice.Lines = append(invoice.Lines, &ln)
	}

	if request.DateTime != nil {
		invoice.DateTime = ptime.New(*request.DateTime).Format(config.JalaliDateTimeFormat)
	}

	invoice.Description = request.Description

	if request.Person != nil {
		person := &invoiceDetails.ExtraAccount{
			Name: request.Person.Name,
			Code: int64(request.Person.Code),
			Id:   request.Person.ID,
		}

		if request.Person != nil && request.Person.Meta != nil {

			for k, v := range *request.Person.Meta {

				if k == "mobile" {
					person.MobilePhoneNumber = v.(string)
				}

				if k == "phone" {
					person.MobilePhoneNumber = v.(string)
				}

				if k == "address" {
					person.FullAddress = v.(string)
				}

				if k == "province" {
					person.Province = v.(string)
				}

				if k == "city" {
					person.City = v.(string)
				}

				if k == "county" {
					person.County = v.(string)
				}

				if k == "national_number" {
					person.NationalId = v.(string)
				}

				if k == "reg_number" {
					person.RegNumber = v.(string)
				}

				if k == "economic_code" {
					person.EconomicCode = v.(string)
				}

				if k == "postal_code" {
					person.PostalCode = v.(string)
				}
			}

			invoice.Person = person
		}

	}

	if request.Visitor != nil {
		invoice.Visitor = &invoiceDetails.ExtraAccount{
			Name: request.Visitor.Name,
			Code: int64(request.Visitor.Code),
			Id:   request.Visitor.ID,
		}
	} else {

		invoice.Visitor = &invoiceDetails.ExtraAccount{}
	}

	if tenant != nil && tenant.Setting != nil {

		settings := tenant.Setting
		invoice.CurrencyFormat = settings.BusinessCurrency

		invoice.Tenant = &invoiceDetails.Tenant{
			Name:         tenant.Name,
			PhoneNumber:  settings.PhoneNumber,
			Address:      settings.Address,
			EconomicCode: settings.EconomicCode,
			NationalId:   settings.RegNumber,
			PostalCode:   settings.PostalCode,
			//RegistrationCode: settings.RegNumber,
			Province: settings.Province,
			City:     settings.City,
		}
	}

	stream, err := c.GetInvoiceDetailRender(context.Background(), &invoice)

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
