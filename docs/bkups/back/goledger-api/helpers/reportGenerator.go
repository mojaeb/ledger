package helpers

import (
	"bytes"
	"fmt"
	"github.com/01walid/goarabic"
	"github.com/jung-kurt/gofpdf"
	"goledger/goledger-core/dtos"
	"os"
	"strconv"
	"strings"
)

// generate pdf document for book entity .
func GeneratePdfReportForBook(balanceSheet *dtos.BalanceSheetDTO, tenantName string) ([]byte, error) {
	var bytes bytes.Buffer
	gwd, err := os.Getwd()
	if err != nil {
		return nil, err
	}
	pdf := gofpdf.New("L", "mm", "A4", gwd+".\\fonts")
	pdf.AddUTF8Font("Vazir-FD-WOL", "", "")
	pdf.AddUTF8Font("Vazir", "", "")
	pdf.SetFont("Vazir", "", 15)
	const (
		colCount = 4
		rowCount = 3
		margin   = 32.0
		fontHt   = 14.0 // point
	)
	pdf.RTL()
	pdf.SetHeaderFunc(func() {
		pdf.Text(158, 10, toUtf8("داریک سافت"))
	})

	//cellWd := (297 - margin - margin) / colCount
	//cellHt := pdf.PointToUnitConvert(fontHt) + 10.0
	pdf.AddPage()
	pdf.SetXY(margin, margin)
	pdf.Ln(-1)
	pdf.SetFontSize(12)
	//for x := range balanceSheet.Assets {
	//	pdf.SetLeftMargin(220)
	//	pdf.Cell(290, 10, toUtf8(balanceSheet.Assets[x].AccountName))
	//	pdf.Ln(-1)
	//}

	er := pdf.OutputFileAndClose("reza.pdf")
	if er != nil {
		fmt.Printf("%s\n", er)
	}

	return bytes.Bytes(), nil
}

func toUtf8(str string) string {
	chars := strings.Split(str, " ")
	result := ""

	for _, x := range chars {
		if strings.ContainsAny(strings.ToLower(x), "abcdefghijklmnopqrstuvwxyz") {
			x = goarabic.Reverse(x)
		} else if strings.ContainsAny(x, "0123456789") {
			x = goarabic.Reverse(x)
		} else if x == "\n" {
			x = "\n"
		}
		result += x + " "
	}
	return goarabic.ToGlyph(result)
}

func ReverseNumber(number int) int {
	strNumber := strconv.Itoa(number)
	reverseStrNumber := ""
	for length := len(strNumber); length > 0; length-- {
		reverseStrNumber += string(strNumber[length-1])
	}
	reverseNum, err := strconv.Atoi(reverseStrNumber)
	if err != nil {
		fmt.Println("Failure to cast String to int")
	}
	return reverseNum
}

/***

	// break
pdf.Ln(-1)

pdf.SetMargins(10, 10, 1)
pdf.SetFont("Vazir", "", 8)
// draw table header cells .
pdf.SetFillColor(240, 240, 240)
pdf.CellFormat(40, 10, toUtf8("هدر 1"), "1", 0, "", true, 0, "")
pdf.CellFormat(40, 10, toUtf8("هدر 2"), "1", 0, "", true, 0, "")
pdf.CellFormat(40, 10, toUtf8("هدر 3"), "1", 0, "", true, 0, "")
pdf.CellFormat(40, 10, toUtf8("هدر 4"), "1", 0, "", true, 0, "")
pdf.CellFormat(40, 10, toUtf8("هدر 5"), "1", 0, "", true, 0, "")
pdf.CellFormat(40, 10, toUtf8("هدر 6"), "1", 0, "", true, 0, "")
//pdf.SetFont("Times", "B", 16)
pdf.SetFillColor(255, 255, 255)
// break
pdf.Ln(-1)
for i := 0; i < 50; i++ {
	str := fmt.Sprintf(")%s:%d(", toUtf8("جمع کل "), ReverseNumber(3005789))
	// draw table body .
	pdf.CellFormat(40, 10, str, "1", 0, "L", false, 0, "")
	pdf.CellFormat(40, 10, str, "1", 0, "L", false, 0, "")
	pdf.CellFormat(40, 10, str, "1", 0, "L", false, 0, "")
	pdf.CellFormat(40, 10, str, "1", 0, "L", false, 0, "")
	pdf.CellFormat(40, 10, str, "1", 0, "L", false, 0, "")
	pdf.CellFormat(40, 10, str, "1", 0, "L", false, 0, "")
	pdf.Ln(-1)
}


	for rowJ := 0; rowJ < rowCount; rowJ++ {
		for colJ := 0; colJ < colCount; colJ++ {
			pdf.SetXY(margin+float64(colJ)*cellWd, margin+float64(rowJ)*cellHt)
			if rowJ == 1 && (colJ == 1 || colJ == 2) {
				if colJ == 1 { // Merged cells
					pdf.CellFormat(cellWd*2.0, cellHt, fmt.Sprintf("Merged cells"), "1", 0, "CM", false, 0, "")
				}
			} else {
				pdf.CellFormat(cellWd, cellHt, fmt.Sprintf("Row %d, Col %d", rowJ, colJ), "1", 0, "CM", false, 0, "")
			}
		}
	}
	***/
