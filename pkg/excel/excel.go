// excel 包封装 Excel 导入导出操作，基于 excelize
package excel

import (
	"bytes"
	"fmt"

	"github.com/xuri/excelize/v2"
)

// ExportExcel 将数据导出为 Excel 文件字节流
// headers: 表头列表（如 ["用户ID", "用户名称", ...]）
// rows: 数据行，每行是一个 []string
// sheetName: 工作表名称
func ExportExcel(headers []string, rows [][]string, sheetName string) ([]byte, error) {
	f := excelize.NewFile()

	// 设置工作表名称
	index, err := f.NewSheet(sheetName)
	if err != nil {
		return nil, fmt.Errorf("创建工作表失败: %w", err)
	}
	f.DeleteSheet("Sheet1")
	f.SetActiveSheet(index)

	// 写入表头
	for colIdx, header := range headers {
		cell, _ := excelize.CoordinatesToCellName(colIdx+1, 1)
		f.SetCellValue(sheetName, cell, header)
	}

	// 写入数据行
	for rowIdx, row := range rows {
		for colIdx, val := range row {
			cell, _ := excelize.CoordinatesToCellName(colIdx+1, rowIdx+2) // 数据从第2行开始
			f.SetCellValue(sheetName, cell, val)
		}
	}

	// 写入缓冲区
	buf, err := f.WriteToBuffer()
	if err != nil {
		return nil, fmt.Errorf("写入Excel缓冲区失败: %w", err)
	}

	return buf.Bytes(), nil
}

// ImportExcel 从 Excel 字节流中读取数据行
// 返回 [][]string，第一行为表头（跳过），后续行为数据
func ImportExcel(data []byte) ([][]string, error) {
	f, err := excelize.OpenReader(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("打开Excel文件失败: %w", err)
	}

	// 获取第一个工作表名称
	sheetName := f.GetSheetName(0)
	if sheetName == "" {
		return nil, fmt.Errorf("未找到工作表")
	}

	// 读取所有行
	rows, err := f.GetRows(sheetName)
	if err != nil {
		return nil, fmt.Errorf("读取工作表数据失败: %w", err)
	}

	// 跳过第一行表头
	if len(rows) <= 1 {
		return [][]string{}, nil
	}

	return rows[1:], nil
}
