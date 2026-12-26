package middleware

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"path"
	"strings"
	"time"

	"github.com/Xavier-Trump/smart-supply-chain-server/internal/model"
	"github.com/Xavier-Trump/smart-supply-chain-server/pkg/response"
	"github.com/gin-gonic/gin"
)

// operationLogWriter 操作日志写入接口
type operationLogWriter interface {
	InsertOperation(*model.SysOperLog) error
}

// OperationLog 在登录认证后、权限校验前记录后台写操作，含被拒绝的操作
func OperationLog(repo operationLogWriter) gin.HandlerFunc {
	return func(c *gin.Context) {
		route := c.FullPath()
		method := c.Request.Method
		if !shouldLogOperation(method, route) {
			c.Next()
			return
		}

		start := time.Now()
		writer := &operationWriter{ResponseWriter: c.Writer}
		c.Writer = writer
		completed := false
		defer func() {
			// 异常时由外层 Recovery 处理，审计仅标记失败
			c.Writer = writer.ResponseWriter
			ip, location := model.LoginAddress(c.ClientIP())
			entry := &model.SysOperLog{
				Title:         operationTitle(route),
				BusinessType:  operationType(method, route),
				Method:        strings.TrimSuffix(path.Base(c.HandlerName()), "-fm"),
				RequestMethod: method,
				OperatorType:  1,
				OperName:      model.AuditUserName(c.GetString("userName")),
				OperURL:       route,
				OperIP:        ip,
				OperLocation:  location,
				OperTime:      start,
				CostTime:      time.Since(start).Milliseconds(),
			}
			writer.recordResult(entry, completed)
			if err := repo.InsertOperation(entry); err != nil {
				log.Printf("[ERROR] 写入操作日志失败: %T", err)
			}
		}()
		c.Next()
		completed = true
	}
}

// shouldLogOperation 账户解锁沿用原项目的 GET，流程预览等只读 POST 不记录
func shouldLogOperation(method, route string) bool {
	if strings.HasPrefix(route, "/monitor/logininfor/unlock/") {
		return true
	}
	switch route {
	case "", "/tool/gen/preview", "/flowable/task/returnList", "/flowable/task/nextFlowNode", "/flowable/task/nextFlowNodeByStart":
		return false
	}
	return method == http.MethodPost || method == http.MethodPut || method == http.MethodPatch || method == http.MethodDelete
}

var operationTitles = map[string]string{
	"system/user":         "用户管理",
	"system/role":         "角色管理",
	"system/menu":         "菜单管理",
	"system/dept":         "部门管理",
	"system/post":         "岗位管理",
	"system/config":       "参数管理",
	"system/notice":       "通知公告",
	"system/expression":   "流程表达式",
	"system/listener":     "流程监听器",
	"system/dict":         "字典管理",
	"monitor/logininfor":  "登录日志",
	"monitor/operlog":     "操作日志",
	"monitor/online":      "在线用户",
	"monitor/cache":       "缓存管理",
	"monitor/job":         "定时任务",
	"monitor/jobLog":      "任务日志",
	"tool/gen":            "代码生成",
	"flowable/definition": "流程定义",
	"flowable/instance":   "流程实例",
	"flowable/task":       "流程任务",
	"flowable/form":       "动态表单",
}

func operationTitle(route string) string {
	switch {
	case route == "/logout":
		return "退出登录"
	case route == "/system/user/profile/avatar":
		return "用户头像"
	case strings.HasPrefix(route, "/system/user/profile"):
		return "个人信息"
	case strings.HasPrefix(route, "/monitor/logininfor/unlock/"):
		return "账户解锁"
	}
	group, rest, _ := strings.Cut(strings.TrimPrefix(route, "/"), "/")
	module, _, _ := strings.Cut(rest, "/")
	if title := operationTitles[group+"/"+module]; title != "" {
		return title
	}
	return "其他操作"
}

// operationType 对标原项目 BusinessType 枚举，取值与 sys_oper_type 字典一致
func operationType(method, route string) int {
	switch {
	case route == "/logout":
		return 0 // 主动退出，与管理员强退区分
	case strings.HasSuffix(route, "/clean"), strings.HasSuffix(route, "/refreshCache"), strings.HasPrefix(route, "/monitor/cache/clearCache"):
		return 9 // 清空数据
	case strings.HasPrefix(route, "/monitor/online/"):
		return 7 // 强退
	case strings.HasSuffix(route, "/importData"), strings.HasPrefix(route, "/flowable/definition/import"):
		return 6 // 导入
	case route == "/tool/gen/download", strings.HasSuffix(route, "/export"), strings.HasSuffix(route, "/importTemplate"):
		return 5 // 导出
	case strings.HasPrefix(route, "/system/role/authUser/"):
		return 4 // 授权
	case method == http.MethodDelete:
		return 3 // 删除
	case method == http.MethodPut, method == http.MethodPatch, route == "/system/user/profile/avatar",
		strings.HasPrefix(route, "/flowable/task/"), route == "/flowable/instance/cancel", route == "/flowable/instance/revoke":
		return 2 // 修改
	case method == http.MethodPost:
		return 1 // 新增
	default:
		return 0 // 其他
	}
}

// operationWriter Gin 的 JSON 响应一次写入，只解码顶层业务码，不缓存请求、响应或导出文件
type operationWriter struct {
	gin.ResponseWriter
	code int
}

func (w *operationWriter) Write(data []byte) (int, error) {
	if strings.HasPrefix(w.Header().Get("Content-Type"), "application/json") {
		var result struct {
			Code int `json:"code"`
		}
		if err := json.Unmarshal(data, &result); err == nil {
			w.code = result.Code
		}
	}
	return w.ResponseWriter.Write(data)
}

func (w *operationWriter) recordResult(entry *model.SysOperLog, completed bool) {
	if w.code != 0 {
		entry.JSONResult = fmt.Sprintf(`{"code":%d}`, w.code)
	}
	if !completed || w.Status() >= http.StatusBadRequest || (w.code != 0 && w.code != response.CodeSuccess) {
		entry.Status = 1
		switch w.code {
		case response.CodeUnauthorized:
			entry.ErrorMsg = "认证失败"
		case http.StatusForbidden:
			entry.ErrorMsg = "没有访问权限"
		default:
			entry.ErrorMsg = "操作失败"
		}
	}
}
