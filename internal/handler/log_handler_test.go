package handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/Xavier-Trump/smart-supply-chain-server/internal/model"
	"github.com/Xavier-Trump/smart-supply-chain-server/internal/repository"
	"github.com/Xavier-Trump/smart-supply-chain-server/internal/service"
	"github.com/Xavier-Trump/smart-supply-chain-server/pkg/excel"
	"github.com/Xavier-Trump/smart-supply-chain-server/pkg/response"
	"github.com/alicebob/miniredis/v2"
	"github.com/gin-gonic/gin"
	goredis "github.com/redis/go-redis/v9"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// newTestLogHandler 用内存 SQL 驱动验证实际处理器、服务和仓库的调用链
func newTestLogHandler(t *testing.T) (*LogHandler, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Error(err)
		}
		db.Close()
	})
	conn, err := gorm.Open(mysql.New(mysql.Config{Conn: db, SkipInitializeWithVersion: true}), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	return NewLogHandler(service.NewLogService(repository.NewLogRepo(conn), nil)), mock
}

func logRequest(method, path string) (*gin.Context, *httptest.ResponseRecorder) {
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(method, path, nil)
	c.Set("loginUser", &model.LoginUser{Permissions: []string{"*:*:*"}})
	return c, w
}

func checkLogCode(t *testing.T, w *httptest.ResponseRecorder, code int) {
	t.Helper()
	var result response.Response
	if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	if w.Code != http.StatusOK || result.Code != code {
		t.Fatalf("响应码不符合预期，HTTP %d，业务码 %d，期望 %d", w.Code, result.Code, code)
	}
}

// TestLogHandlerLoginFilter 确认分页与导出复用时间筛选，结束时间包含最后一秒内的记录
func TestLogHandlerLoginFilter(t *testing.T) {
	h, mock := newTestLogHandler(t)
	query := url.Values{
		"pageNum": {"2"}, "pageSize": {"5"}, "status": {"0"}, "ipaddr": {"127"}, "userName": {"demo"},
		"params[beginTime]": {"2026-05-08 00:00:00"}, "params[endTime]": {"2026-05-08 23:59:59"},
		"orderByColumn": {"userName"}, "isAsc": {"ascending"},
	}
	start := time.Date(2026, 5, 8, 0, 0, 0, 0, time.Local)
	end := start.AddDate(0, 0, 1)
	where := " FROM `sys_logininfor` WHERE ipaddr LIKE ? AND user_name LIKE ? AND status = ? AND login_time >= ? AND login_time < ?"
	ordered := "SELECT *" + where + " ORDER BY `user_name`,`info_id` DESC"
	mock.ExpectQuery(regexp.QuoteMeta("SELECT count(*)"+where)).WithArgs("%127%", "%demo%", "0", start, end).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(6))
	mock.ExpectQuery(regexp.QuoteMeta(ordered+" LIMIT ? OFFSET ?")).WithArgs("%127%", "%demo%", "0", start, end, 5, 5).
		WillReturnRows(sqlmock.NewRows([]string{"info_id", "user_name"}).AddRow(6, "demo"))
	c, w := logRequest(http.MethodGet, "/monitor/logininfor/list?"+query.Encode())
	h.LoginList(c)
	checkLogCode(t, w, 200)
	if !strings.Contains(w.Body.String(), `"total":6`) || !strings.Contains(w.Body.String(), `"infoId":6`) {
		t.Fatal("登录日志列表未返回正确的分页结果")
	}

	mock.ExpectQuery(regexp.QuoteMeta(ordered)+"$").WithArgs("%127%", "%demo%", "0", start, end).
		WillReturnRows(sqlmock.NewRows([]string{"info_id", "user_name", "status"}).AddRow(6, "demo", "0"))
	c, w = logRequest(http.MethodPost, "/monitor/logininfor/export?"+query.Encode())
	h.LoginExport(c)
	rows, err := excel.ImportExcel(w.Body.Bytes())
	if err != nil || len(rows) != 1 || rows[0][1] != "demo" || rows[0][6] != "成功" {
		t.Fatalf("导出文件不符合预期: %v", err)
	}
}

// TestLogHandlerOperDetail 业务类型 0 参与筛选，历史请求和响应中的敏感内容不回传
func TestLogHandlerOperDetail(t *testing.T) {
	h, mock := newTestLogHandler(t)
	mock.ExpectQuery("SELECT count").WithArgs(0).WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))
	mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `sys_oper_log` WHERE business_type = ? ORDER BY `cost_time` DESC,`oper_id` DESC LIMIT ?")).
		WithArgs(0, 10).WillReturnRows(sqlmock.NewRows([]string{"oper_id", "oper_param", "json_result", "error_msg", "oper_url"}).
		AddRow(7, "private", `{"code":500,"data":"private"}`, "private", "/monitor/online/private?key=private"))
	c, w := logRequest(http.MethodGet, "/monitor/operlog/list?businessType=0&orderByColumn=costTime&isAsc=descending")
	h.OperList(c)
	checkLogCode(t, w, 200)
	if strings.Contains(w.Body.String(), "private") || !strings.Contains(w.Body.String(), "500") {
		t.Fatal("操作日志详情应仅保留业务码和脱敏后的摘要")
	}
}

// TestLogHandlerOperListOnly 列表权限不包含读取详情的权限
func TestLogHandlerOperListOnly(t *testing.T) {
	h, mock := newTestLogHandler(t)
	mock.ExpectQuery("SELECT count").WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))
	columns := []string{"oper_id", "title", "business_type", "operator_type", "oper_name", "dept_name", "oper_ip", "oper_location", "status", "oper_time", "cost_time"}
	for i, column := range columns {
		columns[i] = "`sys_oper_log`.`" + column + "`"
	}
	mock.ExpectQuery(regexp.QuoteMeta("SELECT " + strings.Join(columns, ",") + " FROM `sys_oper_log` ORDER BY")).WithArgs(10).
		WillReturnRows(sqlmock.NewRows([]string{"oper_id", "title"}).AddRow(7, "岗位管理"))
	c, w := logRequest(http.MethodGet, "/monitor/operlog/list")
	c.Set("loginUser", &model.LoginUser{Permissions: []string{"monitor:operlog:list"}})
	h.OperList(c)
	checkLogCode(t, w, 200)
}

// TestLogHandlerInvalidInput 拒绝非法排序和越界分页，批量删除时不接受部分有效的编号
func TestLogHandlerInvalidInput(t *testing.T) {
	h, _ := newTestLogHandler(t)
	for _, query := range []string{"orderByColumn=costTime", "isAsc=wrong", "pageSize=0", "pageNum=-1", "status=2", "beginTime=bad", "beginTime=2026-05-02&endTime=2026-05-01"} {
		c, w := logRequest(http.MethodGet, "/monitor/logininfor/list?"+query)
		h.LoginList(c)
		checkLogCode(t, w, 500)
		if strings.Contains(w.Body.String(), "系统繁忙") {
			t.Fatalf("参数 %s 应在执行 SQL 前被拒绝", query)
		}
	}
	for _, raw := range []string{"1,,2", "1,0", "-1", "1,a"} {
		c, w := logRequest(http.MethodDelete, "/monitor/operlog/"+raw)
		c.Params = gin.Params{{Key: "operIds", Value: raw}}
		h.OperRemove(c)
		checkLogCode(t, w, 500)
		if !strings.Contains(w.Body.String(), "operIds") {
			t.Fatal("批量删除参数错误应在执行 SQL 前返回")
		}
	}
}

// TestLogHandlerRemoveAndClean 批量删除按主键范围执行，只有清空接口可以删除全表
func TestLogHandlerRemoveAndClean(t *testing.T) {
	h, mock := newTestLogHandler(t)
	mock.ExpectBegin()
	mock.ExpectExec(regexp.QuoteMeta("DELETE FROM `sys_logininfor` WHERE info_id IN (?,?)")).
		WithArgs(8, 9).WillReturnResult(sqlmock.NewResult(0, 2))
	mock.ExpectCommit()
	c, w := logRequest(http.MethodDelete, "/monitor/logininfor/8,9")
	c.Params = gin.Params{{Key: "infoIds", Value: "8,9"}}
	h.LoginRemove(c)
	checkLogCode(t, w, 200)

	mock.ExpectBegin()
	mock.ExpectExec("DELETE FROM `sys_oper_log` WHERE 1 = 1").WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()
	c, w = logRequest(http.MethodDelete, "/monitor/operlog/clean")
	h.OperClean(c)
	checkLogCode(t, w, 200)
}

// TestLogHandlerUnlock 解锁只清除目标账号的密码重试次数
func TestLogHandlerUnlock(t *testing.T) {
	mr := miniredis.RunT(t)
	client := goredis.NewClient(&goredis.Options{Addr: mr.Addr()})
	t.Cleanup(func() { client.Close() })
	h := NewLogHandler(service.NewLogService(nil, client))
	mr.Set("pwd_err_cnt:demo", "5")
	mr.Set("pwd_err_cnt:other", "3")
	c, w := logRequest(http.MethodGet, "/monitor/logininfor/unlock/demo")
	c.Params = gin.Params{{Key: "userName", Value: "demo"}}
	h.Unlock(c)
	checkLogCode(t, w, 200)
	if mr.Exists("pwd_err_cnt:demo") || !mr.Exists("pwd_err_cnt:other") {
		t.Fatal("解锁影响了错误的账号")
	}
}
