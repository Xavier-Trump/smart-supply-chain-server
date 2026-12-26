package service

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/Xavier-Trump/smart-supply-chain-server/internal/model"
	"github.com/Xavier-Trump/smart-supply-chain-server/internal/repository"
	"github.com/google/uuid"
	goredis "github.com/redis/go-redis/v9"
)

// onlineTokenPrefix 与 TokenService.CreateToken 写入的会话键一致
const onlineTokenPrefix = "login_tokens:"

// ErrInvalidTokenID 强退接口只接收登录时生成的会话编号
var ErrInvalidTokenID = errors.New("会话编号格式错误")

// OnlineService 在线用户业务服务
type OnlineService struct {
	client   *goredis.Client
	deptRepo DeptRepoInterface
}

// NewOnlineService 创建在线用户服务
func NewOnlineService(client *goredis.Client, deptRepo DeptRepoInterface) *OnlineService {
	return &OnlineService{client: client, deptRepo: deptRepo}
}

// List 查询匹配的在线会话，按登录时间倒序返回，前端负责分页
func (s *OnlineService) List(ctx context.Context, ipaddr, userName string) ([]model.OnlineUser, error) {
	ipaddr = strings.TrimSpace(ipaddr)
	userName = strings.TrimSpace(userName)
	rows := make([]model.OnlineUser, 0)
	seen := make(map[string]bool)
	var deptNames map[int64]string
	var cursor uint64
	for {
		keys, next, err := s.client.Scan(ctx, cursor, onlineTokenPrefix+"*", 100).Result()
		if err != nil {
			return nil, fmt.Errorf("扫描在线会话失败: %w", err)
		}
		users, err := s.readSessions(ctx, keys)
		if err != nil {
			return nil, err
		}
		for _, user := range users {
			// SCAN 可能重复返回同一个键，同一账号的不同终端仍各占一行
			if seen[user.Token] || (ipaddr != "" && ipaddr != user.IPAddr) || (userName != "" && userName != user.UserName) {
				continue
			}
			seen[user.Token] = true
			row := model.OnlineUser{
				TokenID:       user.Token,
				UserName:      user.UserName,
				IPAddr:        user.IPAddr,
				LoginLocation: cmp.Or(user.LoginLocation, "未知"),
				Browser:       cmp.Or(user.Browser, "未知"),
				OS:            cmp.Or(user.OS, "未知"),
				LoginTime:     user.LoginTime,
			}
			// 首次遇到带部门的会话时一次性查询，避免按会话逐条查库
			if user.DeptID != nil && s.deptRepo != nil {
				if deptNames == nil {
					deptNames, err = s.listDeptNames()
					if err != nil {
						return nil, err
					}
				}
				row.DeptName = deptNames[*user.DeptID]
			}
			rows = append(rows, row)
		}
		if next == 0 {
			break
		}
		cursor = next
	}

	sort.Slice(rows, func(i, j int) bool {
		if rows[i].LoginTime == rows[j].LoginTime {
			return rows[i].TokenID < rows[j].TokenID
		}
		return rows[i].LoginTime > rows[j].LoginTime
	})
	return rows, nil
}

// readSessions 用管道批量读取本轮扫描结果，跳过已过期或内容异常的会话
func (s *OnlineService) readSessions(ctx context.Context, keys []string) ([]model.LoginUser, error) {
	if len(keys) == 0 {
		return nil, nil
	}
	pipe := s.client.Pipeline()
	commands := make([]*goredis.StringCmd, len(keys))
	for i, key := range keys {
		commands[i] = pipe.Get(ctx, key)
	}
	// 某个键可能在 SCAN 后过期，逐条检查结果以保留本批其他会话
	if _, err := pipe.Exec(ctx); err != nil && !skipSessionError(err) {
		return nil, fmt.Errorf("批量读取在线会话失败: %w", err)
	}
	now := time.Now().UnixMilli()
	users := make([]model.LoginUser, 0, len(keys))
	for i, cmd := range commands {
		data, err := cmd.Bytes()
		if err != nil && skipSessionError(err) {
			continue
		}
		if err != nil {
			return nil, fmt.Errorf("读取在线会话失败: %w", err)
		}
		var user model.LoginUser
		if json.Unmarshal(data, &user) != nil || user.UserName == "" {
			continue
		}
		// Redis 续期后 JWT 仍按原签发时间过期，旧会话没有过期字段时以 Redis 为准
		if user.ExpireTime != 0 && user.ExpireTime <= now {
			continue
		}
		if !validTokenID(user.Token) || onlineTokenPrefix+user.Token != keys[i] {
			continue
		}
		users = append(users, user)
	}
	return users, nil
}

// skipSessionError 过期或类型不匹配的键只影响当前会话
func skipSessionError(err error) bool {
	return errors.Is(err, goredis.Nil) || goredis.HasErrorPrefix(err, "WRONGTYPE")
}

func (s *OnlineService) listDeptNames() (map[int64]string, error) {
	depts, err := s.deptRepo.ListAll(repository.DeptFilter{})
	if err != nil {
		return nil, fmt.Errorf("查询在线用户部门失败: %w", err)
	}
	names := make(map[int64]string, len(depts))
	for _, dept := range depts {
		names[dept.DeptID] = dept.DeptName
	}
	return names, nil
}

func validTokenID(tokenID string) bool {
	return len(tokenID) == 36 && uuid.Validate(tokenID) == nil
}

// Logout 普通退出和管理员强退都只删除指定的 Redis 会话，重复退出仍视为成功
func (s *OnlineService) Logout(ctx context.Context, tokenID string) error {
	if !validTokenID(tokenID) {
		return ErrInvalidTokenID
	}
	return s.client.Del(ctx, onlineTokenPrefix+tokenID).Err()
}
