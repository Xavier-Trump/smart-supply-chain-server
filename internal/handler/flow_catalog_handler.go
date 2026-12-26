package handler

import (
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"

	"github.com/Xavier-Trump/smart-supply-chain-server/internal/model"
	"github.com/Xavier-Trump/smart-supply-chain-server/internal/repository"
	"github.com/Xavier-Trump/smart-supply-chain-server/internal/service"
	"github.com/Xavier-Trump/smart-supply-chain-server/pkg/response"
	"github.com/Xavier-Trump/smart-supply-chain-server/pkg/utils/conv"
	"github.com/gin-gonic/gin"
)

// FlowCatalogHandler 流程表达式与监听器管理
type FlowCatalogHandler struct {
	svc *service.FlowCatalogService
}

// NewFlowCatalogHandler 创建流程配置请求处理器
func NewFlowCatalogHandler(svc *service.FlowCatalogService) *FlowCatalogHandler {
	return &FlowCatalogHandler{svc: svc}
}

func writeCatalogError(c *gin.Context, err error) {
	for _, businessErr := range []error{
		service.ErrFlowCatalogPage, service.ErrFlowCatalogInvalidID, service.ErrFlowCatalogStatus, service.ErrFlowCatalogRemark,
		service.ErrExpressionNotFound, service.ErrExpressionName, service.ErrExpressionContent, service.ErrExpressionDataType,
		service.ErrListenerNotFound, service.ErrListenerName, service.ErrListenerType, service.ErrListenerEventType,
		service.ErrListenerValueType, service.ErrListenerValue,
	} {
		if errors.Is(err, businessErr) {
			c.JSON(http.StatusOK, response.Error(businessErr.Error()))
			return
		}
	}
	log.Printf("[ERROR] 流程配置 %s %s 失败: %v", c.Request.Method, c.FullPath(), err)
	c.JSON(http.StatusOK, response.Error("系统繁忙，请稍后再试"))
}

func writeCatalogResult(c *gin.Context, data any, err error) {
	if err != nil {
		writeCatalogError(c, err)
		return
	}
	c.JSON(http.StatusOK, response.Success(data))
}

// catalogStatus 未筛选时保留空值，避免正常状态 0 被忽略
func catalogStatus(c *gin.Context) (*int, bool) {
	raw := c.Query("status")
	if raw == "" {
		return nil, true
	}
	status, err := conv.ParseInt(raw, 0)
	if err != nil || (status != 0 && status != 1) {
		writeCatalogError(c, service.ErrFlowCatalogStatus)
		return nil, false
	}
	return &status, true
}

func catalogStatusName(status int) string {
	if status == 0 {
		return "正常"
	}
	return "停用"
}

func expressionFilter(c *gin.Context) (repository.ExpressionFilter, bool) {
	status, ok := catalogStatus(c)
	if !ok {
		return repository.ExpressionFilter{}, false
	}
	return repository.ExpressionFilter{
		Name:       strings.TrimSpace(c.Query("name")),
		Expression: c.Query("expression"),
		DataType:   strings.TrimSpace(c.Query("dataType")),
		Status:     status,
	}, true
}

// ListExpressions 分页查询流程表达式
// @Summary 分页查询流程表达式
// @Tags 流程表达式
// @Produce json
// @Param name query string false "流程表达式名称，支持模糊查询"
// @Param expression query string false "表达式内容"
// @Param dataType query string false "指定类型"
// @Param status query int false "状态 0正常 1停用"
// @Param pageNum query int false "页码" default(1)
// @Param pageSize query int false "每页条数" default(10)
// @Success 200 {object} response.PageResult{rows=[]model.SysExpression} "查询成功"
// @Router /system/expression/list [get]
// @Security BearerAuth
func (h *FlowCatalogHandler) ListExpressions(c *gin.Context) {
	page, size, ok := parsePageParams(c)
	if !ok {
		return
	}
	filter, ok := expressionFilter(c)
	if !ok {
		return
	}
	result, err := h.svc.ListExpressions(page, size, filter)
	if err != nil {
		writeCatalogError(c, err)
		return
	}
	c.JSON(http.StatusOK, result)
}

// GetExpression 查询流程表达式详情
// @Summary 查询流程表达式详情
// @Tags 流程表达式
// @Produce json
// @Param id path int true "流程表达式编号"
// @Success 200 {object} response.Response{data=model.SysExpression} "查询成功"
// @Router /system/expression/{id} [get]
// @Security BearerAuth
func (h *FlowCatalogHandler) GetExpression(c *gin.Context) {
	id, err := conv.ParseInt64(c.Param("id"), 0)
	if err != nil {
		writeCatalogError(c, service.ErrFlowCatalogInvalidID)
		return
	}
	item, err := h.svc.GetExpression(id)
	writeCatalogResult(c, item, err)
}

// AddExpression 新增流程表达式
// @Summary 新增流程表达式
// @Tags 流程表达式
// @Accept json
// @Produce json
// @Param body body model.ExpressionBody true "流程表达式表单"
// @Success 200 {object} response.Response "操作成功"
// @Router /system/expression [post]
// @Security BearerAuth
func (h *FlowCatalogHandler) AddExpression(c *gin.Context) {
	var body model.ExpressionBody
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusOK, response.Error("请求参数格式错误"))
		return
	}
	writeCatalogResult(c, nil, h.svc.CreateExpression(c, &body))
}

// EditExpression 修改流程表达式
// @Summary 修改流程表达式
// @Tags 流程表达式
// @Accept json
// @Produce json
// @Param body body model.ExpressionBody true "流程表达式表单，须提供编号 id"
// @Success 200 {object} response.Response "操作成功"
// @Router /system/expression [put]
// @Security BearerAuth
func (h *FlowCatalogHandler) EditExpression(c *gin.Context) {
	var body model.ExpressionBody
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusOK, response.Error("请求参数格式错误"))
		return
	}
	writeCatalogResult(c, nil, h.svc.UpdateExpression(c, &body))
}

// RemoveExpressions 批量删除流程表达式
// @Summary 批量删除流程表达式
// @Tags 流程表达式
// @Produce json
// @Param ids path string true "流程表达式编号，多个用逗号分隔"
// @Success 200 {object} response.Response "操作成功"
// @Router /system/expression/{ids} [delete]
// @Security BearerAuth
func (h *FlowCatalogHandler) RemoveExpressions(c *gin.Context) {
	ids, ok := parseIDList(c, "ids")
	if !ok {
		return
	}
	writeCatalogResult(c, nil, h.svc.DeleteExpressions(ids))
}

// ExportExpressions 导出符合筛选条件的全部流程表达式
// @Summary 导出流程表达式
// @Tags 流程表达式
// @Produce application/vnd.openxmlformats-officedocument.spreadsheetml.sheet
// @Param name query string false "流程表达式名称，支持模糊查询"
// @Param expression query string false "表达式内容"
// @Param dataType query string false "指定类型"
// @Param status query int false "状态 0正常 1停用"
// @Success 200 {file} file "Excel 文件"
// @Router /system/expression/export [post]
// @Security BearerAuth
func (h *FlowCatalogHandler) ExportExpressions(c *gin.Context) {
	filter, ok := expressionFilter(c)
	if !ok {
		return
	}
	list, err := h.svc.ExportExpressions(filter)
	if err != nil {
		writeCatalogError(c, err)
		return
	}
	dataTypes := map[string]string{"fixed": "系统指定", "dynamic": "动态选择"}
	headers := []string{"编号", "名称", "表达式内容", "指定类型", "状态", "备注"}
	rows := make([][]string, 0, len(list))
	for _, item := range list {
		rows = append(rows, []string{
			strconv.FormatInt(item.ID, 10), item.Name, item.Expression, dataTypes[item.DataType],
			catalogStatusName(item.Status), item.Remark,
		})
	}
	writeExcelFile(c, "流程表达式数据", headers, rows)
}

func listenerFilter(c *gin.Context) (repository.ListenerFilter, bool) {
	status, ok := catalogStatus(c)
	if !ok {
		return repository.ListenerFilter{}, false
	}
	return repository.ListenerFilter{
		Name:      strings.TrimSpace(c.Query("name")),
		Type:      strings.TrimSpace(c.Query("type")),
		EventType: strings.TrimSpace(c.Query("eventType")),
		ValueType: strings.TrimSpace(c.Query("valueType")),
		Value:     c.Query("value"),
		Status:    status,
	}, true
}

// ListListeners 分页查询流程监听器
// @Summary 分页查询流程监听器
// @Tags 流程监听器
// @Produce json
// @Param name query string false "流程监听器名称，支持模糊查询"
// @Param type query string false "监听类型"
// @Param eventType query string false "事件类型"
// @Param valueType query string false "值类型"
// @Param value query string false "执行内容"
// @Param status query int false "状态 0正常 1停用"
// @Param pageNum query int false "页码" default(1)
// @Param pageSize query int false "每页条数" default(10)
// @Success 200 {object} response.PageResult{rows=[]model.SysListener} "查询成功"
// @Router /system/listener/list [get]
// @Security BearerAuth
func (h *FlowCatalogHandler) ListListeners(c *gin.Context) {
	page, size, ok := parsePageParams(c)
	if !ok {
		return
	}
	filter, ok := listenerFilter(c)
	if !ok {
		return
	}
	result, err := h.svc.ListListeners(page, size, filter)
	if err != nil {
		writeCatalogError(c, err)
		return
	}
	c.JSON(http.StatusOK, result)
}

// GetListener 查询流程监听器详情
// @Summary 查询流程监听器详情
// @Tags 流程监听器
// @Produce json
// @Param id path int true "流程监听器编号"
// @Success 200 {object} response.Response{data=model.SysListener} "查询成功"
// @Router /system/listener/{id} [get]
// @Security BearerAuth
func (h *FlowCatalogHandler) GetListener(c *gin.Context) {
	id, err := conv.ParseInt64(c.Param("id"), 0)
	if err != nil {
		writeCatalogError(c, service.ErrFlowCatalogInvalidID)
		return
	}
	item, err := h.svc.GetListener(id)
	writeCatalogResult(c, item, err)
}

// AddListener 新增流程监听器
// @Summary 新增流程监听器
// @Tags 流程监听器
// @Accept json
// @Produce json
// @Param body body model.ListenerBody true "流程监听器表单"
// @Success 200 {object} response.Response "操作成功"
// @Router /system/listener [post]
// @Security BearerAuth
func (h *FlowCatalogHandler) AddListener(c *gin.Context) {
	var body model.ListenerBody
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusOK, response.Error("请求参数格式错误"))
		return
	}
	writeCatalogResult(c, nil, h.svc.CreateListener(c, &body))
}

// EditListener 修改流程监听器
// @Summary 修改流程监听器
// @Tags 流程监听器
// @Accept json
// @Produce json
// @Param body body model.ListenerBody true "流程监听器表单，须提供编号 id"
// @Success 200 {object} response.Response "操作成功"
// @Router /system/listener [put]
// @Security BearerAuth
func (h *FlowCatalogHandler) EditListener(c *gin.Context) {
	var body model.ListenerBody
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusOK, response.Error("请求参数格式错误"))
		return
	}
	writeCatalogResult(c, nil, h.svc.UpdateListener(c, &body))
}

// RemoveListeners 批量删除流程监听器
// @Summary 批量删除流程监听器
// @Tags 流程监听器
// @Produce json
// @Param ids path string true "流程监听器编号，多个用逗号分隔"
// @Success 200 {object} response.Response "操作成功"
// @Router /system/listener/{ids} [delete]
// @Security BearerAuth
func (h *FlowCatalogHandler) RemoveListeners(c *gin.Context) {
	ids, ok := parseIDList(c, "ids")
	if !ok {
		return
	}
	writeCatalogResult(c, nil, h.svc.DeleteListeners(ids))
}

// ExportListeners 导出符合筛选条件的全部流程监听器
// @Summary 导出流程监听器
// @Tags 流程监听器
// @Produce application/vnd.openxmlformats-officedocument.spreadsheetml.sheet
// @Param name query string false "流程监听器名称，支持模糊查询"
// @Param type query string false "监听类型"
// @Param eventType query string false "事件类型"
// @Param valueType query string false "值类型"
// @Param value query string false "执行内容"
// @Param status query int false "状态 0正常 1停用"
// @Success 200 {file} file "Excel 文件"
// @Router /system/listener/export [post]
// @Security BearerAuth
func (h *FlowCatalogHandler) ExportListeners(c *gin.Context) {
	filter, ok := listenerFilter(c)
	if !ok {
		return
	}
	list, err := h.svc.ExportListeners(filter)
	if err != nil {
		writeCatalogError(c, err)
		return
	}
	types := map[string]string{"1": "任务监听", "2": "执行监听"}
	valueTypes := map[string]string{"classListener": "Java 类", "expressionListener": "表达式", "delegateExpressionListener": "代理表达式"}
	headers := []string{"编号", "名称", "监听类型", "事件类型", "值类型", "执行内容", "状态", "备注"}
	rows := make([][]string, 0, len(list))
	for _, item := range list {
		rows = append(rows, []string{
			strconv.FormatInt(item.ID, 10), item.Name, types[item.Type], item.EventType, valueTypes[item.ValueType], item.Value,
			catalogStatusName(item.Status), item.Remark,
		})
	}
	writeExcelFile(c, "流程监听器数据", headers, rows)
}
