package handler_test

import (
	"bytes"
	"database/sql/driver"
	"encoding/json"
	"errors"
	"image"
	"image/jpeg"
	"image/png"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/Xavier-Trump/smart-supply-chain-server/internal/handler"
	"github.com/Xavier-Trump/smart-supply-chain-server/internal/model"
	"github.com/Xavier-Trump/smart-supply-chain-server/internal/repository"
	"github.com/Xavier-Trump/smart-supply-chain-server/internal/service"
	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// newProfileHandler 使用真实服务和仓库，数据库通过 sqlmock 核对用户范围及事务
func newProfileHandler(t *testing.T) (*handler.UserProfileHandler, sqlmock.Sqlmock) {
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
	conn, err := gorm.Open(mysql.New(mysql.Config{Conn: db, SkipInitializeWithVersion: true}), &gorm.Config{Logger: logger.Discard})
	if err != nil {
		t.Fatal(err)
	}
	return handler.NewUserProfileHandler(service.NewProfileService(repository.NewProfileRepo(conn))), mock
}

func profileRequest(t *testing.T, fn gin.HandlerFunc, req *http.Request) map[string]any {
	t.Helper()
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = req
	c.Set("loginUser", &model.LoginUser{UserID: 7})
	fn(c)
	var result map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil || w.Code != http.StatusOK {
		t.Fatal("个人中心未返回标准 JSON 响应")
	}
	return result
}

func TestProfileRead(t *testing.T) {
	h, mock := newProfileHandler(t)
	mock.ExpectQuery("SELECT u.user_id.*FROM sys_user u.*WHERE u.user_id = ").WithArgs(7, 1).
		WillReturnRows(sqlmock.NewRows([]string{"user_id", "user_name", "nick_name", "dept_name", "role_group", "post_group", "password"}).
			AddRow(7, "demo", "测试", "研发部", "管理员", "开发", "不可返回"))
	result := profileRequest(t, h.GetProfile, httptest.NewRequest(http.MethodGet, "/system/user/profile?userId=1", nil))
	data, ok := result["data"].(map[string]any)
	if !ok || data["userId"] != float64(7) || data["nickName"] != "测试" || data["password"] != nil ||
		result["roleGroup"] != "管理员" || result["postGroup"] != "开发" {
		t.Fatal("个人资料字段不符合约定")
	}
	dept, ok := data["dept"].(map[string]any)
	if !ok || dept["deptName"] != "研发部" {
		t.Fatal("部门回显错误")
	}
}

func TestProfileUpdateOnlySelf(t *testing.T) {
	h, mock := newProfileHandler(t)
	mock.ExpectBegin()
	mock.ExpectQuery("SELECT .* WHERE .*phonenumber.*FOR UPDATE").WithArgs("13800000001", "0", 7, 1).
		WillReturnRows(sqlmock.NewRows([]string{"user_id"}))
	mock.ExpectQuery("SELECT .* WHERE .*email.*FOR UPDATE").WithArgs("test@example.org", "0", 7, 1).
		WillReturnRows(sqlmock.NewRows([]string{"user_id"}))
	mock.ExpectQuery("SELECT .*user_id.*WHERE user_id.*FOR UPDATE").WithArgs(7, 1).
		WillReturnRows(sqlmock.NewRows([]string{"user_id"}).AddRow(7))
	mock.ExpectExec("UPDATE .*sys_user.* SET .*email.*nick_name.*phonenumber.*sex.* WHERE .*user_id").
		WithArgs("test@example.org", "本人", "13800000001", "1", sqlmock.AnyArg(), 7).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()
	req := httptest.NewRequest(http.MethodPut, "/system/user/profile", strings.NewReader(`{"userId":1,"status":"1","nickName":"本人","email":"test@example.org","phonenumber":"13800000001","sex":"1"}`))
	if result := profileRequest(t, h.UpdateProfile, req); result["code"] != float64(200) {
		t.Fatal("本人资料保存失败")
	}
}

func TestProfileDuplicatePhone(t *testing.T) {
	h, mock := newProfileHandler(t)
	mock.ExpectBegin()
	mock.ExpectQuery("SELECT .* WHERE .*phonenumber.*FOR UPDATE").WillReturnRows(sqlmock.NewRows([]string{"user_id"}).AddRow(8))
	mock.ExpectRollback()
	req := httptest.NewRequest(http.MethodPut, "/system/user/profile", strings.NewReader(`{"nickName":"本人","email":"test@example.org","phonenumber":"13800000001","sex":"1"}`))
	if result := profileRequest(t, h.UpdateProfile, req); result["msg"] != service.ErrPhoneDuplicate.Error() {
		t.Fatal("手机号冲突未拦截")
	}
}

// profileHash 断言数据库写入的是可校验的新密码摘要
type profileHash string

func (p profileHash) Match(value driver.Value) bool {
	hash, ok := value.(string)
	return ok && bcrypt.CompareHashAndPassword([]byte(hash), []byte(p)) == nil
}

func TestProfilePassword(t *testing.T) {
	oldHash, err := bcrypt.GenerateFromPassword([]byte("old-test"), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name, old, next         string
		verify, change, success bool
	}{
		{"多字节超过登录上限", "old-test", "新密码测试数据", false, false, false},
		{"不足六个字符", "old-test", "密码太短", false, false, false},
		{"旧密码错误", "wrong", "new-test", true, false, false},
		{"新旧密码相同", "old-test", "old-test", true, false, false},
		{"并发改密时原摘要已变化", "old-test", "new-test", true, true, false},
		{"正好二十字节", "old-test", "新密码测试值12", true, true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h, mock := newProfileHandler(t)
			if tc.verify {
				mock.ExpectQuery("SELECT .*password.*WHERE user_id").WithArgs(7, 1).WillReturnRows(sqlmock.NewRows([]string{"password"}).AddRow(string(oldHash)))
			}
			if tc.change {
				var affected int64
				if tc.success {
					affected = 1
				}
				mock.ExpectBegin()
				mock.ExpectExec("UPDATE .*sys_user.* SET .*password.*WHERE user_id.*BINARY password").
					WithArgs(profileHash(tc.next), sqlmock.AnyArg(), 7, string(oldHash)).WillReturnResult(sqlmock.NewResult(0, affected))
				mock.ExpectCommit()
			}
			body, _ := json.Marshal(model.ProfilePasswordBody{OldPassword: tc.old, NewPassword: tc.next})
			req := httptest.NewRequest(http.MethodPut, "/system/user/profile/updatePwd", bytes.NewReader(body))
			result := profileRequest(t, h.UpdatePwd, req)
			if (result["code"] == float64(200)) != tc.success || result["data"] != nil {
				t.Fatal("改密响应与预期不符")
			}
		})
	}
}

func avatarRequest(t *testing.T, data []byte) *http.Request {
	t.Helper()
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	part, err := writer.CreateFormFile("avatarfile", "photo.jpg")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := part.Write(data); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodPost, "/system/user/profile/avatar", &body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	return req
}

func TestProfileAvatar(t *testing.T) {
	t.Chdir(t.TempDir())
	h, mock := newProfileHandler(t)
	var tooWide, valid bytes.Buffer
	if err := png.Encode(&tooWide, image.NewRGBA(image.Rect(0, 0, 2049, 1))); err != nil {
		t.Fatal(err)
	}
	if err := jpeg.Encode(&valid, image.NewRGBA(image.Rect(0, 0, 32, 32)), nil); err != nil {
		t.Fatal(err)
	}
	for _, data := range [][]byte{[]byte("无效图片"), tooWide.Bytes(), make([]byte, service.MaxAvatarSize+1)} {
		if result := profileRequest(t, h.Avatar, avatarRequest(t, data)); result["msg"] != service.ErrProfileAvatar.Error() {
			t.Fatal("非法图片未拦截")
		}
	}
	mock.ExpectBegin()
	mock.ExpectQuery("SELECT .*avatar.*WHERE user_id.*FOR UPDATE").WithArgs(7, 1).WillReturnError(errors.New("写入失败"))
	mock.ExpectRollback()
	if result := profileRequest(t, h.Avatar, avatarRequest(t, valid.Bytes())); result["code"] != float64(500) {
		t.Fatal("头像写入错误未返回")
	}
	if entries, err := os.ReadDir("uploads/avatar"); err != nil || len(entries) != 0 {
		t.Fatal("写入失败后头像未清理")
	}
	mock.ExpectBegin()
	mock.ExpectQuery("SELECT .*avatar.*WHERE user_id.*FOR UPDATE").WithArgs(7, 1).
		WillReturnRows(sqlmock.NewRows([]string{"user_id", "avatar"}).AddRow(7, ""))
	mock.ExpectExec("UPDATE .*sys_user.* SET .*avatar.* WHERE user_id").WithArgs(sqlmock.AnyArg(), sqlmock.AnyArg(), 7).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()
	result := profileRequest(t, h.Avatar, avatarRequest(t, valid.Bytes()))
	path, ok := result["imgUrl"].(string)
	if !ok || !strings.HasPrefix(path, "/profile/avatar/") || !strings.HasSuffix(path, ".png") {
		t.Fatal("上传未返回头像路径")
	}
	router := gin.New()
	router.GET("/profile/avatar/:filename", h.AvatarFile)
	for _, url := range []string{path, "/profile/avatar/../config.yaml", "/profile/avatar/photo.jpg", "/profile/avatar/missing.png"} {
		w := httptest.NewRecorder()
		router.ServeHTTP(w, httptest.NewRequest(http.MethodGet, url, nil))
		if url == path {
			if _, err := png.Decode(w.Body); err != nil || w.Header().Get("Content-Type") != "image/png" {
				t.Fatal("图片未正确转码")
			}
		} else if w.Code != http.StatusNotFound {
			t.Fatal("非法文件名未拦截")
		}
	}
}
