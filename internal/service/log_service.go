package service

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/Xavier-Trump/smart-supply-chain-server/internal/model"
	"github.com/Xavier-Trump/smart-supply-chain-server/internal/repository"
	"github.com/Xavier-Trump/smart-supply-chain-server/pkg/response"
	"github.com/gin-gonic/gin"
	goredis "github.com/redis/go-redis/v9"
)

// LogService 登录日志和操作日志业务服务
type LogService struct {
	repo   *repository.LogRepo
	client *goredis.Client
}

// NewLogService 创建日志服务
func NewLogService(repo *repository.LogRepo, client *goredis.Client) *LogService {
	return &LogService{repo: repo, client: client}
}

// ListLogins 分页查询登录日志
func (s *LogService) ListLogins(page, size int, filter repository.LogFilter) (*response.PageResult, error) {
	rows, total, err := s.repo.ListLogins(page, size, filter)
	if err != nil {
		return nil, err
	}
	return response.Page(total, rows), nil
}

// ExportLogins 导出全部符合条件的登录日志
func (s *LogService) ExportLogins(filter repository.LogFilter) ([]model.SysLogininfor, error) {
	rows, _, err := s.repo.ListLogins(0, 0, filter)
	return rows, err
}

// DeleteLogins 批量删除登录日志
func (s *LogService) DeleteLogins(ids []int64) error {
	return s.repo.DeleteLogins(ids)
}

// CleanLogins 清空登录日志
func (s *LogService) CleanLogins() error {
	return s.repo.CleanLogins()
}

// Unlock 清除登录服务为该用户记录的密码重试次数
func (s *LogService) Unlock(ctx context.Context, userName string) error {
	return s.client.Del(ctx, "pwd_err_cnt:"+userName).Err()
}

// ListOperations 操作详情随列表一并返回，单独校验详情权限
func (s *LogService) ListOperations(c *gin.Context, page, size int, filter repository.LogFilter) (*response.PageResult, error) {
	user, err := getLoginUser(c)
	if err != nil {
		return nil, err
	}
	detail := slices.Contains(user.Permissions, "*:*:*") || slices.Contains(user.Permissions, "monitor:operlog:query")
	rows, total, err := s.repo.ListOperations(page, size, filter, detail)
	if err != nil {
		return nil, err
	}
	if detail {
		for i := range rows {
			sanitizeOperation(&rows[i])
		}
	}
	return response.Page(total, rows), nil
}

// sanitizeOperation 历史记录可能含完整请求和响应，详情只保留路由、业务码和通用错误提示
func sanitizeOperation(row *model.SysOperLog) {
	row.OperParam = ""
	row.OperURL, _, _ = strings.Cut(row.OperURL, "?")
	if strings.HasPrefix(row.OperURL, "/monitor/online/") {
		row.OperURL = "/monitor/online/:tokenId"
	}
	var result struct {
		Code *int `json:"code"`
	}
	if json.Unmarshal([]byte(row.JSONResult), &result) == nil && result.Code != nil {
		row.JSONResult = fmt.Sprintf(`{"code":%d}`, *result.Code)
	} else {
		row.JSONResult = ""
	}
	switch row.ErrorMsg {
	case "", "操作失败", "没有访问权限", "认证失败":
	default:
		row.ErrorMsg = "操作失败"
	}
}

// ExportOperations 导出操作日志摘要，不包含请求参数和响应详情
func (s *LogService) ExportOperations(filter repository.LogFilter) ([]model.SysOperLog, error) {
	rows, _, err := s.repo.ListOperations(0, 0, filter, false)
	return rows, err
}

// DeleteOperations 批量删除操作日志
func (s *LogService) DeleteOperations(ids []int64) error {
	return s.repo.DeleteOperations(ids)
}

// CleanOperations 清空操作日志
func (s *LogService) CleanOperations() error {
	return s.repo.CleanOperations()
}
