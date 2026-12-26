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
	"github.com/Xavier-Trump/smart-supply-chain-server/pkg/response"
	"github.com/gin-gonic/gin"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// 通过 Gin 和 GORM 核对请求字段、生成的 SQL 以及事务边界
func newNoticeRouter(t *testing.T) (*gin.Engine, sqlmock.Sqlmock) {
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
	h := NewNoticeHandler(service.NewNoticeService(repository.NewNoticeRepo(orm)))
	router := gin.New()
	routes := router.Group("/system/notice", func(c *gin.Context) { c.Set("loginUser", &model.LoginUser{UserName: "tester"}) })
	routes.GET("/list", h.List)
	routes.GET("/:noticeId", h.GetInfo)
	routes.POST("", h.Add)
	routes.PUT("", h.Edit)
	routes.DELETE("/:noticeIds", h.Remove)
	return router, mock
}

type noticeResult struct {
	Code  int
	Msg   string
	Total int64
	Rows  []model.SysNotice
	Data  model.SysNotice
}

func requestNotice(t *testing.T, router *gin.Engine, method, path, body string, want int) noticeResult {
	t.Helper()
	req := httptest.NewRequest(method, "/system/notice"+path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	var result noticeResult
	if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	if w.Code != http.StatusOK || result.Code != want {
		t.Fatalf("%s %s 返回 %d %s", method, path, w.Code, w.Body.String())
	}
	return result
}

func TestNoticeListAndDetail(t *testing.T) {
	router, mock := newNoticeRouter(t)
	const where = " FROM .sys_notice. WHERE notice_title LIKE .* AND notice_type = .* AND create_by LIKE "
	mock.ExpectQuery("SELECT count.*"+where).WithArgs("%title%", "2", "%user%").WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(11))
	mock.ExpectQuery("SELECT .notice_id.,.notice_title.,.notice_type.,.status.,.create_by.,.create_time."+where+".*ORDER BY notice_id DESC LIMIT .* OFFSET ").
		WithArgs("%title%", "2", "%user%", 10, 10).WillReturnRows(sqlmock.NewRows([]string{"notice_id", "notice_title"}).AddRow(5, "title"))
	list := requestNotice(t, router, "GET", "/list?noticeTitle=title&noticeType=2&createBy=user&pageNum=2", "", response.CodeSuccess)
	if list.Total != 11 || len(list.Rows) != 1 || list.Rows[0].NoticeID != 5 {
		t.Fatalf("分页结果异常 %+v", list)
	}
	mock.ExpectQuery("SELECT .* FROM .sys_notice. WHERE notice_id = ").WithArgs(5, 1).WillReturnRows(sqlmock.NewRows([]string{"notice_id", "notice_content"}).AddRow(5, []byte("第一行\n第二行")))
	detail := requestNotice(t, router, "GET", "/5", "", response.CodeSuccess)
	if detail.Data.NoticeContent != "第一行\n第二行" {
		t.Fatal("未保留正文换行")
	}
}

func TestNoticeCreateAndEdit(t *testing.T) {
	router, mock := newNoticeRouter(t)
	mock.ExpectBegin()
	mock.ExpectExec("INSERT INTO .sys_notice.").WithArgs("公告", "2", "1 < 2", "0", "tester", sqlmock.AnyArg(), "", sqlmock.AnyArg(), nil).WillReturnResult(sqlmock.NewResult(5, 1))
	mock.ExpectCommit()
	requestNotice(t, router, "POST", "", `{"noticeTitle":" 公告 ","noticeType":"2","noticeContent":"1 < 2","createBy":"other"}`, response.CodeSuccess)
	mock.ExpectBegin()
	mock.ExpectQuery("SELECT .notice_id. FROM .sys_notice. WHERE notice_id = .*FOR UPDATE").WithArgs(5, 1).WillReturnRows(sqlmock.NewRows([]string{"notice_id"}).AddRow(5))
	mock.ExpectExec("UPDATE .sys_notice. SET .* WHERE .notice_id. = ").WithArgs("", "通知", "1", "tester", sqlmock.AnyArg(), 5).WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()
	requestNotice(t, router, "PUT", "", `{"noticeId":5,"noticeTitle":"通知","noticeType":"1","noticeContent":"","updateBy":"other"}`, response.CodeSuccess)
}

func TestNoticeDeleteAllOrNothing(t *testing.T) {
	router, mock := newNoticeRouter(t)
	mock.ExpectBegin()
	mock.ExpectExec("DELETE FROM .sys_notice. WHERE notice_id IN").WithArgs(3, 5).WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectRollback()
	result := requestNotice(t, router, "DELETE", "/3,5", "", response.CodeError)
	if result.Msg != service.ErrNoticeNotFound.Error() {
		t.Error(result.Msg)
	}
	mock.ExpectBegin()
	mock.ExpectExec("DELETE FROM .sys_notice. WHERE notice_id IN").WithArgs(3, 5).WillReturnResult(sqlmock.NewResult(0, 2))
	mock.ExpectCommit()
	requestNotice(t, router, "DELETE", "/3,5,3", "", response.CodeSuccess)
}

func TestNoticeInvalidInput(t *testing.T) {
	router, _ := newNoticeRouter(t)
	for _, tc := range []struct{ method, path, body string }{
		{"GET", "/list?pageSize=-1", ""},
		{"GET", "/list?noticeType=3", ""},
		{"GET", "/0", ""},
		{"DELETE", "/2,,4", ""},
		{"DELETE", "/2,-1", ""},
		{"POST", "", `{"noticeTitle":"  ","noticeType":"1"}`},
		{"POST", "", `{"noticeTitle":"` + strings.Repeat("中", 51) + `","noticeType":"1"}`},
		{"POST", "", `{"noticeTitle":"通知","noticeType":"1","noticeContent":"<b>正文</b>"}`},
		{"POST", "", `{"noticeTitle":"通知","noticeType":"1","status":"2"}`},
		{"PUT", "", `{"noticeTitle":"通知","noticeType":"1"}`},
	} {
		result := requestNotice(t, router, tc.method, tc.path, tc.body, response.CodeError)
		if result.Msg == "系统繁忙，请稍后再试" {
			t.Errorf("无效请求应在访问数据库之前被拦截 %+v", tc)
		}
	}
}
