package inventory

import (
	"bytes"
	"context"
	"fmt"
	ptime "github.com/yaa110/go-persian-calendar"
	"goledger/config"
	"goledger/goledger-core/dtos"
	"goledger/goledger-core/models"
	"goledger/protos/inventoryCardex"
	"goledger/utils"
	"google.golang.org/grpc"
	"io"
	"os"
	"time"
)

func GetCardexPdfReport(request dtos.ProductCardexOutputDto, tenant *models.Tenant, filter dtos.ReportFilter) ([]byte, error) {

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

	c := inventoryCardex.NewInventoryCardexrClient(conn)

	cardexList := inventoryCardex.InventoryCardex{}
	cardexList.ReportTitle = "گزارش کاردکس کالا"
	cardexList.ReportDatetime = ptime.New(time.Now()).Format(config.JalaliDateTimeFormat)
	cardexList.LimitMessage = generateProductCardexLimitMessage(filter)

	for _, dto := range request.Records {

		var data = inventoryCardex.Cardex{
			ProductId:     fmt.Sprintf("%d", dto.ProductId),
			Datetme:       "",
			ProductCode:   dto.ProductCode,
			ProductTitle:  dto.ProductTitle,
			Description:   dto.Description,
			SheetName:     dto.SheetName,
			WarehouseName: dto.WarehouseName,
			UnitName:      dto.UnitName,
			Quantity:      dto.Quantity,
			SheetId:       fmt.Sprintf("%d", dto.SheetId),
		}

		if dto.SheetEffect == 1 {
			data.SheetEffect = "ورود"
		} else {
			data.SheetEffect = "خروج"
		}

		if dto.DateTime != nil {
			data.Datetme = ptime.New(*dto.DateTime).Format(config.JalaliDateTimeFormat)
		}

		cardexList.InventoryCardexList = append(cardexList.InventoryCardexList, &data)
	}

	cardexList.CompanyName = tenant.Name

	if tenant.Setting != nil {
		cardexList.CurrencyFormat = tenant.Setting.BusinessCurrency
	}

	stream, err := c.GetInventoryCardexRender(context.Background(), &cardexList)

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

func generateProductCardexLimitMessage(filter dtos.ReportFilter) string {
	var limitMessage = ""

	if filter.FromDate != nil {
		tm, err := time.Parse(config.Layout, *filter.FromDate)
		if err == nil {
			limitMessage += fmt.Sprintf("از تاریخ: %s", ptime.New(tm).Format(config.JalaliDateTimeFormat))
			limitMessage += "  "
		}
	}

	if filter.ToDate != nil {
		tm, err := time.Parse(config.Layout, *filter.ToDate)
		if err == nil {
			limitMessage += fmt.Sprintf("تا تاریخ: %s", ptime.New(tm).Format(config.JalaliDateTimeFormat))
			limitMessage += "  "
		}
	}

	if filter.ProductName != "" {
		limitMessage += fmt.Sprintf("کالا: %s", filter.ProductName)
		limitMessage += "  "
	}

	if filter.WarehouseName != "" {
		limitMessage += fmt.Sprintf("انبار: %s", filter.WarehouseName)
		limitMessage += "  "
	}

	return limitMessage
}
