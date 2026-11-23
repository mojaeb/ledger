package summaryJournal

import (
	"bytes"
	"context"
	"fmt"
	ptime "github.com/yaa110/go-persian-calendar"
	"goledger/config"
	"goledger/goledger-core/dtos"
	"goledger/goledger-core/models"
	"goledger/utils"
	"google.golang.org/grpc"
	"io"
	"os"
	"time"
)
import "goledger/protos/summaryJournal"

func GetPdfReport(summary dtos.SummaryJournal, tenant *models.Tenant, fromDate *string, toDate *string) ([]byte, error) {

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

	c := summaryJournal.NewSummaryJournalerClient(conn)

	journal := summaryJournal.SummaryJournal{}
	journal.ReportDatetime = ptime.New(time.Now()).Format(config.JalaliDateTimeFormat)
	journal.ReportTitle = "سند کل"

	if tenant != nil {
		journal.CompanyName = tenant.Name
		if tenant.Setting != nil {
			journal.CurrencyFormat = tenant.Setting.BusinessCurrency
		}
	}

	journal.LimitMessage = generateJournalSummaryLimitMessage(fromDate, toDate)

	for _, sm := range summary.Transactions {
		if sm.Debit != 0 {
			journal.Transactions = append(journal.Transactions, &summaryJournal.Transaction{
				AccountCode: fmt.Sprintf("%d", sm.AccountCode),
				AccountName: sm.AccountName,
				Credit:      0.00,
				Debit:       sm.Debit,
			})
		}
	}

	for _, sm := range summary.Transactions {
		if sm.Credit != 0 {
			journal.Transactions = append(journal.Transactions, &summaryJournal.Transaction{
				AccountCode: fmt.Sprintf("%d", sm.AccountCode),
				AccountName: sm.AccountName,
				Credit:      sm.Credit,
				Debit:       0.00,
			})
		}
	}

	stream, err := c.GetSummaryJournalRender(context.Background(), &journal)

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

func generateJournalSummaryLimitMessage(fromDate *string, toDate *string) string {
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
	return limitMessage
}
