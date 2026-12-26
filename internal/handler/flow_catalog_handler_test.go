package handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/Xavier-Trump/smart-supply-chain-server/internal/model"
	"github.com/Xavier-Trump/smart-supply-chain-server/internal/repository"
	"github.com/Xavier-Trump/smart-supply-chain-server/internal/service"
	"github.com/Xavier-Trump/smart-supply-chain-server/pkg/excel"
	"github.com/Xavier-Trump/smart-supply-chain-server/pkg/response"
	"github.com/gin-gonic/gin"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// 通过 Gin 和 GORM 核对表达式与监听器的参数校验、SQL 及事务边界
func newFlowCatalogRouter(t *testing.T) (*gin.Engine, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Error(err)
		}
		_ = db.Close()
	})
	orm, err := gorm.Open(mysql.New(mysql.Config{Conn: db, SkipInitializeWithVersion: true}), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	h := NewFlowCatalogHandler(service.NewFlowCatalogService(repository.NewFlowCatalogRepo(orm)))
	router := gin.New()
	routes := router.Group("", func(c *gin.Context) {
		c.Set("loginUser", &model.LoginUser{UserID: 9, UserName: "tester"})
	})
	routes.GET("/system/expression/list", h.ListExpressions)
	routes.GET("/system/expression/:id", h.GetExpression)
	routes.POST("/system/expression", h.AddExpression)
	routes.PUT("/system/expression", h.EditExpression)
	routes.DELETE("/system/expression/:ids", h.RemoveExpressions)
	routes.POST("/system/expression/export", h.ExportExpressions)
	routes.GET("/system/listener/list", h.ListListeners)
	routes.GET("/system/listener/:id", h.GetListener)
	routes.POST("/system/listener", h.AddListener)
	routes.PUT("/system/listener", h.EditListener)
	routes.DELETE("/system/listener/:ids", h.RemoveListeners)
	routes.POST("/system/listener/export", h.ExportListeners)
	return router, mock
}

type catalogResult struct {
	Code  int
	Msg   string
	Total int64
	Rows  json.RawMessage
	Data  json.RawMessage
}

func serveCatalog(router *gin.Engine, method, path, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	return w
}

func requestCatalog(t *testing.T, router *gin.Engine, method, path, body string, want int) catalogResult {
	t.Helper()
	w := serveCatalog(router, method, path, body)
	var result catalogResult
	if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	if w.Code != http.StatusOK || result.Code != want {
		t.Fatalf("%s %s 返回 %d %s", method, path, w.Code, w.Body.String())
	}
	return result
}

func TestFlowCatalogExpressionListAndDetail(t *testing.T) {
	router, mock := newFlowCatalogRouter(t)
	const expressionWhere = " FROM .sys_expression. WHERE name LIKE .* AND expression = .* AND data_type = .* AND status = "
	mock.ExpectQuery("SELECT count.*"+expressionWhere).WithArgs("%days%", "days", "fixed", 0).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(11))
	mock.ExpectQuery("SELECT .*"+expressionWhere+".*ORDER BY id DESC LIMIT .* OFFSET ").
		WithArgs("%days%", "days", "fixed", 0, 10, 10).
		WillReturnRows(sqlmock.NewRows([]string{"id", "name", "expression", "data_type", "status", "remark"}).
			AddRow(5, "天数字段", "${days}", "fixed", 0, "常用"))
	list := requestCatalog(t, router, "GET", "/system/expression/list?name=days&expression=days&dataType=fixed&status=0&pageNum=2&pageSize=10", "", response.CodeSuccess)
	var expressions []model.SysExpression
	if err := json.Unmarshal(list.Rows, &expressions); err != nil {
		t.Fatal(err)
	}
	if list.Total != 11 || len(expressions) != 1 || expressions[0].ID != 5 || expressions[0].Status != 0 {
		t.Fatalf("分页结果异常 %+v", list)
	}

	mock.ExpectQuery("SELECT .* FROM .sys_expression. WHERE id = ").WithArgs(5, 1).
		WillReturnRows(sqlmock.NewRows([]string{"id", "name", "expression", "data_type", "status", "remark"}).
			AddRow(5, "天数字段", "${days}", "fixed", 0, "常用"))
	detail := requestCatalog(t, router, "GET", "/system/expression/5", "", response.CodeSuccess)
	var expression model.SysExpression
	if err := json.Unmarshal(detail.Data, &expression); err != nil {
		t.Fatal(err)
	}
	if expression.DataType != "fixed" || expression.Expression != "${days}" {
		t.Fatalf("详情字段异常 %+v", expression)
	}

	mock.ExpectQuery("SELECT .* FROM .sys_expression. WHERE id = ").WithArgs(404, 1).
		WillReturnRows(sqlmock.NewRows([]string{"id"}))
	missing := requestCatalog(t, router, "GET", "/system/expression/404", "", response.CodeError)
	if missing.Msg != service.ErrExpressionNotFound.Error() {
		t.Fatalf("不存在编号应返回明确提示 %s", missing.Msg)
	}
}

func TestFlowCatalogExpressionCreateAndEdit(t *testing.T) {
	router, mock := newFlowCatalogRouter(t)
	mock.ExpectBegin()
	mock.ExpectExec("INSERT INTO .sys_expression.").
		WithArgs("天数字段", "${days > 3}", "dynamic", 1, "常用", 9, 0, sqlmock.AnyArg(), sqlmock.AnyArg()).
		WillReturnResult(sqlmock.NewResult(5, 1))
	mock.ExpectCommit()
	requestCatalog(t, router, "POST", "/system/expression", `{"name":" 天数字段 ","expression":"${days > 3}","dataType":"dynamic","status":1,"remark":"常用"}`, response.CodeSuccess)

	mock.ExpectBegin()
	mock.ExpectQuery("SELECT .id. FROM .sys_expression. WHERE id = .*FOR UPDATE").WithArgs(7, 1).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(7))
	mock.ExpectExec("UPDATE .sys_expression. SET .*update_time.* WHERE .id. = ").
		WithArgs("dynamic", "${days > 5}", "天数字段", 0, 9, sqlmock.AnyArg(), 7).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()
	requestCatalog(t, router, "PUT", "/system/expression", `{"id":7,"name":" 天数字段 ","expression":"${days > 5}","dataType":"dynamic","status":0}`, response.CodeSuccess)
}

func TestFlowCatalogListenerListDetailAndSave(t *testing.T) {
	router, mock := newFlowCatalogRouter(t)
	const listenerWhere = " FROM .sys_listener. WHERE name LIKE .* AND type = .* AND event_type = .* AND value_type = .* AND value = .* AND status = "
	mock.ExpectQuery("SELECT count.*"+listenerWhere).
		WithArgs("%approve%", "1", "create", "classListener", "com.demo.Listener", 0).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(6))
	mock.ExpectQuery("SELECT .*"+listenerWhere+".*ORDER BY id DESC LIMIT .* OFFSET ").
		WithArgs("%approve%", "1", "create", "classListener", "com.demo.Listener", 0, 5, 5).
		WillReturnRows(sqlmock.NewRows([]string{"id", "name", "type", "event_type", "value_type", "value", "status", "remark"}).
			AddRow(6, "审批监听", "1", "create", "classListener", "com.demo.Listener", 0, "创建时"))
	list := requestCatalog(t, router, "GET", "/system/listener/list?name=approve&type=1&eventType=create&valueType=classListener&value=com.demo.Listener&status=0&pageNum=2&pageSize=5", "", response.CodeSuccess)
	var listeners []model.SysListener
	if err := json.Unmarshal(list.Rows, &listeners); err != nil {
		t.Fatal(err)
	}
	if list.Total != 6 || len(listeners) != 1 || listeners[0].ID != 6 || listeners[0].Status != 0 {
		t.Fatalf("分页结果异常 %+v", list)
	}

	mock.ExpectQuery("SELECT .* FROM .sys_listener. WHERE id = ").WithArgs(6, 1).
		WillReturnRows(sqlmock.NewRows([]string{"id", "name", "type", "event_type", "value_type", "value", "status", "remark"}).
			AddRow(6, "审批监听", "1", "create", "classListener", "com.demo.Listener", 0, "创建时"))
	detail := requestCatalog(t, router, "GET", "/system/listener/6", "", response.CodeSuccess)
	var listener model.SysListener
	if err := json.Unmarshal(detail.Data, &listener); err != nil {
		t.Fatal(err)
	}
	if listener.EventType != "create" || listener.Value != "com.demo.Listener" {
		t.Fatalf("详情字段异常 %+v", listener)
	}

	mock.ExpectBegin()
	mock.ExpectExec("INSERT INTO .sys_listener.").
		WithArgs("任务监听", "1", "assignment", "expressionListener", "${notify()}", 1, "通知", 9, 0, sqlmock.AnyArg(), sqlmock.AnyArg()).
		WillReturnResult(sqlmock.NewResult(7, 1))
	mock.ExpectCommit()
	requestCatalog(t, router, "POST", "/system/listener", `{"name":" 任务监听 ","type":"1","eventType":"assignment","valueType":"expressionListener","value":"${notify()}","status":1,"remark":"通知"}`, response.CodeSuccess)

	mock.ExpectBegin()
	mock.ExpectQuery("SELECT .id. FROM .sys_listener. WHERE id = .*FOR UPDATE").WithArgs(8, 1).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(8))
	mock.ExpectExec("UPDATE .sys_listener. SET .*update_time.* WHERE .id. = ").
		WithArgs("end", "结束监听", 0, "2", 9, "${finish()}", "delegateExpressionListener", sqlmock.AnyArg(), 8).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()
	requestCatalog(t, router, "PUT", "/system/listener", `{"id":8,"name":" 结束监听 ","type":"2","eventType":"end","valueType":"delegateExpressionListener","value":"${finish()}","status":0}`, response.CodeSuccess)
}

func TestFlowCatalogBatchDeleteAllOrNothing(t *testing.T) {
	router, mock := newFlowCatalogRouter(t)
	mock.ExpectBegin()
	mock.ExpectExec("DELETE FROM .sys_expression. WHERE id IN").WithArgs(3, 5).WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectRollback()
	result := requestCatalog(t, router, "DELETE", "/system/expression/3,5,3", "", response.CodeError)
	if result.Msg != service.ErrExpressionNotFound.Error() {
		t.Fatalf("表达式删除失败提示异常 %s", result.Msg)
	}
	mock.ExpectBegin()
	mock.ExpectExec("DELETE FROM .sys_expression. WHERE id IN").WithArgs(3, 5).WillReturnResult(sqlmock.NewResult(0, 2))
	mock.ExpectCommit()
	requestCatalog(t, router, "DELETE", "/system/expression/3,5,3", "", response.CodeSuccess)

	mock.ExpectBegin()
	mock.ExpectExec("DELETE FROM .sys_listener. WHERE id IN").WithArgs(4, 6).WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectRollback()
	result = requestCatalog(t, router, "DELETE", "/system/listener/4,6,4", "", response.CodeError)
	if result.Msg != service.ErrListenerNotFound.Error() {
		t.Fatalf("监听器删除失败提示异常 %s", result.Msg)
	}
	mock.ExpectBegin()
	mock.ExpectExec("DELETE FROM .sys_listener. WHERE id IN").WithArgs(4, 6).WillReturnResult(sqlmock.NewResult(0, 2))
	mock.ExpectCommit()
	requestCatalog(t, router, "DELETE", "/system/listener/4,6,4", "", response.CodeSuccess)
}

func TestFlowCatalogExport(t *testing.T) {
	router, mock := newFlowCatalogRouter(t)
	mock.ExpectQuery("SELECT .* FROM .sys_expression. WHERE name LIKE .* AND data_type = .* AND status = .* ORDER BY id ASC").
		WithArgs("%days%", "fixed", 0).
		WillReturnRows(sqlmock.NewRows([]string{"id", "name", "expression", "data_type", "status", "remark"}).
			AddRow(5, "天数字段", "${days}", "fixed", 0, "常用"))
	w := serveCatalog(router, "POST", "/system/expression/export?name=days&dataType=fixed&status=0", "")
	if w.Code != http.StatusOK || w.Header().Get("Content-Type") != "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet" {
		t.Fatalf("表达式导出响应异常 %d %s", w.Code, w.Header().Get("Content-Type"))
	}
	rows, err := excel.ImportExcel(w.Body.Bytes())
	if err != nil || len(rows) != 1 || rows[0][1] != "天数字段" || rows[0][3] != "系统指定" || rows[0][4] != "正常" {
		t.Fatalf("表达式导出内容异常 %v %v", err, rows)
	}

	mock.ExpectQuery("SELECT .* FROM .sys_listener. WHERE type = .* AND event_type = .* AND status = .* ORDER BY id ASC").
		WithArgs("2", "end", 1).
		WillReturnRows(sqlmock.NewRows([]string{"id", "name", "type", "event_type", "value_type", "value", "status", "remark"}).
			AddRow(8, "结束监听", "2", "end", "delegateExpressionListener", "${finish()}", 1, "执行结束"))
	w = serveCatalog(router, "POST", "/system/listener/export?type=2&eventType=end&status=1", "")
	if w.Code != http.StatusOK || w.Header().Get("Content-Type") != "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet" {
		t.Fatalf("监听器导出响应异常 %d %s", w.Code, w.Header().Get("Content-Type"))
	}
	rows, err = excel.ImportExcel(w.Body.Bytes())
	if err != nil || len(rows) != 1 || rows[0][2] != "执行监听" || rows[0][4] != "代理表达式" || rows[0][6] != "停用" {
		t.Fatalf("监听器导出内容异常 %v %v", err, rows)
	}
}

func TestFlowCatalogInvalidInput(t *testing.T) {
	router, _ := newFlowCatalogRouter(t)
	long := strings.Repeat("中", 256)
	cases := []struct {
		method, path, body, wantMsg string
	}{
		{"GET", "/system/expression/list?pageSize=-1", "", ""},
		{"GET", "/system/expression/list?pageNum=9223372036854775807&pageSize=10", "", ""},
		{"GET", "/system/expression/list?status=2", "", service.ErrFlowCatalogStatus.Error()},
		{"GET", "/system/expression/list?dataType=bad", "", service.ErrExpressionDataType.Error()},
		{"GET", "/system/expression/0", "", service.ErrFlowCatalogInvalidID.Error()},
		{"GET", "/system/expression/abc", "", service.ErrFlowCatalogInvalidID.Error()},
		{"POST", "/system/expression", `{"name":"  ","expression":"x","dataType":"fixed"}`, service.ErrExpressionName.Error()},
		{"POST", "/system/expression", `{"name":"` + strings.Repeat("中", 51) + `","expression":"x","dataType":"fixed"}`, service.ErrExpressionName.Error()},
		{"POST", "/system/expression", `{"name":"x","expression":"x","dataType":"bad"}`, service.ErrExpressionDataType.Error()},
		{"POST", "/system/expression", `{"name":"x","expression":"x","dataType":"fixed","status":2}`, service.ErrFlowCatalogStatus.Error()},
		{"POST", "/system/expression", `{"name":"x","expression":"x","dataType":"fixed","remark":"` + long + `"}`, service.ErrFlowCatalogRemark.Error()},
		{"PUT", "/system/expression", `{"name":"x","expression":"x","dataType":"fixed"}`, service.ErrFlowCatalogInvalidID.Error()},
		{"DELETE", "/system/expression/2,,4", "", ""},
		{"DELETE", "/system/expression/2,-1", "", ""},
		{"POST", "/system/expression/export?dataType=bad", "", service.ErrExpressionDataType.Error()},
		{"POST", "/system/expression/export?status=2", "", service.ErrFlowCatalogStatus.Error()},
		{"GET", "/system/listener/list?pageNum=0", "", ""},
		{"GET", "/system/listener/list?type=3", "", service.ErrListenerType.Error()},
		{"GET", "/system/listener/list?type=1&eventType=start", "", service.ErrListenerEventType.Error()},
		{"GET", "/system/listener/list?type=2&eventType=create", "", service.ErrListenerEventType.Error()},
		{"GET", "/system/listener/list?valueType=bad", "", service.ErrListenerValueType.Error()},
		{"GET", "/system/listener/list?status=2", "", service.ErrFlowCatalogStatus.Error()},
		{"GET", "/system/listener/abc", "", service.ErrFlowCatalogInvalidID.Error()},
		{"POST", "/system/listener", `{"name":"x","type":"1","eventType":"start","valueType":"classListener","value":"x"}`, service.ErrListenerEventType.Error()},
		{"POST", "/system/listener", `{"name":"x","type":"2","eventType":"assignment","valueType":"classListener","value":"x"}`, service.ErrListenerEventType.Error()},
		{"POST", "/system/listener", `{"name":"` + strings.Repeat("中", 129) + `","type":"1","eventType":"create","valueType":"classListener","value":"x"}`, service.ErrListenerName.Error()},
		{"POST", "/system/listener", `{"name":"x","type":"1","eventType":"create","valueType":"bad","value":"x"}`, service.ErrListenerValueType.Error()},
		{"POST", "/system/listener", `{"name":"x","type":"1","eventType":"create","valueType":"classListener","value":"x","status":2}`, service.ErrFlowCatalogStatus.Error()},
		{"PUT", "/system/listener", `{"name":"x","type":"1","eventType":"create","valueType":"classListener","value":"x"}`, service.ErrFlowCatalogInvalidID.Error()},
		{"DELETE", "/system/listener/4,,6", "", ""},
		{"POST", "/system/listener/export?type=1&eventType=end", "", service.ErrListenerEventType.Error()},
	}
	for _, tc := range cases {
		result := requestCatalog(t, router, tc.method, tc.path, tc.body, response.CodeError)
		if result.Msg == "系统繁忙，请稍后再试" {
			t.Errorf("无效请求应在访问数据库前被拦截 %s %s", tc.method, tc.path)
		}
		if tc.wantMsg != "" && result.Msg != tc.wantMsg {
			t.Errorf("%s %s 提示不符，期望 %q，实际 %q", tc.method, tc.path, tc.wantMsg, result.Msg)
		}
	}
}
