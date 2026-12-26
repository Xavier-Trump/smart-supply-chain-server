package handler

import (
	"context"
	"encoding/json"
	"math"
	"net/http"
	"net/http/httptest"
	"runtime"
	"strings"
	"testing"

	"github.com/Xavier-Trump/smart-supply-chain-server/internal/model"
	"github.com/Xavier-Trump/smart-supply-chain-server/internal/service"
	"github.com/Xavier-Trump/smart-supply-chain-server/pkg/response"
	"github.com/gin-gonic/gin"
)

// assertServerJSONFields 校验 JSON 对象只包含约定的字段，避免前端依赖缺失或拼写错误
func assertServerJSONFields(t *testing.T, fields map[string]json.RawMessage, expected ...string) {
	t.Helper()
	if len(fields) != len(expected) {
		t.Fatalf("JSON 字段数量 = %d，期望 %d，实际字段：%v", len(fields), len(expected), fields)
	}
	for _, name := range expected {
		if _, ok := fields[name]; !ok {
			t.Fatalf("JSON 缺少字段 %q，实际字段：%v", name, fields)
		}
	}
}

// requestServerInfo 通过真实路由执行监控请求，不依赖外部服务或数据库
func requestServerInfo(t *testing.T, ctx context.Context) *httptest.ResponseRecorder {
	t.Helper()
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.GET("/monitor/server", NewServerHandler(service.NewServerService()).GetInfo)
	req := httptest.NewRequest(http.MethodGet, "/monitor/server", nil)
	if ctx != nil {
		req = req.WithContext(ctx)
	}
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, req)
	return recorder
}

func validPercent(value float64) bool {
	return !math.IsNaN(value) && value >= 0 && value <= 100
}

// TestServerHandlerGetInfo 验证监控接口的 JSON 字段完整且数值均处于有效范围
func TestServerHandlerGetInfo(t *testing.T) {
	recorder := requestServerInfo(t, nil)
	if recorder.Code != http.StatusOK {
		t.Fatalf("HTTP 状态码 = %d，期望 200", recorder.Code)
	}

	var envelope map[string]json.RawMessage
	if err := json.Unmarshal(recorder.Body.Bytes(), &envelope); err != nil {
		t.Fatalf("响应不是有效 JSON：%v", err)
	}
	assertServerJSONFields(t, envelope, "code", "msg", "data")

	var code int
	var msg string
	if err := json.Unmarshal(envelope["code"], &code); err != nil || code != response.CodeSuccess {
		t.Fatalf("业务码 = %d，解析错误 = %v，期望 200", code, err)
	}
	if err := json.Unmarshal(envelope["msg"], &msg); err != nil || msg != "操作成功" {
		t.Fatalf("响应消息 = %q，解析错误 = %v，期望操作成功", msg, err)
	}

	var data map[string]json.RawMessage
	if err := json.Unmarshal(envelope["data"], &data); err != nil {
		t.Fatalf("data 不是有效 JSON 对象：%v", err)
	}
	assertServerJSONFields(t, data, "cpu", "memory", "disks", "runtime")

	var cpu, memory, runtimeInfo map[string]json.RawMessage
	var disks []map[string]json.RawMessage
	if err := json.Unmarshal(data["cpu"], &cpu); err != nil {
		t.Fatalf("cpu 字段解析失败：%v", err)
	}
	if err := json.Unmarshal(data["memory"], &memory); err != nil {
		t.Fatalf("memory 字段解析失败：%v", err)
	}
	if err := json.Unmarshal(data["runtime"], &runtimeInfo); err != nil {
		t.Fatalf("runtime 字段解析失败：%v", err)
	}
	if err := json.Unmarshal(data["disks"], &disks); err != nil {
		t.Fatalf("disks 字段解析失败：%v", err)
	}
	assertServerJSONFields(t, cpu, "cores", "usage")
	assertServerJSONFields(t, memory, "total", "used", "usage")
	assertServerJSONFields(t, runtimeInfo, "version", "os", "arch", "goroutines", "heapAlloc", "uptime")
	if len(disks) == 0 {
		t.Fatal("至少应返回一个可读取的磁盘分区")
	}
	for _, disk := range disks {
		assertServerJSONFields(t, disk, "path", "fsType", "total", "used", "usage")
	}

	var info model.ServerInfo
	if err := json.Unmarshal(envelope["data"], &info); err != nil {
		t.Fatalf("监控快照解析失败：%v", err)
	}
	if info.CPU.Cores <= 0 || info.CPU.Cores != runtime.NumCPU() {
		t.Errorf("CPU 逻辑核心数 = %d，期望运行时值 %d", info.CPU.Cores, runtime.NumCPU())
	}
	if !validPercent(info.CPU.Usage) {
		t.Errorf("CPU 使用率 = %v，期望在 0-100 之间", info.CPU.Usage)
	}
	if info.Memory.Total == 0 || info.Memory.Used > info.Memory.Total || !validPercent(info.Memory.Usage) {
		t.Errorf("内存指标无效：%+v", info.Memory)
	}
	for index, disk := range info.Disks {
		if strings.TrimSpace(disk.Path) == "" || disk.Total == 0 || disk.Used > disk.Total || !validPercent(disk.Usage) {
			t.Errorf("第 %d 个磁盘指标无效：%+v", index, disk)
		}
	}
	if info.Runtime.Version != runtime.Version() || info.Runtime.OS != runtime.GOOS ||
		info.Runtime.Arch != runtime.GOARCH || info.Runtime.Goroutines <= 0 ||
		info.Runtime.Uptime < 0 {
		t.Errorf("运行时指标无效：%+v", info.Runtime)
	}
}

// TestServerHandlerGetInfoCanceled 验证请求取消后统一返回业务错误，不泄露底层错误
func TestServerHandlerGetInfoCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	recorder := requestServerInfo(t, ctx)
	if recorder.Code != http.StatusOK {
		t.Fatalf("HTTP 状态码 = %d，期望 200", recorder.Code)
	}

	var body map[string]json.RawMessage
	if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil {
		t.Fatalf("响应不是有效 JSON：%v", err)
	}
	assertServerJSONFields(t, body, "code", "msg")

	var code int
	var msg string
	if err := json.Unmarshal(body["code"], &code); err != nil || code != response.CodeError {
		t.Fatalf("业务码 = %d，解析错误 = %v，期望 500", code, err)
	}
	if err := json.Unmarshal(body["msg"], &msg); err != nil || msg != "系统繁忙，请稍后再试" {
		t.Fatalf("响应消息 = %q，解析错误 = %v", msg, err)
	}
}
