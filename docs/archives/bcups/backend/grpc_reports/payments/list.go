package payments

import (
	"bytes"
	"context"
	"fmt"
	ptime "github.com/yaa110/go-persian-calendar"
	"goledger/config"
	"goledger/goledger-core/dtos"
	"goledger/protos/payments"
	"strconv"

	"goledger/goledger-core/models"
	"goledger/utils"
	"google.golang.org/grpc"
	"io"
	"time"
)

func GetPaymentListPdfReport(request *[]models.Payment, tenant *models.Tenant, filter dtos.ReportFilter) ([]byte, error) {

	addr := utils.GetReportServerAddress()

	result := bytes.Buffer{}
	var conn *grpc.ClientConn

	conn, err := grpc.Dial(addr, grpc.WithInsecure())
	if err != nil {
		utils.Log("error", err.Error())
		return nil, err
	}
	defer conn.Close()

	c := payments.NewPaymentsListerClient(conn)

	paymentList := payments.PaymentList{}
	paymentList.ReportTitle = "گزارش لیست برگه های دریافت / پرداخت"
	paymentList.Datetime = ptime.New(time.Now()).Format(config.JalaliDateTimeFormat)
	paymentList.Currency = tenant.Setting.BusinessCurrency

	for _, rj := range *request {
		model := payments.Payment{
			Id:          rj.ID,
			JournalId:   rj.JournalId,
			Datetime:    ptime.New(*rj.DateTime).Format(config.JalaliDateTimeFormat),
			CreatedAt:   ptime.New(*rj.CreatedAt).Format(config.JalaliDateTimeFormat),
			Description: rj.Description,
			Amount:      rj.Amount,
		}

		if rj.Person != nil {
			model.Person = rj.Person.Name
		}

		paymentList.Payments = append(paymentList.Payments, &model)
	}

	paymentList.CompanyName = tenant.Name

	paymentList.LimitMessage = GenerateLimitMessage(filter)

	stream, err := c.GetPaymentListRender(context.Background(), &paymentList)

	if err != nil {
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

func GenerateLimitMessage(filter dtos.ReportFilter) string {
	var limitMessage = ""

	if filter.FromDate != nil {
		dt, err := time.Parse(config.GregorianDateTimeFormat, *filter.FromDate)
		if err == nil {
			limitMessage += fmt.Sprintf("از تاریخ: %s", ptime.New(dt).Format(config.JalaliDateTimeFormat))
		}
	}

	if filter.ToDate != nil {
		dt, err := time.Parse(config.GregorianDateTimeFormat, *filter.ToDate)
		if err == nil {
			limitMessage += "  "
			limitMessage += fmt.Sprintf("\t تا تاریخ: %s", ptime.New(dt).Format(config.JalaliDateTimeFormat))
		}
	}

	if filter.Amount != 0 {
		limitMessage += "  "
		limitMessage += "مبلغ: " + fmt.Sprintf(strconv.FormatFloat(filter.Amount, 'f', -1, 64))
	}

	if filter.PersonName != "" {
		limitMessage += "  "
		limitMessage += fmt.Sprintf("\t شخص: %s \t", filter.PersonName)
	}

	if filter.Id != "" && filter.Id != "0" {
		limitMessage += "  "
		limitMessage += fmt.Sprintf("\t شناسه: %s \t", filter.Id)
	}

	if filter.Description != "" {
		limitMessage += "  "
		limitMessage += fmt.Sprintf("\t شرح: %s \t", filter.Description)
	}

	return limitMessage
}
