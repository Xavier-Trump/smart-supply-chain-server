// handler 包定义 HTTP 请求处理器
package handler

import (
	"net/http"

	"github.com/Xavier-Trump/smart-supply-chain-server/internal/config"
	"github.com/Xavier-Trump/smart-supply-chain-server/pkg/response"

	"github.com/gin-gonic/gin"
)

// CaptchaService 验证码服务接口（方便测试时 mock）
type CaptchaService interface {
	Generate() (string, string, error)
}

// CaptchaHandler 验证码请求处理器
type CaptchaHandler struct {
	captchaService CaptchaService
}

// NewCaptchaHandler 创建验证码处理器
func NewCaptchaHandler(svc CaptchaService) *CaptchaHandler {
	return &CaptchaHandler{captchaService: svc}
}

// CaptchaImage 生成并返回验证码图片
// @Summary 获取验证码
// @Description 生成数学验证码图片并返回 uuid 与 base64 图片，登录时需携带 code 与 uuid；captchaEnabled=false 时验证码关闭
// @Tags 认证
// @Produce json
// @Success 200 {object} response.Response "操作成功，data 包含 uuid 与验证码图片 base64"
// @Router /captchaImage [get]
func (h *CaptchaHandler) CaptchaImage(c *gin.Context) {
	if !config.Cfg.Captcha.Enabled {
		c.JSON(http.StatusOK, gin.H{
			"code":           response.CodeSuccess,
			"msg":            "操作成功",
			"captchaEnabled": false,
		})
		return
	}

	uuid, img, err := h.captchaService.Generate()
	if err != nil {
		c.JSON(http.StatusOK, response.Error("验证码生成失败"))
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":           response.CodeSuccess,
		"msg":            "操作成功",
		"captchaEnabled": true,
		"uuid":           uuid,
		"img":            img,
	})
}
