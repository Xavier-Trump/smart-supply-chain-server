package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Xavier-Trump/smart-supply-chain-server/internal/config"
	"github.com/Xavier-Trump/smart-supply-chain-server/pkg/response"

	"github.com/gin-gonic/gin"
)

// mockCaptchaService 实现 captchaHandler 的服务接口
type mockCaptchaService struct {
	uuid string
	img  string
	err  error
}

func (m *mockCaptchaService) Generate() (string, string, error) {
	return m.uuid, m.img, m.err
}

// parseCaptchaResp 解析验证码接口返回的 JSON
type captchaResp struct {
	Code           int    `json:"code"`
	Msg            string `json:"msg"`
	CaptchaEnabled bool   `json:"captchaEnabled"`
	UUID           string `json:"uuid,omitempty"`
	Img            string `json:"img,omitempty"`
}

func TestCaptchaImage_Disabled(t *testing.T) {
	gin.SetMode(gin.TestMode)

	// 确保配置存在
	if config.Cfg == nil {
		config.Cfg = &config.Config{}
	}
	config.Cfg.Captcha = config.CaptchaConfig{Enabled: false}

	svc := &mockCaptchaService{uuid: "uuid-123", img: "base64img"}
	h := NewCaptchaHandler(svc)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/captchaImage", nil)

	h.CaptchaImage(c)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", w.Code)
	}

	var resp captchaResp
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}

	if resp.Code != response.CodeSuccess {
		t.Errorf("expected code %d, got %d", response.CodeSuccess, resp.Code)
	}
	if resp.CaptchaEnabled != false {
		t.Errorf("expected captchaEnabled=false, got true")
	}
	if resp.Msg != "操作成功" {
		t.Errorf("expected msg '操作成功', got '%s'", resp.Msg)
	}
}

func TestCaptchaImage_Enabled_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)

	if config.Cfg == nil {
		config.Cfg = &config.Config{}
	}
	config.Cfg.Captcha = config.CaptchaConfig{Enabled: true}

	svc := &mockCaptchaService{uuid: "uuid-abc", img: "iVBORbase64img"}
	h := NewCaptchaHandler(svc)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/captchaImage", nil)

	h.CaptchaImage(c)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", w.Code)
	}

	var resp captchaResp
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}

	if resp.Code != response.CodeSuccess {
		t.Errorf("expected code %d, got %d", response.CodeSuccess, resp.Code)
	}
	if resp.CaptchaEnabled != true {
		t.Errorf("expected captchaEnabled=true, got false")
	}
	if resp.UUID != "uuid-abc" {
		t.Errorf("expected uuid 'uuid-abc', got '%s'", resp.UUID)
	}
	if resp.Img != "iVBORbase64img" {
		t.Errorf("expected img 'iVBORbase64img', got '%s'", resp.Img)
	}
}

func TestCaptchaImage_Enabled_GenerateError(t *testing.T) {
	gin.SetMode(gin.TestMode)

	if config.Cfg == nil {
		config.Cfg = &config.Config{}
	}
	config.Cfg.Captcha = config.CaptchaConfig{Enabled: true}

	svc := &mockCaptchaService{err: errors.New("验证码生成失败")}
	h := NewCaptchaHandler(svc)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/captchaImage", nil)

	h.CaptchaImage(c)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", w.Code)
	}

	var resp captchaResp
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}

	if resp.Code != response.CodeError {
		t.Errorf("expected code %d, got %d", response.CodeError, resp.Code)
	}
	if resp.Msg != "验证码生成失败" {
		t.Errorf("expected msg '验证码生成失败', got '%s'", resp.Msg)
	}
}
