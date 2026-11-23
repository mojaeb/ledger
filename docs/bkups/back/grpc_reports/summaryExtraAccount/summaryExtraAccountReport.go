package summaryExtraAccount

import (
	"bytes"
	"context"
	"fmt"
	ptime "github.com/yaa110/go-persian-calendar"
	"goledger/config"
	"goledger/goledger-core/dtos"
	"goledger/goledger-core/models"
	"goledger/protos/extraAccountSummary"
	"goledger/utils"
	"google.golang.org/grpc"
	"io"
	"os"
	"time"
)

func GetPdfReport(summary dtos.ExtraAccountSummaryReportOutput, tenant *models.Tenant, fromDate *string, toDate *string, extraAccount string) ([]byte, error) {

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

	c := extraAccountSummary.NewExtraAccountSummaryerClient(conn)

	output := extraAccountSummary.ExtraAccountSummary{}
	output.ReportDatetime = ptime.New(time.Now()).Format(config.JalaliDateTimeFormat)
	output.ReportTitle = "گزارش گردش اجمالی حساب تفصیلی"

	if tenant != nil {
		output.CompanyName = tenant.Name
		if tenant.Setting != nil {
			output.CurrencyFormat = tenant.Setting.BusinessCurrency
		}
	}

	output.LimitMessage = generateExtraAccountSummaryLimitMessage(fromDate, toDate, extraAccount)

	for _, sm := range summary.Records {
		output.Transactions = append(output.Transactions, &extraAccountSummary.Transaction{
			AccountCode: fmt.Sprintf("%d", sm.AccountCode),
			AccountName: sm.AccountName,
			Credit:      sm.Credit,
			Debit:       sm.Debit,
			Balance:     sm.Balance,
		})
	}

	stream, err := c.GetExtraAccountSummaryRender(context.Background(), &output)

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

func generateExtraAccountSummaryLimitMessage(fromDate *string, toDate *string, extraAccountName string) string {
	var limitMessage = ""

	if fromDate != nil {
		tm, err := time.Parse(config.GregorianDateTimeFormat, *fromDate)
		if err == nil {
			limitMessage += fmt.Sprintf("از تاریخ: %s", ptime.New(tm).Format(config.JalaliDateTimeFormat))
			limitMessage += "  "
		}
	}

	if toDate != nil {
		tm, err := time.Parse(config.GregorianDateTimeFormat, *toDate)
		if err == nil {
			limitMessage += fmt.Sprintf("تا تاریخ: %s", ptime.New(tm).Format(config.JalaliDateTimeFormat))
			limitMessage += "  "
		}

	}

	if extraAccountName != "" {
		limitMessage += fmt.Sprintf("حساب تفصیلی: %s", extraAccountName)
	}

	return limitMessage
}
