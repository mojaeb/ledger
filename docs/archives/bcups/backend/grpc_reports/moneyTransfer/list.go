package moneyTransfer

import (
	"bytes"
	"context"
	"fmt"
	ptime "github.com/yaa110/go-persian-calendar"
	"goledger/config"
	"goledger/goledger-core/dtos"
	"goledger/goledger-core/models"
	"goledger/protos/moneyTransferList"
	"goledger/utils"
	"google.golang.org/grpc"
	"io"
	"os"
	"strconv"
	"time"
)

func GetListPdfReport(request *[]models.TransferMoney, tenant *models.Tenant, filter dtos.ReportFilter) ([]byte, error) {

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

	c := moneyTransferList.NewMoneyTransferListerClient(conn)

	transferList := moneyTransferList.MoneyTransferList{}

	for _, transfer := range *request {
		var moneyTransfer = moneyTransferList.MoneyTransfer{
			Id:             transfer.ID,
			JournalId:      transfer.JournalId,
			Description:    transfer.Description,
			RefAccountName: transfer.ExtraAccountSource.Name,
			DesAccountName: transfer.ExtraAccountDestination.Name,
			Amount:         transfer.Amount,
			RefNumber:      transfer.Ref,
		}
		if transfer.Datetime != nil {
			moneyTransfer.Datetime = ptime.New(*transfer.Datetime).Format(config.JalaliDateTimeFormat)
		}
		transferList.MoneyTransfers = append(transferList.MoneyTransfers, &moneyTransfer)
	}
	transferList.LimitMessage = getTransferMoneyLimitMessage(filter)
	transferList.CompanyName = tenant.Name
	transferList.ReportDatetime = ptime.New(time.Now()).Format(config.JalaliDateTimeFormat)
	if tenant.Setting != nil {
		transferList.CurrencyFormat = tenant.Setting.BusinessCurrency
	}

	stream, err := c.GetMoneyTransferListRender(context.Background(), &transferList)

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

func getTransferMoneyLimitMessage(filter dtos.ReportFilter) string {

	var limitMessage = ""

	if filter.FromDate != nil {
		tm, err := time.Parse(config.GregorianDateTimeFormat, *filter.FromDate)
		if err == nil {
			limitMessage += fmt.Sprintf("از تاریخ: %s", ptime.New(tm).Format(config.JalaliDateTimeFormat))
			limitMessage += "  "
		}
	}

	if filter.ToDate != nil {
		tm, err := time.Parse(config.GregorianDateTimeFormat, *filter.ToDate)
		if err == nil {
			limitMessage += fmt.Sprintf("تا تاریخ: %s", ptime.New(tm).Format(config.JalaliDateTimeFormat))
			limitMessage += "  "
		}
	}

	if filter.Description != "" {
		limitMessage += fmt.Sprintf("شرح: %s", filter.Description)
		limitMessage += "  "
	}

	if filter.ExtraAccountSource != "" {
		limitMessage += fmt.Sprintf("حساب مبدا: %s", filter.ExtraAccountSource)
		limitMessage += "  "
	}

	if filter.ExtraAccountDest != "" {
		limitMessage += fmt.Sprintf("حساب مقصد: %s", filter.ExtraAccountDest)
		limitMessage += "  "
	}

	if filter.Amount != 0 {
		limitMessage += "مبلغ: " + strconv.FormatFloat(filter.Amount, 'f', -1, 64)
		limitMessage += "  "
	}

	return limitMessage

}
