package payments

import (
	"bytes"
	"context"
	"errors"
	ptime "github.com/yaa110/go-persian-calendar"
	"goledger/config"
	"goledger/goledger-core/dtos"
	"goledger/goledger-core/models"
	"goledger/protos/paymentReceipt"
	"goledger/utils"
	"google.golang.org/grpc"
	"io"
	"time"
)

func GetPaymentReceiptListPdfReport(paymentModel *models.Payment, tenant *models.Tenant, filter dtos.ReportFilter) ([]byte, error) {

	if paymentModel == nil {
		return nil, errors.New("payment is null")
	}

	addr := utils.GetReportServerAddress()

	result := bytes.Buffer{}
	var conn *grpc.ClientConn

	conn, err := grpc.Dial(addr, grpc.WithInsecure())
	if err != nil {
		utils.Log("error", err.Error())
		return nil, err
	}
	defer conn.Close()

	c := paymentReceipt.NewPaymentReceipterClient(conn)

	receipt := paymentReceipt.PaymentReceipt{}
	//receipt.LimitMessage = "گزارش رسید پرداخت"

	if paymentModel.DateTime != nil {
		receipt.Datetime = ptime.New(*paymentModel.DateTime).Format(config.JalaliDateTimeFormat)
	}

	receipt.Currency = tenant.Setting.BusinessCurrency
	receipt.CompanyName = tenant.Name

	if paymentModel.PaymentType == models.RECEIVE {
		receipt.ReportTitle = "برگه دریافت"
	}

	if paymentModel.PaymentType == models.PAY {
		receipt.ReportTitle = "برگه پرداخت"
	}

	receipt.PersonTitle = paymentModel.Person.Name

	receipt.Description = paymentModel.Description
	if paymentModel.Person != nil {
		receipt.PersonTitle = paymentModel.Person.Name
		receipt.Amount = paymentModel.Amount
	}

	receipt.CreatedAt = ptime.New(*paymentModel.CreatedAt).Format(config.JalaliDateTimeFormat)
	receipt.UpdatedAt = ptime.New(*paymentModel.UpdatedAt).Format(config.JalaliDateTimeFormat)
	receipt.Id = paymentModel.ID
	receipt.JournalId = paymentModel.JournalId
	receipt.ReportGenerateDatetime = ptime.New(time.Now()).Format(config.JalaliDateTimeFormat)

	for _, line := range paymentModel.Lines {
		if line.ExtraAccount != nil {
			ac := &paymentReceipt.ExtraAccount{
				Name:           line.ExtraAccount.Name,
				Amount:         line.Amount,
				RefNumber:      int64(line.RefNumber),
				BankName:       line.BankName,
				BankBranchName: line.BankBranch,
				ChequeNumber:   line.ChequeNumber,
			}

			switch line.LineType {
			case models.LineTypeBank:
				ac.AccountType = "بانک"
				break

			case models.LineTypeCheque:
				ac.AccountType = "چک"
				break

			case models.LineTypeCash:
				ac.AccountType = "صندوق"
				break

			case models.LineTypeSalary:
				ac.AccountType = "دستمزد"
				break

			}

			if line.DateTime != nil {
				ac.Datetime = ptime.New(*line.DateTime).Format(config.JalaliDateTimeFormat)
			}
			receipt.ExtraAccounts = append(receipt.ExtraAccounts, ac)

			//if line.Cheque != nil {
			//	cheq := &paymentReceipt.ExtraAccount{
			//		Name:           line.ExtraAccount.Name,
			//		Amount:         line.Amount,
			//		RefNumber:      int64(line.RefNumber),
			//		AccountType:    "چک",
			//		BankName:       line.Cheque.BankName,
			//		BankBranchName: line.BankBranch,
			//		ChequeNumber:   line.ChequeNumber,
			//	}
			//
			//	if line.DateTime != nil {
			//		cheq.Datetime = ptime.New(*line.DateTime).Format(config.JalaliDateTimeFormat)
			//	}
			//
			//	receipt.ExtraAccounts = append(receipt.ExtraAccounts, cheq)
			//}
		}
	}

	stream, err := c.GetPaymentReceiptRender(context.Background(), &receipt)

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
