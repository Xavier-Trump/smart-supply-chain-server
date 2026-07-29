package excel

import (
	"testing"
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
