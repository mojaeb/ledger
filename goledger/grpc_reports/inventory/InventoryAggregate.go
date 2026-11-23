package inventory

import (
	"bytes"
	"context"
	"fmt"
	ptime "github.com/yaa110/go-persian-calendar"
	"goledger/config"
	"goledger/goledger-core/dtos"
	"goledger/goledger-core/models"
	"goledger/protos/inventoryAggregateReport"
	"goledger/utils"
	"google.golang.org/grpc"
	"io"
	"os"
	"time"
)

func GetAggregateListPdfReport(request *dtos.AggregateReportDto, tenant *models.Tenant, filter dtos.ReportFilter) ([]byte, error) {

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

	c := inventoryAggregateReport.NewInventoryAggregateReporterClient(conn)

	report := inventoryAggregateReport.InventoryAggregateReport{}
	report.Datetime = ptime.New(time.Now()).Format(config.JalaliDateTimeFormat)
	for _, dto := range *request {
		var aggrigateReport = inventoryAggregateReport.InventoryAggregate{
			ProductId:     fmt.Sprintf("%d", dto.ProductId),
			ProductCode:   fmt.Sprintf("%d", dto.ProductCode),
			UnitName:      dto.UnitName,
			ProductTitle:  dto.ProductTitle,
			WarehouseName: dto.WarehouseName,
			SumIn:         dto.SumIn,
			SumOut:        dto.SumOut,
			AmountIn:      dto.AmountIn,
			AmountOut:     dto.AmountOut,
			Reminder:      dto.SumIn - dto.SumOut,
		}

		report.InventoryAggregateList = append(report.InventoryAggregateList, &aggrigateReport)
	}

	report.CompanyName = tenant.Name

	limitMessage := ""
	if filter.FromDate != nil {
		tm, err := time.Parse(config.Layout, *filter.FromDate)
		if err == nil {
			limitMessage += fmt.Sprintf("از تاریخ: %s", ptime.New(tm).Format(config.JalaliDateTimeFormat))
			limitMessage += "  "
		} else {
			utils.Log("error", err)
		}
	}

	if filter.ToDate != nil {
		tm, err := time.Parse(config.Layout, *filter.ToDate)
		if err == nil {
			limitMessage += fmt.Sprintf("تا تاریخ: %s", ptime.New(tm).Format(config.JalaliDateTimeFormat))
			limitMessage += "  "
		} else {
			utils.Log("error", err)
		}
	}

	if filter.WarehouseName != "" {
		limitMessage += fmt.Sprintf("انبار: %s", filter.WarehouseName)
		limitMessage += "  "
	}

	if filter.ProductName != "" {
		limitMessage += fmt.Sprintf("کالا: %s", filter.ProductName)
		limitMessage += "  "
	}
	report.LimitMessage = limitMessage
	stream, err := c.GetInventoryAggregateReportRender(context.Background(), &report)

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
