package inventory

import (
	"bytes"
	"context"
	"fmt"
	ptime "github.com/yaa110/go-persian-calendar"
	"goledger/config"
	"goledger/goledger-core/models"
	"goledger/protos/inventorySheetDetails"
	"goledger/utils"
	"google.golang.org/grpc"
	"io"
	"os"
	"time"
)

func GetSheetDetailsPdfReport(request *models.InventorySheet, tenant *models.Tenant) ([]byte, error) {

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

	c := inventorySheetDetails.NewInventorySheetDetailerClient(conn)

	details := inventorySheetDetails.InventorySheetDetails{}
	details.Id = request.ID
	details.JournalId = request.JournalId
	details.ReportTitle = "جزئیات برگه انبار"
	details.Description = request.Description

	if request.Warehouse != nil {
		details.Inventory = request.Warehouse.Name
	}

	if request.Person != nil {
		details.Person = request.Person.Name
	}

	if request.DateTime != nil {
		details.Datetime = ptime.New(*request.DateTime).Format(config.JalaliDateTimeFormat)
	}

	if request.CreatedAt != nil {
		details.CreatedAt = ptime.New(*request.CreatedAt).Format(config.JalaliDateTimeFormat)
	}

	for _, sh := range request.Records {
		var sheet = inventorySheetDetails.Sheet{
			QuantityBigUnit: sh.QuantityBigUnit,
			QuantityUnit:    sh.QuantityUnit,
			Description:     sh.Description,
			Amount:          sh.Amount,
		}

		if sh.Unit != nil {
			sheet.Unit = sh.Unit.Name
		}

		if sh.BigUnit != nil {
			sheet.BigUnit = sh.BigUnit.Name
		}

		if sh.Product != nil {
			sheet.ProductName = fmt.Sprintf("%s:%s", sh.Product.Title, sh.Product.Code)
		}

		details.Lines = append(details.Lines, &sheet)
	}

	details.CompanyName = tenant.Name
	details.ReportDatetime = ptime.New(time.Now()).Format(config.JalaliDateTimeFormat)
	stream, err := c.GetInventorySheetDetailRender(context.Background(), &details)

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
