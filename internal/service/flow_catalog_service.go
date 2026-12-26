package service

import (
	"errors"
	"math"
	"strings"
	"unicode/utf8"

	"github.com/Xavier-Trump/smart-supply-chain-server/internal/model"
	"github.com/Xavier-Trump/smart-supply-chain-server/internal/repository"
	"github.com/Xavier-Trump/smart-supply-chain-server/pkg/response"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

var (
	ErrFlowCatalogPage      = errors.New("分页参数格式错误")
	ErrFlowCatalogInvalidID = errors.New("流程配置编号格式错误")
	ErrFlowCatalogStatus    = errors.New("流程配置状态必须为正常或停用")
	ErrFlowCatalogRemark    = errors.New("流程配置备注不能超过255个字符")
	ErrExpressionNotFound   = errors.New("流程表达式不存在")
	ErrExpressionName       = errors.New("流程表达式名称不能为空且不能超过50个字符")
	ErrExpressionContent    = errors.New("流程表达式内容不能为空且不能超过255个字符")
	ErrExpressionDataType   = errors.New("流程表达式类型必须为系统指定或动态选择")
	ErrListenerNotFound     = errors.New("流程监听器不存在")
	ErrListenerName         = errors.New("流程监听器名称不能为空且不能超过128个字符")
	ErrListenerType         = errors.New("流程监听器类型必须为任务监听或执行监听")
	ErrListenerEventType    = errors.New("流程监听器事件类型必须与监听类型匹配")
	ErrListenerValueType    = errors.New("流程监听器值类型必须为JAVA类、表达式或代理表达式")
	ErrListenerValue        = errors.New("流程监听器执行内容不能为空且不能超过255个字符")
)

// FlowCatalogService 流程表达式和监听器业务服务
type FlowCatalogService struct {
	repo *repository.FlowCatalogRepo
}

// NewFlowCatalogService 创建流程配置服务
func NewFlowCatalogService(repo *repository.FlowCatalogRepo) *FlowCatalogService {
	return &FlowCatalogService{repo: repo}
}

func validCatalogPage(page, pageSize int) bool {
	return page >= 1 && pageSize >= 1 && page-1 <= math.MaxInt/pageSize
}

func validCatalogStatus(status *int) bool {
	return status == nil || *status == 0 || *status == 1
}

func validExpressionDataType(dataType string) bool {
	return dataType == "fixed" || dataType == "dynamic"
}

func validListenerType(listenerType string) bool {
	return listenerType == "1" || listenerType == "2"
}

func validListenerValueType(valueType string) bool {
	return valueType == "classListener" || valueType == "expressionListener" || valueType == "delegateExpressionListener"
}

func validListenerEvent(listenerType, eventType string) bool {
	// 列表可单独按事件筛选，保存时还需校验监听类型
	switch eventType {
	case "create", "assignment", "complete", "delete":
		return listenerType == "" || listenerType == "1"
	case "start", "end", "take":
		return listenerType == "" || listenerType == "2"
	}
	return false
}

func validateExpressionFilter(filter repository.ExpressionFilter) error {
	if filter.DataType != "" && !validExpressionDataType(filter.DataType) {
		return ErrExpressionDataType
	}
	if !validCatalogStatus(filter.Status) {
		return ErrFlowCatalogStatus
	}
	return nil
}

func validateListenerFilter(filter repository.ListenerFilter) error {
	if filter.Type != "" && !validListenerType(filter.Type) {
		return ErrListenerType
	}
	if filter.EventType != "" && !validListenerEvent(filter.Type, filter.EventType) {
		return ErrListenerEventType
	}
	if filter.ValueType != "" && !validListenerValueType(filter.ValueType) {
		return ErrListenerValueType
	}
	if !validCatalogStatus(filter.Status) {
		return ErrFlowCatalogStatus
	}
	return nil
}

func validateExpressionBody(body *model.ExpressionBody) error {
	body.Name = strings.TrimSpace(body.Name)
	if body.Name == "" || utf8.RuneCountInString(body.Name) > 50 {
		return ErrExpressionName
	}
	if strings.TrimSpace(body.Expression) == "" || utf8.RuneCountInString(body.Expression) > 255 {
		return ErrExpressionContent
	}
	if !validExpressionDataType(body.DataType) {
		return ErrExpressionDataType
	}
	if !validCatalogStatus(body.Status) {
		return ErrFlowCatalogStatus
	}
	if body.Remark != nil && utf8.RuneCountInString(*body.Remark) > 255 {
		return ErrFlowCatalogRemark
	}
	return nil
}

func validateListenerBody(body *model.ListenerBody) error {
	body.Name = strings.TrimSpace(body.Name)
	if body.Name == "" || utf8.RuneCountInString(body.Name) > 128 {
		return ErrListenerName
	}
	if !validListenerType(body.Type) {
		return ErrListenerType
	}
	if !validListenerEvent(body.Type, body.EventType) {
		return ErrListenerEventType
	}
	if !validListenerValueType(body.ValueType) {
		return ErrListenerValueType
	}
	if strings.TrimSpace(body.Value) == "" || utf8.RuneCountInString(body.Value) > 255 {
		return ErrListenerValue
	}
	if !validCatalogStatus(body.Status) {
		return ErrFlowCatalogStatus
	}
	if body.Remark != nil && utf8.RuneCountInString(*body.Remark) > 255 {
		return ErrFlowCatalogRemark
	}
	return nil
}

func normalizeCatalogIDs(ids []int64) ([]int64, error) {
	if len(ids) == 0 {
		return nil, ErrFlowCatalogInvalidID
	}
	seen := make(map[int64]bool, len(ids))
	unique := make([]int64, 0, len(ids))
	for _, id := range ids {
		if id <= 0 {
			return nil, ErrFlowCatalogInvalidID
		}
		if !seen[id] {
			seen[id] = true
			unique = append(unique, id)
		}
	}
	return unique, nil
}

func catalogRecordError(err error, notFound error) error {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return notFound
	}
	return err
}

// ListExpressions 按筛选条件和分页参数查询流程表达式
func (s *FlowCatalogService) ListExpressions(page, pageSize int, filter repository.ExpressionFilter) (*response.PageResult, error) {
	if !validCatalogPage(page, pageSize) {
		return nil, ErrFlowCatalogPage
	}
	if err := validateExpressionFilter(filter); err != nil {
		return nil, err
	}
	rows, total, err := s.repo.ListExpressions(page, pageSize, filter)
	if err != nil {
		return nil, err
	}
	return response.Page(total, rows), nil
}

// ExportExpressions 查询符合条件的全部流程表达式
func (s *FlowCatalogService) ExportExpressions(filter repository.ExpressionFilter) ([]model.SysExpression, error) {
	if err := validateExpressionFilter(filter); err != nil {
		return nil, err
	}
	return s.repo.ListAllExpressions(filter)
}

// GetExpression 查询流程表达式详情
func (s *FlowCatalogService) GetExpression(id int64) (*model.SysExpression, error) {
	if id <= 0 {
		return nil, ErrFlowCatalogInvalidID
	}
	expression, err := s.repo.GetExpressionByID(id)
	return expression, catalogRecordError(err, ErrExpressionNotFound)
}

// CreateExpression 新增流程表达式，默认正常状态，审计人员取自会话
func (s *FlowCatalogService) CreateExpression(c *gin.Context, body *model.ExpressionBody) error {
	user, err := getLoginUser(c)
	if err != nil {
		return err
	}
	if err := validateExpressionBody(body); err != nil {
		return err
	}
	status := 0
	if body.Status != nil {
		status = *body.Status
	}
	remark := ""
	if body.Remark != nil {
		remark = *body.Remark
	}
	expression := model.SysExpression{
		Name:       body.Name,
		Expression: body.Expression,
		DataType:   body.DataType,
		Status:     status,
		Remark:     remark,
		CreateBy:   user.UserID,
	}
	return s.repo.InsertExpression(&expression)
}

// UpdateExpression 编辑流程表达式，省略的状态和备注保持原值
func (s *FlowCatalogService) UpdateExpression(c *gin.Context, body *model.ExpressionBody) error {
	user, err := getLoginUser(c)
	if err != nil {
		return err
	}
	if body.ID <= 0 {
		return ErrFlowCatalogInvalidID
	}
	if err := validateExpressionBody(body); err != nil {
		return err
	}
	return catalogRecordError(s.repo.UpdateExpression(body, user.UserID), ErrExpressionNotFound)
}

// DeleteExpressions 校验并去重后批量删除流程表达式
func (s *FlowCatalogService) DeleteExpressions(ids []int64) error {
	unique, err := normalizeCatalogIDs(ids)
	if err != nil {
		return err
	}
	return catalogRecordError(s.repo.DeleteExpressionsByIDs(unique), ErrExpressionNotFound)
}

// ListListeners 按筛选条件和分页参数查询流程监听器
func (s *FlowCatalogService) ListListeners(page, pageSize int, filter repository.ListenerFilter) (*response.PageResult, error) {
	if !validCatalogPage(page, pageSize) {
		return nil, ErrFlowCatalogPage
	}
	if err := validateListenerFilter(filter); err != nil {
		return nil, err
	}
	rows, total, err := s.repo.ListListeners(page, pageSize, filter)
	if err != nil {
		return nil, err
	}
	return response.Page(total, rows), nil
}

// ExportListeners 查询符合条件的全部流程监听器
func (s *FlowCatalogService) ExportListeners(filter repository.ListenerFilter) ([]model.SysListener, error) {
	if err := validateListenerFilter(filter); err != nil {
		return nil, err
	}
	return s.repo.ListAllListeners(filter)
}

// GetListener 查询流程监听器详情
func (s *FlowCatalogService) GetListener(id int64) (*model.SysListener, error) {
	if id <= 0 {
		return nil, ErrFlowCatalogInvalidID
	}
	listener, err := s.repo.GetListenerByID(id)
	return listener, catalogRecordError(err, ErrListenerNotFound)
}

// CreateListener 新增流程监听器，默认正常状态，审计人员取自会话
func (s *FlowCatalogService) CreateListener(c *gin.Context, body *model.ListenerBody) error {
	user, err := getLoginUser(c)
	if err != nil {
		return err
	}
	if err := validateListenerBody(body); err != nil {
		return err
	}
	status := 0
	if body.Status != nil {
		status = *body.Status
	}
	remark := ""
	if body.Remark != nil {
		remark = *body.Remark
	}
	listener := model.SysListener{
		Name:      body.Name,
		Type:      body.Type,
		EventType: body.EventType,
		ValueType: body.ValueType,
		Value:     body.Value,
		Status:    status,
		Remark:    remark,
		CreateBy:  user.UserID,
	}
	return s.repo.InsertListener(&listener)
}

// UpdateListener 编辑流程监听器，省略的状态和备注保持原值
func (s *FlowCatalogService) UpdateListener(c *gin.Context, body *model.ListenerBody) error {
	user, err := getLoginUser(c)
	if err != nil {
		return err
	}
	if body.ID <= 0 {
		return ErrFlowCatalogInvalidID
	}
	if err := validateListenerBody(body); err != nil {
		return err
	}
	return catalogRecordError(s.repo.UpdateListener(body, user.UserID), ErrListenerNotFound)
}

// DeleteListeners 校验并去重后批量删除流程监听器
func (s *FlowCatalogService) DeleteListeners(ids []int64) error {
	unique, err := normalizeCatalogIDs(ids)
	if err != nil {
		return err
	}
	return catalogRecordError(s.repo.DeleteListenersByIDs(unique), ErrListenerNotFound)
}
