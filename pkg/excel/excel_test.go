package excel

import (
	"bytes"
	"reflect"
	"testing"

	"github.com/xuri/excelize/v2"
)

func TestExportExcel_Basic(t *testing.T) {
	headers := []string{"姓名", "年龄"}
	rows := [][]string{
		{"张三", "25"},
		{"李四", "30"},
	}
	data, err := ExportExcel(headers, rows, "用户数据")
	if err != nil {
		t.Fatalf("ExportExcel failed: %v", err)
	}
	if len(data) == 0 {
		t.Fatal("expected non-empty Excel data")
	}
	// 验证是有效的 xlsx 文件（xlsx 是 ZIP 格式，前 2 字节为 PK）
	if len(data) < 2 || data[0] != 'P' || data[1] != 'K' {
		t.Error("output does not look like a valid xlsx (ZIP) file")
	}
}

func TestExportExcel_EmptyRows(t *testing.T) {
	headers := []string{"姓名", "年龄"}
	data, err := ExportExcel(headers, [][]string{}, "空数据")
	if err != nil {
		t.Fatalf("ExportExcel with empty rows failed: %v", err)
	}
	if len(data) == 0 {
		t.Fatal("expected non-empty Excel data (should at least have headers)")
	}
}

func TestExportExcel_EmptyHeaders(t *testing.T) {
	data, err := ExportExcel([]string{}, [][]string{}, "空表头")
	if err != nil {
		t.Fatalf("ExportExcel with empty headers failed: %v", err)
	}
	if len(data) == 0 {
		t.Fatal("expected non-empty Excel data")
	}
}

func TestImportExcel_Basic(t *testing.T) {
	// 先导出一个 Excel，再导入它
	headers := []string{"姓名", "年龄"}
	rows := [][]string{
		{"张三", "25"},
		{"李四", "30"},
	}
	data, err := ExportExcel(headers, rows, "用户数据")
	if err != nil {
		t.Fatalf("ExportExcel failed: %v", err)
	}

	importedRows, err := ImportExcel(data)
	if err != nil {
		t.Fatalf("ImportExcel failed: %v", err)
	}
	if len(importedRows) != len(rows) {
		t.Errorf("expected %d data rows, got %d", len(rows), len(importedRows))
	}
	for i, row := range importedRows {
		for j, cell := range row {
			if cell != rows[i][j] {
				t.Errorf("row %d col %d: expected %q, got %q", i, j, rows[i][j], cell)
			}
		}
	}
}

func TestImportExcel_OnlyHeaders(t *testing.T) {
	headers := []string{"姓名", "年龄"}
	data, err := ExportExcel(headers, [][]string{}, "仅表头")
	if err != nil {
		t.Fatalf("ExportExcel failed: %v", err)
	}

	importedRows, err := ImportExcel(data)
	if err != nil {
		t.Fatalf("ImportExcel failed: %v", err)
	}
	if len(importedRows) != 0 {
		t.Errorf("expected 0 data rows (only headers), got %d", len(importedRows))
	}
}

func TestImportExcel_InvalidData(t *testing.T) {
	_, err := ImportExcel([]byte("not a valid xlsx file"))
	if err == nil {
		t.Fatal("expected error for invalid Excel data")
	}
}

func TestRoundTrip_EmptySheet(t *testing.T) {
	data, err := ExportExcel([]string{}, [][]string{}, "空白")
	if err != nil {
		t.Fatalf("ExportExcel failed: %v", err)
	}
	importedRows, err := ImportExcel(data)
	if err != nil {
		t.Fatalf("ImportExcel failed: %v", err)
	}
	if len(importedRows) != 0 {
		t.Errorf("expected 0 rows, got %d", len(importedRows))
	}
}

func TestImportExcel_EmptyData(t *testing.T) {
	rows, err := ImportExcel([]byte{})
	if err == nil {
		t.Error("expected error for empty data")
	}
	if rows != nil {
		t.Error("expected nil rows for error case")
	}
}

func TestExportExcel_SheetDimension(t *testing.T) {
	cases := []struct {
		name          string
		headers       []string
		rows          [][]string
		sheetName     string
		wantDimension string
		wantRows      [][]string
	}{
		{
			name:          "空工作表",
			headers:       []string{},
			rows:          [][]string{},
			sheetName:     "空白",
			wantDimension: "A1",
			wantRows:      [][]string{},
		},
		{
			name:          "仅表头",
			headers:       []string{"编号", "名称"},
			rows:          [][]string{},
			sheetName:     "仅表头",
			wantDimension: "A1:B1",
			wantRows:      [][]string{{"编号", "名称"}},
		},
		{
			name:          "数据行更宽",
			headers:       []string{"编号"},
			rows:          [][]string{{"1", "流程表达式", "正常"}, {"2"}},
			sheetName:     "变宽行",
			wantDimension: "A1:C3",
			wantRows:      [][]string{{"编号"}, {"1", "流程表达式", "正常"}, {"2"}},
		},
		{
			name:          "表头更宽",
			headers:       []string{"编号", "名称", "状态"},
			rows:          [][]string{{"1", "甲"}},
			sheetName:     "宽表头",
			wantDimension: "A1:C2",
			wantRows:      [][]string{{"编号", "名称", "状态"}, {"1", "甲"}},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			data, err := ExportExcel(tc.headers, tc.rows, tc.sheetName)
			if err != nil {
				t.Fatalf("ExportExcel failed: %v", err)
			}
			f, err := excelize.OpenReader(bytes.NewReader(data))
			if err != nil {
				t.Fatalf("OpenReader failed: %v", err)
			}
			defer func() {
				if err := f.Close(); err != nil {
					t.Errorf("Close failed: %v", err)
				}
			}()

			dimension, err := f.GetSheetDimension(tc.sheetName)
			if err != nil {
				t.Fatalf("GetSheetDimension failed: %v", err)
			}
			if dimension != tc.wantDimension {
				t.Errorf("dimension = %q, want %q", dimension, tc.wantDimension)
			}

			rows, err := f.GetRows(tc.sheetName)
			if err != nil {
				t.Fatalf("GetRows failed: %v", err)
			}
			if !reflect.DeepEqual(rows, tc.wantRows) {
				t.Errorf("rows = %#v, want %#v", rows, tc.wantRows)
			}
		})
	}
}
