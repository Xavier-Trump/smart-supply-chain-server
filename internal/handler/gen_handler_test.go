package handler

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/Xavier-Trump/smart-supply-chain-server/internal/generator"
	"github.com/Xavier-Trump/smart-supply-chain-server/internal/repository"
	"github.com/Xavier-Trump/smart-supply-chain-server/internal/service"
	"github.com/Xavier-Trump/smart-supply-chain-server/pkg/response"
	"github.com/gin-gonic/gin"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

const genHTTPColumnsQuery = `(?s)SELECT .* FROM information_schema\.columns AS c.*BASE TABLE.*ORDER BY c\.TABLE_NAME, c\.ORDINAL_POSITION`

func genHTTPColumnRows() *sqlmock.Rows {
	return sqlmock.NewRows([]string{
		"table_name", "table_comment", "column_name", "column_comment",
		"data_type", "column_type", "is_nullable", "column_key", "extra",
	}).AddRow(
		"biz_order", "订单", "order_id", "订单编号", "bigint", "bigint unsigned", "NO", "PRI", "auto_increment",
	).AddRow(
		"biz_order", "订单", "order_code", "订单号", "varchar", "varchar(64)", "NO", "", "",
	).AddRow(
		"biz_order", "订单", "amount", "订单金额", "decimal", "decimal(12,2)", "YES", "", "",
	).AddRow(
		"biz_order", "订单", "created_at", "创建时间", "timestamp", "timestamp", "NO", "", "",
	)
}

func genHTTPInput() generator.Spec {
	return generator.Spec{
		TableName:  "biz_order",
		ModuleName: "order",
		ClassName:  "BizOrder",
		Title:      "订单管理",
		Columns: []generator.Column{
			{ColumnName: "order_id", GoName: "OrderId", JSONName: "orderId", GoType: "uint64", Label: "编号", PrimaryKey: true, InList: true},
			{ColumnName: "order_code", GoName: "OrderCode", JSONName: "orderCode", GoType: "string", Label: "订单编码", Editable: true, InList: true},
			{ColumnName: "amount", GoName: "Amount", JSONName: "amount", GoType: "string", Label: "订单金额", Nullable: true, Editable: true, InList: true},
			{ColumnName: "created_at", GoName: "CreatedAt", JSONName: "createdAt", GoType: "time.Time", Label: "创建时间", InList: true},
		},
	}
}

func newGenHTTPRouter(t *testing.T) (*gin.Engine, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("创建 sqlmock 失败: %v", err)
	}
	t.Cleanup(func() {
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("sqlmock 期望未全部命中: %v", err)
		}
		_ = db.Close()
	})
	orm, err := gorm.Open(
		mysql.New(mysql.Config{Conn: db, SkipInitializeWithVersion: true}),
		&gorm.Config{Logger: logger.Default.LogMode(logger.Silent)},
	)
	if err != nil {
		t.Fatalf("初始化 GORM 失败: %v", err)
	}
	genHandler := NewGenHandler(service.NewGenService(repository.NewGenRepo(orm)))
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.POST("/tool/gen/preview", genHandler.Preview)
	router.POST("/tool/gen/download", genHandler.Download)
	return router, mock
}

func TestGenHandlerPreviewAndDownloadZipConsistency(t *testing.T) {
	router, mock := newGenHTTPRouter(t)
	mock.ExpectQuery(genHTTPColumnsQuery).WillReturnRows(genHTTPColumnRows())
	body, err := json.Marshal(genHTTPInput())
	if err != nil {
		t.Fatalf("编码生成配置失败: %v", err)
	}

	preview := httptest.NewRecorder()
	previewRequest := httptest.NewRequest(http.MethodPost, "/tool/gen/preview", bytes.NewReader(body))
	previewRequest.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(preview, previewRequest)
	if preview.Code != http.StatusOK || !strings.HasPrefix(preview.Header().Get("Content-Type"), "application/json") {
		t.Fatalf("预览响应异常: HTTP=%d Content-Type=%q body=%s", preview.Code, preview.Header().Get("Content-Type"), preview.Body.String())
	}
	var previewEnvelope response.Response
	if err := json.Unmarshal(preview.Body.Bytes(), &previewEnvelope); err != nil {
		t.Fatalf("预览响应不是有效 JSON: %v", err)
	}
	if previewEnvelope.Code != response.CodeSuccess {
		t.Fatalf("预览业务码=%d，消息=%q", previewEnvelope.Code, previewEnvelope.Msg)
	}
	previewData, err := json.Marshal(previewEnvelope.Data)
	if err != nil {
		t.Fatalf("重新编码预览数据失败: %v", err)
	}
	var previewFiles []generator.File
	if err := json.Unmarshal(previewData, &previewFiles); err != nil {
		t.Fatalf("预览文件列表格式错误: %v", err)
	}
	previewByPath := make(map[string]string, len(previewFiles))
	for _, file := range previewFiles {
		if _, exists := previewByPath[file.Path]; exists {
			t.Fatalf("预览返回重复路径 %q", file.Path)
		}
		if strings.TrimSpace(file.Content) == "" {
			t.Fatalf("预览文件 %q 内容为空", file.Path)
		}
		previewByPath[file.Path] = file.Content
	}
	if len(previewByPath) != 5 {
		t.Fatalf("预览文件数量=%d，期望 5", len(previewByPath))
	}

	mock.ExpectQuery(genHTTPColumnsQuery).WillReturnRows(genHTTPColumnRows())
	download := httptest.NewRecorder()
	downloadRequest := httptest.NewRequest(http.MethodPost, "/tool/gen/download", bytes.NewReader(body))
	downloadRequest.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(download, downloadRequest)
	if download.Code != http.StatusOK || download.Header().Get("Content-Type") != "application/zip" {
		t.Fatalf("下载响应异常: HTTP=%d Content-Type=%q", download.Code, download.Header().Get("Content-Type"))
	}
	if got := download.Header().Get("Content-Disposition"); got != "attachment; filename=order.zip" {
		t.Fatalf("下载文件名响应头=%q", got)
	}

	archive, err := zip.NewReader(bytes.NewReader(download.Body.Bytes()), int64(download.Body.Len()))
	if err != nil {
		t.Fatalf("下载响应不是有效 ZIP: %v", err)
	}
	downloadedByPath := make(map[string]string, len(archive.File))
	for _, entry := range archive.File {
		if _, exists := downloadedByPath[entry.Name]; exists {
			t.Fatalf("ZIP 包含重复路径 %q", entry.Name)
		}
		reader, err := entry.Open()
		if err != nil {
			t.Fatalf("打开 ZIP 条目 %q 失败: %v", entry.Name, err)
		}
		content, readErr := io.ReadAll(reader)
		closeErr := reader.Close()
		if readErr != nil {
			t.Fatalf("读取 ZIP 条目 %q 失败: %v", entry.Name, readErr)
		}
		if closeErr != nil {
			t.Fatalf("关闭 ZIP 条目 %q 失败: %v", entry.Name, closeErr)
		}
		downloadedByPath[entry.Name] = string(content)
	}
	if !reflect.DeepEqual(downloadedByPath, previewByPath) {
		t.Fatalf("ZIP 文件与预览不一致\n预览路径: %v\nZIP 路径: %v", mapKeys(previewByPath), mapKeys(downloadedByPath))
	}
}

func mapKeys(files map[string]string) []string {
	keys := make([]string, 0, len(files))
	for path := range files {
		keys = append(keys, path)
	}
	return keys
}
