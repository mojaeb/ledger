package inventory

import (
	"bytes"
	"context"
	"fmt"
	ptime "github.com/yaa110/go-persian-calendar"
	"goledger/config"
	"goledger/goledger-core/dtos"
	"goledger/goledger-core/models"
	"goledger/protos/inventorySheet"
	"goledger/utils"
	"google.golang.org/grpc"
	"io"
	"os"
	"time"
)

func GetSheetListPdfReport(request *[]models.InventorySheet, tenant *models.Tenant, filter dtos.ReportFilter) ([]byte, error) {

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

	c := inventorySheet.NewInventorySheeterClient(conn)

	sheetList := inventorySheet.InventorySheetList{}

	for _, sh := range *request {
		var sheet = inventorySheet.InventorySheet{
			Id:          sh.ID,
			Person:      sh.Person.Name,
			Inventory:   "",
			Description: sh.Description,
		}
		if sh.DateTime != nil {
			sheet.Datetime = ptime.New(*sh.DateTime).Format(config.JalaliDateTimeFormat)
		}
		sheetList.InventorySheetList = append(sheetList.InventorySheetList, &sheet)
	}

	sheetList.CompanyName = tenant.Name
	sheetList.LimitMessage = getInventorySheetListLimitMessage(filter)
	if tenant.Setting != nil {
		sheetList.CurrencyFormat = tenant.Setting.BusinessCurrency
	}

	stream, err := c.GetInventorySheetRender(context.Background(), &sheetList)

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

func getInventorySheetListLimitMessage(filter dtos.ReportFilter) string {
	var limitMessage = ""

	if filter.FromDate != nil {
		tm, err := time.Parse(*filter.FromDate, config.GregorianDateTimeFormat)
		if err == nil {
			limitMessage += fmt.Sprintf("از تاریخ: %s", ptime.New(tm).Format(config.JalaliDateTimeFormat))
			limitMessage += "  "
		}
	}

	if filter.ToDate != nil {
		tm, err := time.Parse(*filter.ToDate, config.GregorianDateTimeFormat)
		if err == nil {
			limitMessage += fmt.Sprintf("تا تاریخ: %s", ptime.New(tm).Format(config.JalaliDateTimeFormat))
			limitMessage += "  "
		}
	}

	if filter.PersonName != "" {
		limitMessage += fmt.Sprintf("شخص: %s", filter.PersonName)
		limitMessage += "  "
	}

	if filter.WarehouseName != "" {
		limitMessage += fmt.Sprintf("انبار: %s", filter.WarehouseName)
		limitMessage += "  "
	}

	return limitMessage
}
