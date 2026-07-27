// handler 包定义 HTTP 请求处理器
package handler

import (
	"net/http"

	"github.com/Xavier-Trump/smart-supply-chain-server/internal/config"
	"github.com/Xavier-Trump/smart-supply-chain-server/pkg/response"

	"github.com/gin-gonic/gin"
)

// CaptchaHandler 验证码请求处理器
type CaptchaHandler struct {
	captchaService interface{ Generate() (string, string, error) }
}

// NewCaptchaHandler 创建验证码处理器
func NewCaptchaHandler(svc interface{ Generate() (string, string, error) }) *CaptchaHandler {
	return &CaptchaHandler{captchaService: svc}
}

// CaptchaImage 生成并返回验证码图片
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
