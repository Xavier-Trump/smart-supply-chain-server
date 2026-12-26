package handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Xavier-Trump/smart-supply-chain-server/pkg/response"
	"github.com/gin-gonic/gin"
)

// 查询和导出共用自然日区间，覆盖当日最后一毫秒
func TestConfigFilterDateRange(t *testing.T) {
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest(http.MethodGet, "/?params%5BbeginTime%5D=2024-02-29&params%5BendTime%5D=2024-02-29", nil)
	filter, ok := parseConfigFilter(c)
	if !ok || filter.BeginTime == nil || filter.EndTime == nil {
		t.Fatal("未解析出有效的日期区间")
	}
	if filter.BeginTime.Format(time.DateTime) != "2024-02-29 00:00:00" || filter.EndTime.Format(time.DateTime) != "2024-03-01 00:00:00" {
		t.Fatal("日期区间边界错误")
	}
}

// 非法参数应在访问数据库前被拒绝
func TestConfigHandlerRejectInvalidInput(t *testing.T) {
	h := NewConfigHandler(nil)
	for _, tc := range []struct {
		name      string
		handler   gin.HandlerFunc
		url, body string
	}{
		{"分页越界", h.List, "/?pageNum=0", ""},
		{"非法结束日期", h.List, "/?params[endTime]=2026-02-29", ""},
		{"日期倒置", h.Export, "/?params[beginTime]=2026-02-01&params[endTime]=2026-01-31", ""},
		{"非法参数类型", h.Add, "/", `{"configName":"名称","configKey":"name","configValue":"value","configType":"X"}`},
		{"编辑缺少键名", h.Edit, "/", `{"configId":1,"configName":"名称","configValue":"value"}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)
			c.Request = httptest.NewRequest(http.MethodPost, tc.url, strings.NewReader(tc.body))
			tc.handler(c)
			var result response.Response
			if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil || w.Code != http.StatusOK || result.Code != response.CodeError {
				t.Fatalf("非法参数响应错误: %v", err)
			}
		})
	}
}
