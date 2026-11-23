package moneyTransfer

import (
	"bytes"
	"context"
	"errors"
	ptime "github.com/yaa110/go-persian-calendar"
	"goledger/config"
	"goledger/goledger-core/models"
	"goledger/protos/moneyTransferReceipt"
	"goledger/utils"
	"google.golang.org/grpc"
	"io"
	"os"
	"time"
)

func GetMoneyTransferPdfReport(money *models.TransferMoney, tenant *models.Tenant) ([]byte, error) {

	if money == nil {
		return nil, errors.New("transfer money model is null")
	}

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

	c := moneyTransferReceipt.NewMoneyTransferReceipterClient(conn)

	moneyTransfer := moneyTransferReceipt.MoneyTransferReceipt{
		Source:                      getTransferMoneyTypeTitle(money.TypeSource),
		Destination:                 getTransferMoneyTypeTitle(money.TypeDestination),
		SourceExtraAccountName:      money.ExtraAccountSource.Name,
		DestinationExtraAccountName: money.ExtraAccountDestination.Name,
		Amount:                      money.Amount,
		Description:                 money.Description,
		Datetime:                    ptime.New(*money.Datetime).Format(config.JalaliDateTimeFormat),
		RefNumber:                   money.Ref,
	}

	if tenant != nil {
		moneyTransfer.CompanyName = tenant.Name
		if tenant.Setting != nil {
			moneyTransfer.CurrencyFormat = tenant.Setting.BusinessCurrency
		}
	}

	moneyTransfer.ReportDatetime = ptime.New(time.Now()).Format(config.JalaliDateTimeFormat)

	stream, err := c.GetMoneyTransferReceiptRender(context.Background(), &moneyTransfer)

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

func getTransferMoneyTypeTitle(transferMoneyType models.TransferMoneyType) string {
	var result = ""
	switch transferMoneyType {
	case 1:
		result = "بانک"
		break
	case 2:
		result = "صندوق"
	}

	return result
}
