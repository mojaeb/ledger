package utils

import (
	"fmt"
	"github.com/360EntSecGroup-Skylar/excelize/v2"
	"goledger/config"
	"goledger/goledger-core/dtos"
	"unicode/utf8"
)

func GenerateBalanceSheetExcelReport(dto *dtos.BalanceSheetDTO) ([]byte, error) {
	/***
	f := excelize.NewFile()
	sheetName := "report"
	f.DeleteSheet("Sheet1")
	// Create a new sheet.
	sheetIndex := f.NewSheet(sheetName)
	f.SetActiveSheet(sheetIndex)

	cols := []string{
		"نام حساب (گروه دارایی)",
		"کد حساب(گروه دارایی)",
		"گروه(گروه دارایی)",
		"مبلغ(گروه دارایی)",
	}

	for _, col := range cols {
		f.InsertCol(sheetName, col)

	}

	err := f.InsertRow(sheetName, 1)
	if err != nil {
		return nil, err
	}

	err = f.SetSheetRow(sheetName, "A1", &cols)
	if err != nil {
		return nil, err
	}

	for index, record := range dto.Assets {
		err := f.InsertRow(sheetName, index+2)
		if err != nil {
			return nil, err
		}
		err = f.SetSheetRow(sheetName, "A"+strconv.Itoa(index+2), &[]interface{}{
			record.AccountName,
			record.AccountCode,
			record.GroupName,
			record.Balance,
		})

		if err != nil {
			return nil, err
		}
	}

	buffer, err := f.WriteToBuffer()
	if err != nil {
		return nil, err
	}
	return buffer.Bytes(), nil

	return nil, nil
	*/
	return nil, nil
}

// SetColWidth set cell width .
func SetExcelCellWidth(f *excelize.File, sheetName string) error {
	// Autofit all columns according to their text content
	cls, err := f.GetCols(sheetName)
	if err != nil {
		return err
	}
	for idx, col := range cls {
		largestWidth := 20
		for _, rowCell := range col {

			cellWidth := utf8.RuneCountInString(rowCell) + 2 // + 2 for margin
			if cellWidth > largestWidth {
				largestWidth = cellWidth
			}
		}
		name, err := excelize.ColumnNumberToName(idx + 1)
		if err != nil {
			return err
		}
		style, err := f.NewStyle(config.ExcelReportHeaderStyle)
		if err == nil {
			f.SetCellStyle(sheetName, fmt.Sprintf("%s1", name), fmt.Sprintf("%s1", name), style)
		}
		f.SetColWidth(sheetName, name, name, float64(largestWidth))
	}

	return nil
}

// GetExcelCellName returns excel cells.
func GetExcelCellName(colNum int, cellNum int) string {

	switch colNum {
	case 1:
		return fmt.Sprintf("A%d", cellNum)
		break
	case 2:
		return fmt.Sprintf("B%d", cellNum)
		break
	case 3:
		return fmt.Sprintf("C%d", cellNum)
		break
	case 4:
		return fmt.Sprintf("D%d", cellNum)
		break
	case 5:
		return fmt.Sprintf("E%d", cellNum)
		break
	case 6:
		return fmt.Sprintf("F%d", cellNum)
		break
	case 7:
		return fmt.Sprintf("G%d", cellNum)
		break
	case 8:
		return fmt.Sprintf("H%d", cellNum)
		break
	case 9:
		return fmt.Sprintf("I%d", cellNum)
		break
	case 10:
		return fmt.Sprintf("J%d", cellNum)
		break
	case 11:
		return fmt.Sprintf("K%d", cellNum)
		break
	case 12:
		return fmt.Sprintf("L%d", cellNum)
		break
	case 13:
		return fmt.Sprintf("M%d", cellNum)
		break
	case 14:
		return fmt.Sprintf("N%d", cellNum)
		break
	case 15:
		return fmt.Sprintf("O%d", cellNum)
		break
	case 16:
		return fmt.Sprintf("P%d", cellNum)
		break
	case 17:
		return fmt.Sprintf("Q%d", cellNum)
		break
	case 18:
		return fmt.Sprintf("R%d", cellNum)
		break
	}

	return ""
}

func GetCellNameByIndex(index int) string {

	switch index {
	case 1:
		return fmt.Sprintf("A")
		break
	case 2:
		return fmt.Sprintf("B")
		break
	case 3:
		return fmt.Sprintf("C")
		break
	case 4:
		return fmt.Sprintf("D")
		break
	case 5:
		return fmt.Sprintf("E")
		break
	case 6:
		return fmt.Sprintf("F")
		break
	case 7:
		return fmt.Sprintf("G")
		break
	case 8:
		return fmt.Sprintf("H")
		break
	case 9:
		return fmt.Sprintf("I")
		break
	case 10:
		return fmt.Sprintf("J")
		break
	case 11:
		return fmt.Sprintf("K")
		break
	case 12:
		return fmt.Sprintf("L")
		break
	case 13:
		return fmt.Sprintf("M")
		break
	case 14:
		return fmt.Sprintf("N")
		break
	case 15:
		return fmt.Sprintf("O")
		break
	case 16:
		return fmt.Sprintf("P")
		break
	case 17:
		return fmt.Sprintf("Q")
		break
	case 18:
		return fmt.Sprintf("R")
		break
	}

	return ""
}
