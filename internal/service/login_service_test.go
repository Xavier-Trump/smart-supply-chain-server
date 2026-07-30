package service

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/Xavier-Trump/smart-supply-chain-server/internal/config"
	"github.com/Xavier-Trump/smart-supply-chain-server/internal/model"
	"github.com/Xavier-Trump/smart-supply-chain-server/internal/repository"
	"github.com/alicebob/miniredis/v2"
	goredis "github.com/redis/go-redis/v9"
	"golang.org/x/crypto/bcrypt"
)

// fakeUserRepo 是 UserRepoInterface 的 mock 实现，仅实现 LoginService 所需的方法
type fakeUserRepo struct {
	getByUserNameFunc func(userName string) (*model.SysUser, error)
	getByIDFunc            func(userID int64) (*model.SysUser, error)
	listFn                 func(page, pageSize int, filter repository.UserFilter) ([]model.SysUser, int64, error)
	listAllFn              func(filter repository.UserFilter) ([]model.SysUser, error)
	checkUserNameUniqueFn  func(userName string, excludeUserID int64) (*model.SysUser, error)
	checkPhoneUniqueFn     func(phonenumber string, excludeUserID int64) (*model.SysUser, error)
	checkEmailUniqueFn     func(email string, excludeUserID int64) (*model.SysUser, error)
	insertFn               func(user *model.SysUser) error
	updateFn               func(user *model.SysUser) error
	deleteByIDsFn          func(userIDs []int64) error
	resetPasswordFn        func(userID int64, newPassword string) error
	updateStatusFn                  func(userID int64, status string) error
	listAllocatedByRoleFn           func(roleID int64, filter repository.UserFilter) ([]model.SysUser, int64, error)
	listUnallocatedByRoleFn         func(roleID int64, filter repository.UserFilter) ([]model.SysUser, int64, error)
}

func (f *fakeUserRepo) GetByUserName(userName string) (*model.SysUser, error) {
	if f.getByUserNameFunc != nil {
		return f.getByUserNameFunc(userName)
	}
	return nil, fmt.Errorf("not implemented")
}

func (f *fakeUserRepo) GetByID(userID int64) (*model.SysUser, error) {
	if f.getByIDFunc != nil { return f.getByIDFunc(userID) }
	return nil, fmt.Errorf("not implemented")
}
func (f *fakeUserRepo) List(page, pageSize int, filter repository.UserFilter) ([]model.SysUser, int64, error) {
	if f.listFn != nil { return f.listFn(page, pageSize, filter) }
	return nil, 0, nil
}
func (f *fakeUserRepo) ListAll(filter repository.UserFilter) ([]model.SysUser, error) {
	if f.listAllFn != nil { return f.listAllFn(filter) }
	return nil, nil
}
func (f *fakeUserRepo) CheckUserNameUnique(userName string, excludeUserID int64) (*model.SysUser, error) {
	if f.checkUserNameUniqueFn != nil { return f.checkUserNameUniqueFn(userName, excludeUserID) }
	return nil, nil
}
func (f *fakeUserRepo) CheckPhoneUnique(phonenumber string, excludeUserID int64) (*model.SysUser, error) {
	if f.checkPhoneUniqueFn != nil { return f.checkPhoneUniqueFn(phonenumber, excludeUserID) }
	return nil, nil
}
func (f *fakeUserRepo) CheckEmailUnique(email string, excludeUserID int64) (*model.SysUser, error) {
	if f.checkEmailUniqueFn != nil { return f.checkEmailUniqueFn(email, excludeUserID) }
	return nil, nil
}
func (f *fakeUserRepo) Insert(user *model.SysUser) error {
	if f.insertFn != nil { return f.insertFn(user) }
	return nil
}
func (f *fakeUserRepo) Update(user *model.SysUser) error {
	if f.updateFn != nil { return f.updateFn(user) }
	return nil
}
func (f *fakeUserRepo) DeleteByIDs(userIDs []int64) error {
	if f.deleteByIDsFn != nil { return f.deleteByIDsFn(userIDs) }
	return nil
}
func (f *fakeUserRepo) ResetPassword(userID int64, newPassword string) error {
	if f.resetPasswordFn != nil { return f.resetPasswordFn(userID, newPassword) }
	return nil
}
func (f *fakeUserRepo) UpdateStatus(userID int64, status string) error {
	if f.updateStatusFn != nil { return f.updateStatusFn(userID, status) }
	return nil
}

// newTestRedisClient 启动 miniredis 并返回 go-redis client + teardown 函数
func newTestRedisClient(t *testing.T) (*goredis.Client, func()) {
	t.Helper()
	mr, err := miniredis.Run()
	if err != nil {
		t.Fatalf("start miniredis: %v", err)
	}
	client := goredis.NewClient(&goredis.Options{Addr: mr.Addr()})
	cleanup := func() {
		client.Close()
		mr.Close()
	}
	return client, cleanup
}

// bcryptHash 生成 bcrypt 哈希，测试用
func bcryptHash(t *testing.T, password string) string {
	t.Helper()
	h, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.MinCost)
	if err != nil {
		t.Fatalf("bcrypt generate: %v", err)
	}
	return string(h)
}

// resetConfig 在每次测试前把全局 config.Cfg 重置为默认值
func resetConfig() {
	config.Cfg = &config.Config{
		Captcha: config.CaptchaConfig{
			Enabled: false,
		},
		Token: config.TokenConfig{
			Secret:     "test-secret",
			ExpireTime: 30,
		},
		User: config.UserConfig{
			Password: config.UserPasswordConfig{
				MaxRetryCount: 5,
				LockTime:      10,
			},
		},
	}
}

func TestCaptchaValidation_MissingParams(t *testing.T) {
	resetConfig()
	config.Cfg.Captcha.Enabled = true

	bodys := []*model.LoginBody{
		{Username: "admin", Password: "pwd", Code: "", UUID: ""},
		{Username: "admin", Password: "pwd", Code: "", UUID: "uuid-1"},
		{Username: "admin", Password: "pwd", Code: "1234", UUID: ""},
	}

	redisClient, cleanup := newTestRedisClient(t)
	defer cleanup()

	tokenSvc := NewTokenService(redisClient)
	svc := NewLoginService(&fakeUserRepo{}, tokenSvc, redisClient, nil, nil)

	for i, b := range bodys {
		_, err := svc.Login(context.Background(), b, "127.0.0.1")
		if err == nil || err.Error() != "验证码不能为空" {
			t.Errorf("case %d: expected '验证码不能为空', got: %v", i, err)
		}
	}
}

func TestCaptchaValidation_Expired(t *testing.T) {
	resetConfig()
	config.Cfg.Captcha.Enabled = true

	redisClient, cleanup := newTestRedisClient(t)
	defer cleanup()

	tokenSvc := NewTokenService(redisClient)
	svc := NewLoginService(&fakeUserRepo{}, tokenSvc, redisClient, nil, nil)

	body := &model.LoginBody{
		Username: "admin", Password: "pwd", Code: "abcd", UUID: "no-such-key",
	}
	_, err := svc.Login(context.Background(), body, "127.0.0.1")
	if err == nil || err.Error() != "验证码已过期" {
		t.Errorf("expected '验证码已过期', got: %v", err)
	}
}

func TestCaptchaValidation_WrongCode(t *testing.T) {
	resetConfig()
	config.Cfg.Captcha.Enabled = true

	redisClient, cleanup := newTestRedisClient(t)
	defer cleanup()

	// 存入正确验证码
	redisClient.Set(context.Background(), "captcha_codes:uuid-ok", "ABCD", 2*time.Minute)

	tokenSvc := NewTokenService(redisClient)
	svc := NewLoginService(&fakeUserRepo{}, tokenSvc, redisClient, nil, nil)

	body := &model.LoginBody{
		Username: "admin", Password: "pwd", Code: "1234", UUID: "uuid-ok",
	}
	_, err := svc.Login(context.Background(), body, "127.0.0.1")
	if err == nil || err.Error() != "验证码错误" {
		t.Errorf("expected '验证码错误', got: %v", err)
	}
}

func TestCaptchaValidation_CaseInsensitiveMatch(t *testing.T) {
	resetConfig()
	config.Cfg.Captcha.Enabled = true

	redisClient, cleanup := newTestRedisClient(t)
	defer cleanup()

	// 存入大写
	redisClient.Set(context.Background(), "captcha_codes:uuid-case", "ABCD", 2*time.Minute)

	correctPwd := "correct"
	user := &model.SysUser{
		UserID:   10,
		UserName: "zhangsan",
		NickName: "张三",
		Password: bcryptHash(t, correctPwd),
		Status:   "0",
	}
	repo := &fakeUserRepo{
		getByUserNameFunc: func(userName string) (*model.SysUser, error) {
			return user, nil
		},
	}

	tokenSvc := NewTokenService(redisClient)
	svc := NewLoginService(repo, tokenSvc, redisClient, nil, nil)

	// 小写输入应通过验证码
	body := &model.LoginBody{
		Username: "zhangsan", Password: correctPwd, Code: "abcd", UUID: "uuid-case",
	}
	token, err := svc.Login(context.Background(), body, "127.0.0.1")
	if err != nil {
		t.Fatalf("expected success, got: %v", err)
	}
	if token == "" {
		t.Fatal("expected non-empty token")
	}

	// 验证 captcha key 已被删除
	exists, _ := redisClient.Exists(context.Background(), "captcha_codes:uuid-case").Result()
	if exists != 0 {
		t.Errorf("captcha key should be deleted after successful validation")
	}
}

func TestLogin_UserNotFound(t *testing.T) {
	resetConfig()

	redisClient, cleanup := newTestRedisClient(t)
	defer cleanup()

	repo := &fakeUserRepo{
		getByUserNameFunc: func(userName string) (*model.SysUser, error) {
			return nil, fmt.Errorf("record not found")
		},
	}

	tokenSvc := NewTokenService(redisClient)
	svc := NewLoginService(repo, tokenSvc, redisClient, nil, nil)

	body := &model.LoginBody{Username: "ghost", Password: "123456"}
	_, err := svc.Login(context.Background(), body, "127.0.0.1")
	if err == nil || err.Error() != "用户不存在或已删除" {
		t.Errorf("expected '用户不存在或已删除', got: %v", err)
	}
}

func TestLogin_UserDisabled(t *testing.T) {
	resetConfig()

	redisClient, cleanup := newTestRedisClient(t)
	defer cleanup()

	user := &model.SysUser{
		UserID:   10,
		UserName: "zhangsan",
		NickName: "张三",
		Password: bcryptHash(t, "123456"),
		Status:   "1", // 停用
	}
	repo := &fakeUserRepo{
		getByUserNameFunc: func(userName string) (*model.SysUser, error) {
			return user, nil
		},
	}

	tokenSvc := NewTokenService(redisClient)
	svc := NewLoginService(repo, tokenSvc, redisClient, nil, nil)

	body := &model.LoginBody{Username: "zhangsan", Password: "123456"}
	_, err := svc.Login(context.Background(), body, "127.0.0.1")
	if err == nil || err.Error() != "用户已被停用" {
		t.Errorf("expected '用户已被停用', got: %v", err)
	}
}

func TestLogin_WrongPassword(t *testing.T) {
	resetConfig()

	redisClient, cleanup := newTestRedisClient(t)
	defer cleanup()

	user := &model.SysUser{
		UserID:   10,
		UserName: "zhangsan",
		NickName: "张三",
		Password: bcryptHash(t, "correct"),
		Status:   "0",
	}
	repo := &fakeUserRepo{
		getByUserNameFunc: func(userName string) (*model.SysUser, error) {
			return user, nil
		},
	}

	tokenSvc := NewTokenService(redisClient)
	svc := NewLoginService(repo, tokenSvc, redisClient, nil, nil)

	body := &model.LoginBody{Username: "zhangsan", Password: "wrong"}
	_, err := svc.Login(context.Background(), body, "127.0.0.1")
	if err == nil || err.Error() != "密码错误" {
		t.Errorf("expected '密码错误', got: %v", err)
	}
}

func TestLogin_WrongPassword_IncrementsRetryCount(t *testing.T) {
	resetConfig()

	redisClient, cleanup := newTestRedisClient(t)
	defer cleanup()

	user := &model.SysUser{
		UserID:   10,
		UserName: "zhangsan",
		NickName: "张三",
		Password: bcryptHash(t, "correct"),
		Status:   "0",
	}
	repo := &fakeUserRepo{
		getByUserNameFunc: func(userName string) (*model.SysUser, error) {
			return user, nil
		},
	}

	tokenSvc := NewTokenService(redisClient)
	svc := NewLoginService(repo, tokenSvc, redisClient, nil, nil)

	body := &model.LoginBody{Username: "zhangsan", Password: "wrong"}
	svc.Login(context.Background(), body, "127.0.0.1")

	cnt, err := redisClient.Get(context.Background(), "pwd_err_cnt:zhangsan").Int()
	if err != nil {
		t.Fatalf("retry count key not found: %v", err)
	}
	if cnt != 1 {
		t.Errorf("expected retry count 1, got %d", cnt)
	}
}

func TestLogin_PasswordRetryLimitExceeded(t *testing.T) {
	resetConfig()

	redisClient, cleanup := newTestRedisClient(t)
	defer cleanup()

	user := &model.SysUser{
		UserID:   10,
		UserName: "zhangsan",
		NickName: "张三",
		Password: bcryptHash(t, "correct"),
		Status:   "0",
	}
	repo := &fakeUserRepo{
		getByUserNameFunc: func(userName string) (*model.SysUser, error) {
			return user, nil
		},
	}

	tokenSvc := NewTokenService(redisClient)
	svc := NewLoginService(repo, tokenSvc, redisClient, nil, nil)

	// 预先设置已超过限制的计数
	redisClient.Set(context.Background(), "pwd_err_cnt:zhangsan", 5, 10*time.Minute)

	body := &model.LoginBody{Username: "zhangsan", Password: "correct"}
	_, err := svc.Login(context.Background(), body, "127.0.0.1")
	if err == nil || err.Error() == "" {
		t.Fatal("expected retry limit error")
	}
}

func TestLogin_UsernameTooShort(t *testing.T) {
	resetConfig()

	redisClient, cleanup := newTestRedisClient(t)
	defer cleanup()

	tokenSvc := NewTokenService(redisClient)
	svc := NewLoginService(&fakeUserRepo{}, tokenSvc, redisClient, nil, nil)

	body := &model.LoginBody{Username: "a", Password: "12345"}
	_, err := svc.Login(context.Background(), body, "127.0.0.1")
	if err == nil || err.Error() != "用户名必须在2-20个字符之间" {
		t.Errorf("expected '用户名必须在2-20个字符之间', got: %v", err)
	}
}

func TestLogin_UsernameTooLong(t *testing.T) {
	resetConfig()

	redisClient, cleanup := newTestRedisClient(t)
	defer cleanup()

	tokenSvc := NewTokenService(redisClient)
	svc := NewLoginService(&fakeUserRepo{}, tokenSvc, redisClient, nil, nil)

	// 21 个字符
	body := &model.LoginBody{Username: "abcdefghijklmnopqrstu", Password: "12345"}
	_, err := svc.Login(context.Background(), body, "127.0.0.1")
	if err == nil || err.Error() != "用户名必须在2-20个字符之间" {
		t.Errorf("expected '用户名必须在2-20个字符之间', got: %v", err)
	}
}

func TestLogin_PasswordTooShort(t *testing.T) {
	resetConfig()

	redisClient, cleanup := newTestRedisClient(t)
	defer cleanup()

	tokenSvc := NewTokenService(redisClient)
	svc := NewLoginService(&fakeUserRepo{}, tokenSvc, redisClient, nil, nil)

	body := &model.LoginBody{Username: "zhangsan", Password: "1234"}
	_, err := svc.Login(context.Background(), body, "127.0.0.1")
	if err == nil || err.Error() != "密码必须在5-20个字符之间" {
		t.Errorf("expected '密码必须在5-20个字符之间', got: %v", err)
	}
}

func TestLogin_PasswordTooLong(t *testing.T) {
	resetConfig()

	redisClient, cleanup := newTestRedisClient(t)
	defer cleanup()

	tokenSvc := NewTokenService(redisClient)
	svc := NewLoginService(&fakeUserRepo{}, tokenSvc, redisClient, nil, nil)

	// 21 个字符
	body := &model.LoginBody{Username: "zhangsan", Password: "abcdefghijklmnopqrstu"}
	_, err := svc.Login(context.Background(), body, "127.0.0.1")
	if err == nil || err.Error() != "密码必须在5-20个字符之间" {
		t.Errorf("expected '密码必须在5-20个字符之间', got: %v", err)
	}
}

func TestLogin_NormalUser_Success(t *testing.T) {
	resetConfig()

	redisClient, cleanup := newTestRedisClient(t)
	defer cleanup()

	correctPwd := "normal123"
	user := &model.SysUser{
		UserID:   10,
		UserName: "zhangsan",
		NickName: "张三",
		Password: bcryptHash(t, correctPwd),
		Status:   "0",
	}
	repo := &fakeUserRepo{
		getByUserNameFunc: func(userName string) (*model.SysUser, error) {
			return user, nil
		},
	}

	tokenSvc := NewTokenService(redisClient)
	svc := NewLoginService(repo, tokenSvc, redisClient, nil, nil)

	body := &model.LoginBody{Username: "zhangsan", Password: correctPwd}
	token, err := svc.Login(context.Background(), body, "192.168.1.1")
	if err != nil {
		t.Fatalf("expected success, got: %v", err)
	}
	if token == "" {
		t.Fatal("expected non-empty JWT token")
	}
}

func TestLogin_AdminUser_Success(t *testing.T) {
	resetConfig()

	redisClient, cleanup := newTestRedisClient(t)
	defer cleanup()

	correctPwd := "admin123"
	user := &model.SysUser{
		UserID:   1, // admin
		UserName: "admin",
		NickName: "管理员",
		Password: bcryptHash(t, correctPwd),
		Status:   "0",
	}
	repo := &fakeUserRepo{
		getByUserNameFunc: func(userName string) (*model.SysUser, error) {
			return user, nil
		},
	}

	tokenSvc := NewTokenService(redisClient)
	svc := NewLoginService(repo, tokenSvc, redisClient, nil, nil)

	body := &model.LoginBody{Username: "admin", Password: correctPwd}
	token, err := svc.Login(context.Background(), body, "10.0.0.1")
	if err != nil {
		t.Fatalf("expected success, got: %v", err)
	}
	if token == "" {
		t.Fatal("expected non-empty JWT token")
	}

	// admin 登录后获取 token 中的 session，验证 roles 和 permissions
	tokenSvc2 := NewTokenService(redisClient)
	claims, err := tokenSvc2.ParseToken(token)
	if err != nil {
		t.Fatalf("parse token: %v", err)
	}
	loginUser, err := tokenSvc2.GetLoginUser(claims.LoginUserKey)
	if err != nil {
		t.Fatalf("get login user from redis: %v", err)
	}
	if loginUser.Roles[0] != "admin" {
		t.Errorf("expected role 'admin', got %v", loginUser.Roles)
	}
	if loginUser.Permissions[0] != "*:*:*" {
		t.Errorf("expected permission '*:*:*', got %v", loginUser.Permissions)
	}
	if loginUser.IPAddr != "10.0.0.1" {
		t.Errorf("expected IP '10.0.0.1', got %v", loginUser.IPAddr)
	}
}


func (f *fakeUserRepo) ListAllocatedByRole(roleID int64, filter repository.UserFilter) ([]model.SysUser, int64, error) {
	if f.listAllocatedByRoleFn != nil { return f.listAllocatedByRoleFn(roleID, filter) }; return nil, 0, nil
}
func (f *fakeUserRepo) ListUnallocatedByRole(roleID int64, filter repository.UserFilter) ([]model.SysUser, int64, error) {
	if f.listUnallocatedByRoleFn != nil { return f.listUnallocatedByRoleFn(roleID, filter) }; return nil, 0, nil
}
