package compare

import (
	"fmt"
	"os"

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
func (ef *ExcelFormatter) WriteReview(rows []ReviewRow) error {
	f := excelize.NewFile()
	defer f.Close()

	// Create headers
	headers := []string{"start", "end", "Chinese", "Translation", "Revised", "word change"}
	for i, h := range headers {
		col := fmt.Sprintf("%c1", 'A'+byte(i))
		f.SetCellValue("Sheet1", col, h)
	}

	// Create styles
	wrapStyle, _ := f.NewStyle(&excelize.Style{
		Alignment: &excelize.Alignment{
			WrapText: true,
		},
	})

	greenStyle, _ := f.NewStyle(&excelize.Style{
		Fill: excelize.Fill{Type: "pattern", Pattern: 1, Color: []string{"C6EFCE"}},
		Font: &excelize.Font{Color: "006100"},
	})

	redStyle, _ := f.NewStyle(&excelize.Style{
		Fill: excelize.Fill{Type: "pattern", Pattern: 1, Color: []string{"FFC7CE"}},
		Font: &excelize.Font{Color: "9C0006"},
	})

	yellowStyle, _ := f.NewStyle(&excelize.Style{
		Fill: excelize.Fill{Type: "pattern", Pattern: 1, Color: []string{"FFEB9C"}},
		Font: &excelize.Font{Color: "9C6500"},
	})

	numStyle, _ := f.NewStyle(&excelize.Style{
		NumFmt: 22, // 0.00 format
	})

	// Set column widths
	f.SetColWidth("Sheet1", "A", "B", 10)
	f.SetColWidth("Sheet1", "C", "E", 38)
	f.SetColWidth("Sheet1", "F", "F", 8)

	// Write data rows
	for i, row := range rows {
		rowNum := i + 2

		// Set row data
		f.SetCellValue("Sheet1", fmt.Sprintf("A%d", rowNum), row.Start)
		f.SetCellValue("Sheet1", fmt.Sprintf("B%d", rowNum), row.End)
		f.SetCellValue("Sheet1", fmt.Sprintf("C%d", rowNum), row.Chinese)
		f.SetCellValue("Sheet1", fmt.Sprintf("D%d", rowNum), row.Original)
		f.SetCellValue("Sheet1", fmt.Sprintf("E%d", rowNum), row.Revised)

		if row.WordDiff > 0 {
			f.SetCellValue("Sheet1", fmt.Sprintf("F%d", rowNum), row.WordDiff)
			f.SetCellStyle("Sheet1", fmt.Sprintf("F%d", rowNum), fmt.Sprintf("F%d", rowNum), numStyle)

			// Apply conditional formatting based on word difference
			if row.WordDiff <= 0.399 {
				f.SetCellStyle("Sheet1", fmt.Sprintf("F%d", rowNum), fmt.Sprintf("F%d", rowNum), greenStyle)
			} else if row.WordDiff <= 0.99 {
				f.SetCellStyle("Sheet1", fmt.Sprintf("F%d", rowNum), fmt.Sprintf("F%d", rowNum), redStyle)
			} else {
				f.SetCellStyle("Sheet1", fmt.Sprintf("F%d", rowNum), fmt.Sprintf("F%d", rowNum), yellowStyle)
			}
		}

		// Apply text wrap to text columns
		f.SetCellStyle("Sheet1", fmt.Sprintf("C%d", rowNum), fmt.Sprintf("E%d", rowNum), wrapStyle)
	}

	// Save file
	if err := f.SaveAs(ef.filePath); err != nil {
		return fmt.Errorf("failed to save Excel file: %w", err)
	}

	return nil
}

// WriteDatabase writes database-format comparison results to an Excel file.
func (ef *ExcelFormatter) WriteDatabase(rows []DatabaseRow) error {
	f := excelize.NewFile()
	defer f.Close()

	// Create headers
	headers := []string{"start1", "end1", "text1", "start2", "end2", "text2"}
	for i, h := range headers {
		col := fmt.Sprintf("%c1", 'A'+byte(i))
		f.SetCellValue("Sheet1", col, h)
	}

	// Create wrap style
	wrapStyle, _ := f.NewStyle(&excelize.Style{
		Alignment: &excelize.Alignment{
			WrapText: true,
		},
	})

	// Set column widths
	f.SetColWidth("Sheet1", "A", "B", 10)
	f.SetColWidth("Sheet1", "C", "C", 38)
	f.SetColWidth("Sheet1", "D", "E", 10)
	f.SetColWidth("Sheet1", "F", "F", 38)

	// Write data rows
	for i, row := range rows {
		rowNum := i + 2

		f.SetCellValue("Sheet1", fmt.Sprintf("A%d", rowNum), row.Start1)
		f.SetCellValue("Sheet1", fmt.Sprintf("B%d", rowNum), row.End1)
		f.SetCellValue("Sheet1", fmt.Sprintf("C%d", rowNum), row.Text1)
		f.SetCellValue("Sheet1", fmt.Sprintf("D%d", rowNum), row.Start2)
		f.SetCellValue("Sheet1", fmt.Sprintf("E%d", rowNum), row.End2)
		f.SetCellValue("Sheet1", fmt.Sprintf("F%d", rowNum), row.Text2)

		// Apply text wrap
		f.SetCellStyle("Sheet1", fmt.Sprintf("C%d", rowNum), fmt.Sprintf("C%d", rowNum), wrapStyle)
		f.SetCellStyle("Sheet1", fmt.Sprintf("F%d", rowNum), fmt.Sprintf("F%d", rowNum), wrapStyle)
	}

	// Save file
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

// WriteDatabase writes database-format comparison results to a CSV file.
func (cf *CSVFormatter) WriteDatabase(rows []DatabaseRow) error {
	file, err := os.Create(cf.filePath)
	if err != nil {
		return fmt.Errorf("failed to create CSV file: %w", err)
	}
	defer file.Close()

	// Write data rows
	for _, row := range rows {
		line := fmt.Sprintf("%s,%s,%s,%s,%s,%s\n",
			escapeCSV(row.Start1),
			escapeCSV(row.End1),
			escapeCSV(row.Text1),
			escapeCSV(row.Start2),
			escapeCSV(row.End2),
			escapeCSV(row.Text2),
		)
		if _, err := file.WriteString(line); err != nil {
			return fmt.Errorf("failed to write CSV line: %w", err)
		}
	}

	return nil
}

// escapeCSV escapes a string for CSV output.
func escapeCSV(s string) string {
	if s == "" {
		return s
	}

	// Check if field needs quoting
	needsQuote := false
	for _, c := range s {
		if c == ',' || c == '"' || c == '\n' || c == '\r' {
			needsQuote = true
			break
		}
	}

	if !needsQuote {
		return s
	}

	// Quote the field and escape inner quotes
	result := "\""
	for _, c := range s {
		if c == '"' {
			result += "\"\""
		} else {
			result += string(c)
		}
	}
	result += "\""

	return result
}
