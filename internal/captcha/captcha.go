// captcha 包负责验证码的生成与验证，对标原项目 CaptchaController
package captcha

import (
	"github.com/Xavier-Trump/smart-supply-chain-server/internal/config"
	"github.com/mojocn/base64Captcha"
)

// Service 验证码服务
type Service struct {
	store  *RedisStore
	driver base64Captcha.Driver
}

// NewService 根据配置创建验证码服务实例
func NewService(s *RedisStore) *Service {
	svc := &Service{store: s}
	switch config.Cfg.Captcha.Type {
	case "math":
		svc.driver = base64Captcha.NewDriverMath(60, 160, 0,
			base64Captcha.OptionShowHollowLine|base64Captcha.OptionShowSlimeLine,
			nil, nil)
	default:
		svc.driver = base64Captcha.NewDriverString(60, 160, 0,
			base64Captcha.OptionShowHollowLine|base64Captcha.OptionShowSlimeLine,
			4, base64Captcha.TxtAlphabet, nil, nil)
	}
	return svc
}

// Generate 生成验证码，返回 uuid 和 base64 图片字符串
func (s *Service) Generate() (uuid string, img string, err error) {
	cap := base64Captcha.NewCaptcha(s.driver, s.store)
	return cap.Generate()
}
