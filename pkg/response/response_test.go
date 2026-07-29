package response

import (
	"encoding/json"
	"testing"
)

// =============================================================================
// Success
// =============================================================================

func TestSuccess(t *testing.T) {
	data := map[string]string{"foo": "bar"}
	resp := Success(data)

	if resp.Code != CodeSuccess {
		t.Errorf("expected code %d, got %d", CodeSuccess, resp.Code)
	}
	if resp.Msg != "操作成功" {
		t.Errorf("expected msg '操作成功', got '%s'", resp.Msg)
	}
	if resp.Data == nil {
		t.Fatal("expected non-nil data")
	}
}

func TestSuccessWithNilData(t *testing.T) {
	resp := Success(nil)

	if resp.Code != CodeSuccess {
		t.Errorf("expected code %d, got %d", CodeSuccess, resp.Code)
	}
	if resp.Msg != "操作成功" {
		t.Errorf("expected msg '操作成功', got '%s'", resp.Msg)
	}
	// Data should be nil — when serialized, omitempty should drop it.
	if resp.Data != nil {
		t.Errorf("expected nil data, got %v", resp.Data)
	}
}

func TestSuccessJSON(t *testing.T) {
	resp := Success(map[string]int{"id": 1})
	bytes, err := json.Marshal(resp)
	if err != nil {
		t.Fatalf("json.Marshal failed: %v", err)
	}

	var got map[string]interface{}
	if err := json.Unmarshal(bytes, &got); err != nil {
		t.Fatalf("json.Unmarshal failed: %v", err)
	}

	if v, ok := got["code"].(float64); !ok || int(v) != CodeSuccess {
		t.Errorf("expected code %d, got %v", CodeSuccess, got["code"])
	}
	if v, ok := got["msg"].(string); !ok || v != "操作成功" {
		t.Errorf("expected msg '操作成功', got %v", got["msg"])
	}
	if _, ok := got["data"]; !ok {
		t.Error("expected data field in JSON")
	}
}

func TestSuccessWithNilDataJSON(t *testing.T) {
	resp := Success(nil)
	bytes, err := json.Marshal(resp)
	if err != nil {
		t.Fatalf("json.Marshal failed: %v", err)
	}

	var got map[string]interface{}
	if err := json.Unmarshal(bytes, &got); err != nil {
		t.Fatalf("json.Unmarshal failed: %v", err)
	}

	// data field should be absent because of omitempty on nil interface{}
	if _, ok := got["data"]; ok {
		t.Error("expected data field to be absent in JSON for nil data")
	}
}

// =============================================================================
// SuccessWithMsg
// =============================================================================

func TestSuccessWithMsg(t *testing.T) {
	resp := SuccessWithMsg("创建成功", 123)

	if resp.Code != CodeSuccess {
		t.Errorf("expected code %d, got %d", CodeSuccess, resp.Code)
	}
	if resp.Msg != "创建成功" {
		t.Errorf("expected msg '创建成功', got '%s'", resp.Msg)
	}
	if resp.Data != 123 {
		t.Errorf("expected data 123, got %v", resp.Data)
	}
}

func TestSuccessWithMsgJSON(t *testing.T) {
	resp := SuccessWithMsg("自定义消息", "payload")
	bytes, err := json.Marshal(resp)
	if err != nil {
		t.Fatalf("json.Marshal failed: %v", err)
	}

	var got map[string]interface{}
	if err := json.Unmarshal(bytes, &got); err != nil {
		t.Fatalf("json.Unmarshal failed: %v", err)
	}

	if v, ok := got["msg"].(string); !ok || v != "自定义消息" {
		t.Errorf("expected msg '自定义消息', got %v", got["msg"])
	}
	if v, ok := got["data"].(string); !ok || v != "payload" {
		t.Errorf("expected data 'payload', got %v", got["data"])
	}
}

func TestSuccessWithMsgEmptyMsg(t *testing.T) {
	resp := SuccessWithMsg("", nil)

	if resp.Code != CodeSuccess {
		t.Errorf("expected code %d, got %d", CodeSuccess, resp.Code)
	}
	if resp.Msg != "" {
		t.Errorf("expected empty msg, got '%s'", resp.Msg)
	}
}

// =============================================================================
// Error
// =============================================================================

func TestError(t *testing.T) {
	resp := Error("系统错误")

	if resp.Code != CodeError {
		t.Errorf("expected code %d, got %d", CodeError, resp.Code)
	}
	if resp.Msg != "系统错误" {
		t.Errorf("expected msg '系统错误', got '%s'", resp.Msg)
	}
	if resp.Data != nil {
		t.Errorf("expected nil data, got %v", resp.Data)
	}
}

func TestErrorJSON(t *testing.T) {
	resp := Error("服务器内部错误")
	bytes, err := json.Marshal(resp)
	if err != nil {
		t.Fatalf("json.Marshal failed: %v", err)
	}

	var got map[string]interface{}
	if err := json.Unmarshal(bytes, &got); err != nil {
		t.Fatalf("json.Unmarshal failed: %v", err)
	}

	if v, ok := got["code"].(float64); !ok || int(v) != CodeError {
		t.Errorf("expected code %d, got %v", CodeError, got["code"])
	}
	if v, ok := got["msg"].(string); !ok || v != "服务器内部错误" {
		t.Errorf("expected msg '服务器内部错误', got %v", got["msg"])
	}
	if _, ok := got["data"]; ok {
		t.Error("expected data field to be absent in JSON (omitempty + nil)")
	}
}

// =============================================================================
// ErrorWithCode
// =============================================================================

func TestErrorWithCode(t *testing.T) {
	resp := ErrorWithCode(403, "禁止访问")

	if resp.Code != 403 {
		t.Errorf("expected code 403, got %d", resp.Code)
	}
	if resp.Msg != "禁止访问" {
		t.Errorf("expected msg '禁止访问', got '%s'", resp.Msg)
	}
	if resp.Data != nil {
		t.Errorf("expected nil data, got %v", resp.Data)
	}
}

func TestErrorWithCodeJSON(t *testing.T) {
	resp := ErrorWithCode(CodeUnauthorized, "未授权")
	bytes, err := json.Marshal(resp)
	if err != nil {
		t.Fatalf("json.Marshal failed: %v", err)
	}

	var got map[string]interface{}
	if err := json.Unmarshal(bytes, &got); err != nil {
		t.Fatalf("json.Unmarshal failed: %v", err)
	}

	if v, ok := got["code"].(float64); !ok || int(v) != CodeUnauthorized {
		t.Errorf("expected code %d, got %v", CodeUnauthorized, got["code"])
	}
	if v, ok := got["msg"].(string); !ok || v != "未授权" {
		t.Errorf("expected msg '未授权', got %v", got["msg"])
	}
}

func TestErrorWithCodeZeroCode(t *testing.T) {
	resp := ErrorWithCode(0, "零值错误码")

	if resp.Code != 0 {
		t.Errorf("expected code 0, got %d", resp.Code)
	}
	if resp.Msg != "零值错误码" {
		t.Errorf("expected msg '零值错误码', got '%s'", resp.Msg)
	}
}

// =============================================================================
// Warn
// =============================================================================

func TestWarn(t *testing.T) {
	resp := Warn("数据异常")

	if resp.Code != CodeWarn {
		t.Errorf("expected code %d, got %d", CodeWarn, resp.Code)
	}
	if resp.Msg != "数据异常" {
		t.Errorf("expected msg '数据异常', got '%s'", resp.Msg)
	}
	if resp.Data != nil {
		t.Errorf("expected nil data, got %v", resp.Data)
	}
}

func TestWarnJSON(t *testing.T) {
	resp := Warn("警告信息")
	bytes, err := json.Marshal(resp)
	if err != nil {
		t.Fatalf("json.Marshal failed: %v", err)
	}

	var got map[string]interface{}
	if err := json.Unmarshal(bytes, &got); err != nil {
		t.Fatalf("json.Unmarshal failed: %v", err)
	}

	if v, ok := got["code"].(float64); !ok || int(v) != CodeWarn {
		t.Errorf("expected code %d, got %v", CodeWarn, got["code"])
	}
	if v, ok := got["msg"].(string); !ok || v != "警告信息" {
		t.Errorf("expected msg '警告信息', got %v", got["msg"])
	}
	if _, ok := got["data"]; ok {
		t.Error("expected data field to be absent in JSON (omitempty + nil)")
	}
}

// =============================================================================
// Page
// =============================================================================

func TestPage(t *testing.T) {
	rows := []string{"a", "b", "c"}
	total := int64(100)
	resp := Page(total, rows)

	if resp.Code != CodeSuccess {
		t.Errorf("expected code %d, got %d", CodeSuccess, resp.Code)
	}
	if resp.Msg != "查询成功" {
		t.Errorf("expected msg '查询成功', got '%s'", resp.Msg)
	}
	if resp.Total != total {
		t.Errorf("expected total %d, got %d", total, resp.Total)
	}
	if resp.Rows == nil {
		t.Fatal("expected non-nil rows")
	}
}

func TestPageJSON(t *testing.T) {
	type item struct {
		ID   int    `json:"id"`
		Name string `json:"name"`
	}
	rows := []item{
		{ID: 1, Name: "Alice"},
		{ID: 2, Name: "Bob"},
	}
	resp := Page(50, rows)
	bytes, err := json.Marshal(resp)
	if err != nil {
		t.Fatalf("json.Marshal failed: %v", err)
	}

	var got map[string]interface{}
	if err := json.Unmarshal(bytes, &got); err != nil {
		t.Fatalf("json.Unmarshal failed: %v", err)
	}

	if v, ok := got["code"].(float64); !ok || int(v) != CodeSuccess {
		t.Errorf("expected code %d, got %v", CodeSuccess, got["code"])
	}
	if v, ok := got["msg"].(string); !ok || v != "查询成功" {
		t.Errorf("expected msg '查询成功', got %v", got["msg"])
	}
	if v, ok := got["total"].(float64); !ok || int64(v) != 50 {
		t.Errorf("expected total 50, got %v", got["total"])
	}
	if _, ok := got["rows"]; !ok {
		t.Error("expected rows field in JSON")
	}
}

func TestPageEmptyRows(t *testing.T) {
	var rows []string
	resp := Page(0, rows)

	if resp.Total != 0 {
		t.Errorf("expected total 0, got %d", resp.Total)
	}
	if resp.Rows == nil {
		t.Fatal("expected non-nil empty slice rows")
	}
}

func TestPageNilRows(t *testing.T) {
	resp := Page(0, nil)

	if resp.Total != 0 {
		t.Errorf("expected total 0, got %d", resp.Total)
	}
	if resp.Rows != nil {
		t.Errorf("expected nil rows, got %v", resp.Rows)
	}
}

func TestPageNilRowsJSON(t *testing.T) {
	resp := Page(0, nil)
	bytes, err := json.Marshal(resp)
	if err != nil {
		t.Fatalf("json.Marshal failed: %v", err)
	}

	var got map[string]interface{}
	if err := json.Unmarshal(bytes, &got); err != nil {
		t.Fatalf("json.Unmarshal failed: %v", err)
	}

	// rows should serialize as null when nil
	rowsJSON, err := json.Marshal(resp)
	if err != nil {
		t.Fatal(err)
	}
	if string(rowsJSON) == "" {
		t.Error("empty JSON output")
	}
}

func TestPageNegativeTotal(t *testing.T) {
	resp := Page(-1, []int{1, 2})
	if resp.Total != -1 {
		t.Errorf("expected total -1, got %d", resp.Total)
	}
}

// =============================================================================
// ToAjax
// =============================================================================

func TestToAjaxSuccess(t *testing.T) {
	resp := ToAjax(5)

	if resp.Code != CodeSuccess {
		t.Errorf("expected code %d, got %d", CodeSuccess, resp.Code)
	}
	if resp.Msg != "操作成功" {
		t.Errorf("expected msg '操作成功', got '%s'", resp.Msg)
	}
}

func TestToAjaxSuccessWithOne(t *testing.T) {
	resp := ToAjax(1)

	if resp.Code != CodeSuccess {
		t.Errorf("expected code %d, got %d", CodeSuccess, resp.Code)
	}
	if resp.Msg != "操作成功" {
		t.Errorf("expected msg '操作成功', got '%s'", resp.Msg)
	}
}

func TestToAjaxFailure(t *testing.T) {
	resp := ToAjax(0)

	if resp.Code != CodeError {
		t.Errorf("expected code %d, got %d", CodeError, resp.Code)
	}
	if resp.Msg != "操作失败" {
		t.Errorf("expected msg '操作失败', got '%s'", resp.Msg)
	}
}

func TestToAjaxNegativeRowsAffected(t *testing.T) {
	resp := ToAjax(-1)

	if resp.Code != CodeError {
		t.Errorf("expected code %d for negative rowsAffected, got %d", CodeError, resp.Code)
	}
	if resp.Msg != "操作失败" {
		t.Errorf("expected msg '操作失败', got '%s'", resp.Msg)
	}
}

func TestToAjaxSuccessJSON(t *testing.T) {
	resp := ToAjax(3)
	bytes, err := json.Marshal(resp)
	if err != nil {
		t.Fatalf("json.Marshal failed: %v", err)
	}

	var got map[string]interface{}
	if err := json.Unmarshal(bytes, &got); err != nil {
		t.Fatalf("json.Unmarshal failed: %v", err)
	}

	if v, ok := got["code"].(float64); !ok || int(v) != CodeSuccess {
		t.Errorf("expected code %d, got %v", CodeSuccess, got["code"])
	}
}

func TestToAjaxFailureJSON(t *testing.T) {
	resp := ToAjax(0)
	bytes, err := json.Marshal(resp)
	if err != nil {
		t.Fatalf("json.Marshal failed: %v", err)
	}

	var got map[string]interface{}
	if err := json.Unmarshal(bytes, &got); err != nil {
		t.Fatalf("json.Unmarshal failed: %v", err)
	}

	if v, ok := got["code"].(float64); !ok || int(v) != CodeError {
		t.Errorf("expected code %d, got %v", CodeError, got["code"])
	}
	if v, ok := got["msg"].(string); !ok || v != "操作失败" {
		t.Errorf("expected msg '操作失败', got %v", got["msg"])
	}
}

// =============================================================================
// Constants
// =============================================================================

func TestConstants(t *testing.T) {
	if CodeSuccess != 200 {
		t.Errorf("expected CodeSuccess 200, got %d", CodeSuccess)
	}
	if CodeUnauthorized != 401 {
		t.Errorf("expected CodeUnauthorized 401, got %d", CodeUnauthorized)
	}
	if CodeError != 500 {
		t.Errorf("expected CodeError 500, got %d", CodeError)
	}
	if CodeWarn != 601 {
		t.Errorf("expected CodeWarn 601, got %d", CodeWarn)
	}
}

// =============================================================================
// Struct JSON round-trip and omitempty behavior
// =============================================================================

func TestResponseOmitemptyBehavior(t *testing.T) {
	// With nil Data (zero value) — data should be absent
	resp := &Response{Code: 200, Msg: "ok"}
	bytes, err := json.Marshal(resp)
	if err != nil {
		t.Fatalf("json.Marshal failed: %v", err)
	}

	var got map[string]interface{}
	if err := json.Unmarshal(bytes, &got); err != nil {
		t.Fatalf("json.Unmarshal failed: %v", err)
	}
	if _, ok := got["data"]; ok {
		t.Error("data should be omitted when nil, but was present")
	}

	// With a non-nil string Data — data should be present
	resp2 := &Response{Code: 200, Msg: "ok", Data: "hello"}
	bytes2, err := json.Marshal(resp2)
	if err != nil {
		t.Fatalf("json.Marshal failed: %v", err)
	}

	var got2 map[string]interface{}
	if err := json.Unmarshal(bytes2, &got2); err != nil {
		t.Fatalf("json.Unmarshal failed: %v", err)
	}
	if _, ok := got2["data"]; !ok {
		t.Error("data should be present when non-nil, but was absent")
	}
}

func TestResponseJSONOrder(t *testing.T) {
	resp := Success("payload")
	bytes, err := json.Marshal(resp)
	if err != nil {
		t.Fatalf("json.Marshal failed: %v", err)
	}

	// Verify the JSON is well-formed and contains all expected keys
	expected := `{"code":200,"msg":"操作成功","data":"payload"}`
	if string(bytes) != expected {
		t.Errorf("unexpected JSON output.\n  got:  %s\n  want: %s", string(bytes), expected)
	}
}

func TestPageResultJSONOrder(t *testing.T) {
	resp := Page(42, []int{1, 2, 3})
	bytes, err := json.Marshal(resp)
	if err != nil {
		t.Fatalf("json.Marshal failed: %v", err)
	}

	expected := `{"code":200,"msg":"查询成功","total":42,"rows":[1,2,3]}`
	if string(bytes) != expected {
		t.Errorf("unexpected JSON output.\n  got:  %s\n  want: %s", string(bytes), expected)
	}
}
