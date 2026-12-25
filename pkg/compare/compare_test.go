package compare

import (
	"bytes"
	"encoding/csv"
	"math"
	"os"
	"path/filepath"
	"testing"

	"github.com/xuri/excelize/v2"
)

func TestReviewCompareAndOuterJoin(t *testing.T) {
	dir := t.TempDir()
	from := filepath.Join(dir, "from.sbv")
	to := filepath.Join(dir, "to.sbv")
	ref := filepath.Join(dir, "ref.sbv")

	fromContent := "0:00:01.000,0:00:03.000\nHello world\n\n0:00:05.000,0:00:07.000\nCompletely unique alpha line\n"
	toContent := "0:00:01.000,0:00:03.000\nHello brave world\n\n0:01:09.000,0:01:11.000\nZebra quartz\n"
	refContent := "0:00:01.000,0:00:03.000\n你好世界 \n\n0:00:03.500,0:00:04.500\n仅参考\n"

	for path, content := range map[string]string{from: fromContent, to: toContent, ref: refContent} {
		if err := os.WriteFile(path, []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
	}

	res, err := ReviewCompare(from, to, ref, false)
	if err != nil {
		t.Fatalf("ReviewCompare failed: %v", err)
	}
	if !res.HasRef {
		t.Fatalf("expected HasRef=true")
	}

	rows := res.FormatReviewRows(true)
	if len(rows) != 4 {
		t.Fatalf("expected 4 rows, got %d: %+v", len(rows), rows)
	}

	// Row 0: matched + ref joined (ref trailing space preserved)
	if rows[0].Start != "00:00:01.000" || rows[0].Chinese != "你好世界 " {
		t.Errorf("row 0 unexpected: %+v", rows[0])
	}
	wantWC := 1.0 - (2.0 * 11.0 / (11.0 + 17.0)) // "Hello world" (11) vs "Hello brave world" (17)
	if math.Abs(rows[0].WordDiff-wantWC) > 1e-12 {
		t.Errorf("row 0 WordDiff = %.15f, want %.15f", rows[0].WordDiff, wantWC)
	}

	// Row 1: ref-only row sorted between 00:00:01 and 00:00:05
	if rows[1].Start != "00:00:03.500" || rows[1].Chinese != "仅参考" || rows[1].Translation != "" || rows[1].Revised != "" {
		t.Errorf("row 1 unexpected: %+v", rows[1])
	}
	// Row 2: from-only
	if rows[2].Start != "00:00:05.000" || rows[2].Translation != "Completely unique alpha line" || rows[2].Revised != "" {
		t.Errorf("row 2 unexpected: %+v", rows[2])
	}
	// Row 3: to-only
	if rows[3].Start != "00:01:09.000" || rows[3].Translation != "" || rows[3].Revised != "Zebra quartz" {
		t.Errorf("row 3 unexpected: %+v", rows[3])
	}

	// Write Excel with and without ref
	outWithRef := filepath.Join(dir, "with_ref.xlsx")
	if err := NewExcelFormatter(outWithRef).WriteReview(rows, true); err != nil {
		t.Fatalf("WriteReview(hasRef=true) failed: %v", err)
	}
	f, err := excelize.OpenFile(outWithRef)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	hdr, _ := f.GetCellValue("Sheet1", "C1")
	if hdr != "Chinese" {
		t.Errorf("expected C1='Chinese', got %q", hdr)
	}
	wcHdr, _ := f.GetCellValue("Sheet1", "F1")
	if wcHdr != "word change" {
		t.Errorf("expected F1='word change', got %q", wcHdr)
	}
	styleID, err := f.GetCellStyle("Sheet1", "F2")
	if err != nil {
		t.Fatal(err)
	}
	style, err := f.GetStyle(styleID)
	if err != nil {
		t.Fatal(err)
	}
	if style.NumFmt != 2 {
		t.Errorf("expected NumFmt=2 (0.00), got %d", style.NumFmt)
	}

	// Without ref
	resNoRef, err := ReviewCompare(from, to, "", false)
	if err != nil {
		t.Fatalf("ReviewCompare(no ref) failed: %v", err)
	}
	outNoRef := filepath.Join(dir, "no_ref.xlsx")
	if err := NewExcelFormatter(outNoRef).WriteReview(resNoRef.FormatReviewRows(true), resNoRef.HasRef); err != nil {
		t.Fatalf("WriteReview(hasRef=false) failed: %v", err)
	}
	f2, err := excelize.OpenFile(outNoRef)
	if err != nil {
		t.Fatal(err)
	}
	defer f2.Close()
	hdr2, _ := f2.GetCellValue("Sheet1", "C1")
	if hdr2 != "Translation" {
		t.Errorf("expected C1='Translation' without ref, got %q", hdr2)
	}
	wcHdr2, _ := f2.GetCellValue("Sheet1", "E1")
	if wcHdr2 != "word change" {
		t.Errorf("expected E1='word change' without ref, got %q", wcHdr2)
	}
}

func TestWriteDatabaseCSV(t *testing.T) {
	rows := []DatabaseRow{
		{Start1: "00:00:01.000", End1: "00:00:02.000", Text1: "Hello, \"world\"\nline 2", Start2: "00:00:01.000", End2: "00:00:02.000", Text2: "Hi"},
	}
	var buf bytes.Buffer
	if err := WriteDatabaseCSV(&buf, rows); err != nil {
		t.Fatalf("WriteDatabaseCSV failed: %v", err)
	}
	records, err := csv.NewReader(&buf).ReadAll()
	if err != nil {
		t.Fatalf("failed to parse CSV output: %v", err)
	}
	if len(records) != 1 || records[0][2] != "Hello, \"world\"\nline 2" {
		t.Errorf("unexpected CSV records: %q", records)
	}
}
