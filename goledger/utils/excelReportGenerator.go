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
	case 2:
		return fmt.Sprintf("B%d", cellNum)
	case 3:
		return fmt.Sprintf("C%d", cellNum)
	case 4:
		return fmt.Sprintf("D%d", cellNum)
	case 5:
		return fmt.Sprintf("E%d", cellNum)
	case 6:
		return fmt.Sprintf("F%d", cellNum)
	case 7:
		return fmt.Sprintf("G%d", cellNum)
	case 8:
		return fmt.Sprintf("H%d", cellNum)
	case 9:
		return fmt.Sprintf("I%d", cellNum)
	case 10:
		return fmt.Sprintf("J%d", cellNum)
	case 11:
		return fmt.Sprintf("K%d", cellNum)
	case 12:
		return fmt.Sprintf("L%d", cellNum)
	case 13:
		return fmt.Sprintf("M%d", cellNum)
	case 14:
		return fmt.Sprintf("N%d", cellNum)
	case 15:
		return fmt.Sprintf("O%d", cellNum)
	case 16:
		return fmt.Sprintf("P%d", cellNum)
	case 17:
		return fmt.Sprintf("Q%d", cellNum)
	case 18:
		return fmt.Sprintf("R%d", cellNum)
	}

	return ""
}

func GetCellNameByIndex(index int) string {

	switch index {
	case 1:
		return fmt.Sprintf("A")
	case 2:
		return fmt.Sprintf("B")
	case 3:
		return fmt.Sprintf("C")
	case 4:
		return fmt.Sprintf("D")
	case 5:
		return fmt.Sprintf("E")
	case 6:
		return fmt.Sprintf("F")
	case 7:
		return fmt.Sprintf("G")
	case 8:
		return fmt.Sprintf("H")
	case 9:
		return fmt.Sprintf("I")
	case 10:
		return fmt.Sprintf("J")
	case 11:
		return fmt.Sprintf("K")
	case 12:
		return fmt.Sprintf("L")
	case 13:
		return fmt.Sprintf("M")
	case 14:
		return fmt.Sprintf("N")
	case 15:
		return fmt.Sprintf("O")
	case 16:
		return fmt.Sprintf("P")
	case 17:
		return fmt.Sprintf("Q")
	case 18:
		return fmt.Sprintf("R")
	}

	return ""
}
