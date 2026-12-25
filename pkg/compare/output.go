package compare

import (
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"strconv"

	"github.com/xuri/excelize/v2"
)

// ExcelFormatter handles formatting output to Excel files.
type ExcelFormatter struct {
	filePath string
}

// NewExcelFormatter creates a new Excel formatter.
func NewExcelFormatter(filePath string) *ExcelFormatter {
	return &ExcelFormatter{filePath: filePath}
}

// WriteReview writes review-format comparison results to an Excel file.
// When hasRef is true, includes the "Chinese" column (6 columns A-F); otherwise 5 columns (A-E).
func (ef *ExcelFormatter) WriteReview(rows []ReviewRow, hasRef bool) error {
	f := excelize.NewFile()
	defer f.Close()

	const sheet = "Sheet1"

	var headers []string
	var subColEnd string
	var wcCol string
	if hasRef {
		headers = []string{"start", "end", "Chinese", "Translation", "Revised", "word change"}
		subColEnd = "E"
		wcCol = "F"
	} else {
		headers = []string{"start", "end", "Translation", "Revised", "word change"}
		subColEnd = "D"
		wcCol = "E"
	}

	wrapStyle, err := f.NewStyle(&excelize.Style{
		Alignment: &excelize.Alignment{
			WrapText: true,
		},
	})
	if err != nil {
		return fmt.Errorf("failed to create wrap style: %w", err)
	}

	// Built-in Excel format 2 is "0.00".
	numStyle, err := f.NewStyle(&excelize.Style{
		NumFmt: 2,
	})
	if err != nil {
		return fmt.Errorf("failed to create number style: %w", err)
	}

	headerStyle, err := f.NewStyle(&excelize.Style{
		Font: &excelize.Font{Bold: true},
	})
	if err != nil {
		return fmt.Errorf("failed to create header style: %w", err)
	}

	greenFmt, err := f.NewConditionalStyle(&excelize.Style{
		Fill: excelize.Fill{Type: "pattern", Pattern: 1, Color: []string{"C6EFCE"}},
		Font: &excelize.Font{Color: "006100"},
	})
	if err != nil {
		return fmt.Errorf("failed to create green conditional style: %w", err)
	}

	redFmt, err := f.NewConditionalStyle(&excelize.Style{
		Fill: excelize.Fill{Type: "pattern", Pattern: 1, Color: []string{"FFC7CE"}},
		Font: &excelize.Font{Color: "9C0006"},
	})
	if err != nil {
		return fmt.Errorf("failed to create red conditional style: %w", err)
	}

	yellowFmt, err := f.NewConditionalStyle(&excelize.Style{
		Fill: excelize.Fill{Type: "pattern", Pattern: 1, Color: []string{"FFEB9C"}},
		Font: &excelize.Font{Color: "9C6500"},
	})
	if err != nil {
		return fmt.Errorf("failed to create yellow conditional style: %w", err)
	}

	if err := f.SetColWidth(sheet, "A", "B", 10); err != nil {
		return err
	}
	if err := f.SetColWidth(sheet, "C", subColEnd, 38); err != nil {
		return err
	}
	if err := f.SetColWidth(sheet, wcCol, wcCol, 8); err != nil {
		return err
	}
	if err := f.SetColStyle(sheet, "C:"+subColEnd, wrapStyle); err != nil {
		return err
	}
	if err := f.SetColStyle(sheet, wcCol, numStyle); err != nil {
		return err
	}

	// Write headers
	for i, h := range headers {
		cell := fmt.Sprintf("%c1", 'A'+byte(i))
		f.SetCellValue(sheet, cell, h)
		f.SetCellStyle(sheet, cell, cell, headerStyle)
	}

	// Write data rows
	for i, row := range rows {
		rowNum := i + 2

		f.SetCellValue(sheet, fmt.Sprintf("A%d", rowNum), row.Start)
		f.SetCellValue(sheet, fmt.Sprintf("B%d", rowNum), row.End)

		if hasRef {
			f.SetCellValue(sheet, fmt.Sprintf("C%d", rowNum), row.Chinese)
			f.SetCellValue(sheet, fmt.Sprintf("D%d", rowNum), row.Translation)
			f.SetCellValue(sheet, fmt.Sprintf("E%d", rowNum), row.Revised)
		} else {
			f.SetCellValue(sheet, fmt.Sprintf("C%d", rowNum), row.Translation)
			f.SetCellValue(sheet, fmt.Sprintf("D%d", rowNum), row.Revised)
		}

		if row.WordDiff != 0 {
			wcCell := fmt.Sprintf("%s%d", wcCol, rowNum)
			f.SetCellValue(sheet, wcCell, row.WordDiff)
			f.SetCellStyle(sheet, wcCell, wcCell, numStyle)
		}

		f.SetCellStyle(sheet, fmt.Sprintf("C%d", rowNum), fmt.Sprintf("%s%d", subColEnd, rowNum), wrapStyle)
	}

	wcRange := fmt.Sprintf("%s2:%s1048576", wcCol, wcCol)
	if err := f.SetConditionalFormat(sheet, wcRange, []excelize.ConditionalFormatOptions{
		{
			Type:     "cell",
			Criteria: "between",
			Format:   greenFmt,
			MinValue: "0.001",
			MaxValue: "0.399",
		},
		{
			Type:     "cell",
			Criteria: "between",
			Format:   redFmt,
			MinValue: "0.4",
			MaxValue: "0.99",
		},
		{
			Type:     "cell",
			Criteria: ">",
			Format:   yellowFmt,
			Value:    "0.99",
		},
	}); err != nil {
		return fmt.Errorf("failed to set conditional formatting: %w", err)
	}

	if err := f.SaveAs(ef.filePath); err != nil {
		return fmt.Errorf("failed to save Excel file: %w", err)
	}

	return nil
}

// WriteDatabase writes database-format comparison results to an Excel file.
func (ef *ExcelFormatter) WriteDatabase(rows []DatabaseRow) error {
	f := excelize.NewFile()
	defer f.Close()

	const sheet = "Sheet1"

	headers := []string{"start1", "end1", "text1", "start2", "end2", "text2"}
	for i, h := range headers {
		cell := fmt.Sprintf("%c1", 'A'+byte(i))
		f.SetCellValue(sheet, cell, h)
	}

	wrapStyle, err := f.NewStyle(&excelize.Style{
		Alignment: &excelize.Alignment{
			WrapText: true,
		},
	})
	if err != nil {
		return fmt.Errorf("failed to create wrap style: %w", err)
	}

	f.SetColWidth(sheet, "A", "B", 10)
	f.SetColWidth(sheet, "C", "C", 38)
	f.SetColWidth(sheet, "D", "E", 10)
	f.SetColWidth(sheet, "F", "F", 38)

	for i, row := range rows {
		rowNum := i + 2

		f.SetCellValue(sheet, fmt.Sprintf("A%d", rowNum), row.Start1)
		f.SetCellValue(sheet, fmt.Sprintf("B%d", rowNum), row.End1)
		f.SetCellValue(sheet, fmt.Sprintf("C%d", rowNum), row.Text1)
		f.SetCellValue(sheet, fmt.Sprintf("D%d", rowNum), row.Start2)
		f.SetCellValue(sheet, fmt.Sprintf("E%d", rowNum), row.End2)
		f.SetCellValue(sheet, fmt.Sprintf("F%d", rowNum), row.Text2)

		f.SetCellStyle(sheet, fmt.Sprintf("C%d", rowNum), fmt.Sprintf("C%d", rowNum), wrapStyle)
		f.SetCellStyle(sheet, fmt.Sprintf("F%d", rowNum), fmt.Sprintf("F%d", rowNum), wrapStyle)
	}

	if err := f.SaveAs(ef.filePath); err != nil {
		return fmt.Errorf("failed to save Excel file: %w", err)
	}

	return nil
}

// CSVFormatter handles formatting output to CSV files.
type CSVFormatter struct {
	filePath string
}

// NewCSVFormatter creates a new CSV formatter.
func NewCSVFormatter(filePath string) *CSVFormatter {
	return &CSVFormatter{filePath: filePath}
}

// WriteDatabase writes database-format comparison results (no header) to a CSV file.
func (cf *CSVFormatter) WriteDatabase(rows []DatabaseRow) error {
	file, err := os.Create(cf.filePath)
	if err != nil {
		return fmt.Errorf("failed to create CSV file: %w", err)
	}
	defer file.Close()

	return WriteDatabaseCSV(file, rows)
}

// WriteDatabaseCSV writes database-format rows (no header) as RFC 4180 CSV to w.
func WriteDatabaseCSV(w io.Writer, rows []DatabaseRow) error {
	cw := csv.NewWriter(w)
	for _, row := range rows {
		if err := cw.Write([]string{
			row.Start1,
			row.End1,
			row.Text1,
			row.Start2,
			row.End2,
			row.Text2,
		}); err != nil {
			return fmt.Errorf("failed to write CSV row: %w", err)
		}
	}
	cw.Flush()
	return cw.Error()
}

// WriteReview writes review-format comparison results (with header) to a CSV file.
func (cf *CSVFormatter) WriteReview(rows []ReviewRow, hasRef bool) error {
	file, err := os.Create(cf.filePath)
	if err != nil {
		return fmt.Errorf("failed to create CSV file: %w", err)
	}
	defer file.Close()

	return WriteReviewCSV(file, rows, hasRef)
}

// WriteReviewCSV writes review-format rows (with header) as RFC 4180 CSV to w.
func WriteReviewCSV(w io.Writer, rows []ReviewRow, hasRef bool) error {
	cw := csv.NewWriter(w)

	var header []string
	if hasRef {
		header = []string{"start", "end", "Chinese", "Translation", "Revised", "word change"}
	} else {
		header = []string{"start", "end", "Translation", "Revised", "word change"}
	}
	if err := cw.Write(header); err != nil {
		return fmt.Errorf("failed to write CSV header: %w", err)
	}

	for _, row := range rows {
		wc := ""
		if row.WordDiff != 0 {
			wc = strconv.FormatFloat(row.WordDiff, 'f', -1, 64)
		}
		var record []string
		if hasRef {
			record = []string{row.Start, row.End, row.Chinese, row.Translation, row.Revised, wc}
		} else {
			record = []string{row.Start, row.End, row.Translation, row.Revised, wc}
		}
		if err := cw.Write(record); err != nil {
			return fmt.Errorf("failed to write CSV row: %w", err)
		}
	}
	cw.Flush()
	return cw.Error()
}
