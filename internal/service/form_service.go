package service

import (
	"encoding/json"
	"errors"
	"fmt"
	"strconv"

	"github.com/Xavier-Trump/smart-supply-chain-server/internal/model"
	"github.com/Xavier-Trump/smart-supply-chain-server/internal/repository"
	"gorm.io/gorm"
)

// ErrFormNotFound 表单不存在
var ErrFormNotFound = errors.New("表单不存在")

// ErrFormNameRequired 表单名称不能为空
var ErrFormNameRequired = errors.New("表单名称不能为空")

// ErrFormContentRequired 表单内容不能为空
var ErrFormContentRequired = errors.New("表单内容不能为空")

// ErrFormNotConfigured 请先配置流程表单（流程定义未挂载表单）
var ErrFormNotConfigured = errors.New("请先配置流程表单")

// ErrTaskFormKeyEmpty 任务节点未绑定表单（BPMN 未配置 flowable:formKey 或解析失败）
var ErrTaskFormKeyEmpty = errors.New("任务节点未绑定表单")

// ErrFormJSONInvalid 表单内容 JSON 解析失败
var ErrFormJSONInvalid = errors.New("表单内容 JSON 解析失败")

// FormService 动态表单模板业务服务
type FormService struct {
	repo           *repository.FormRepo
	deployFormRepo *repository.DeployFormRepo
	taskRepo       *repository.WfTaskRepo
	instRepo       *repository.WfInstanceRepo
	defRepo        *repository.WfDefinitionRepo
}

// NewFormService 创建表单服务
func NewFormService(repo *repository.FormRepo, deployFormRepo *repository.DeployFormRepo, taskRepo *repository.WfTaskRepo, instRepo *repository.WfInstanceRepo, defRepo *repository.WfDefinitionRepo) *FormService {
	return &FormService{
		repo:           repo,
		deployFormRepo: deployFormRepo,
		taskRepo:       taskRepo,
		instRepo:       instRepo,
		defRepo:        defRepo,
	}
}

// ListForms 分页查询表单列表
func (s *FormService) ListForms(page, pageSize int, name string) ([]model.Form, int64, error) {
	forms, total, err := s.repo.List(page, pageSize, repository.FormFilter{Name: name})
	if err != nil {
		return nil, 0, fmt.Errorf("查询表单列表失败: %w", err)
	}
	return forms, total, nil
}

// GetAllForms 返回全部表单，不分页（导出用）
func (s *FormService) GetAllForms(name string) ([]model.Form, error) {
	return s.repo.ListAll(repository.FormFilter{Name: name})
}

// GetFormByID 查询表单详情，对标原项目 selectFormById
func (s *FormService) GetFormByID(formID uint) (*model.Form, error) {
	form, err := s.repo.GetByID(formID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrFormNotFound
		}
		return nil, fmt.Errorf("查询表单详情失败: %w", err)
	}
	return form, nil
}

// CreateForm 新增表单，对标原项目 insertForm
func (s *FormService) CreateForm(form *model.Form) error {
	if form.Name == "" {
		return ErrFormNameRequired
	}
	if form.Content == "" {
		return ErrFormContentRequired
	}
	return s.repo.Insert(form)
}

// UpdateForm 编辑表单，对标原项目 updateForm
func (s *FormService) UpdateForm(form *model.Form) error {
	if _, err := s.repo.GetByID(form.ID); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrFormNotFound
		}
		return fmt.Errorf("查询表单失败: %w", err)
	}
	if form.Name == "" {
		return ErrFormNameRequired
	}
	if form.Content == "" {
		return ErrFormContentRequired
	}
	return s.repo.Update(form)
}

// DeleteForms 物理删除表单，对标原项目 deleteFormByIds
func (s *FormService) DeleteForms(formIDs []uint) error {
	return s.repo.DeleteByIDs(formIDs)
}

// GetStartFormData 发起流程时的初始表单数据，对标原项目 FlowTaskServiceImpl.flowFormData()
// 按 deployId 查 sys_deploy_form 关联的表单，返回 form_content 解析后的 JSON
func (s *FormService) GetStartFormData(deployID string) (map[string]interface{}, error) {
	// 1. 校验 deployId 非空
	if deployID == "" {
		return nil, ErrDeployIDRequired
	}

	// 2. 按 deployId 查已挂载的表单记录
	df, err := s.deployFormRepo.GetByDeployID(deployID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrFormNotConfigured
		}
		return nil, fmt.Errorf("查询流程表单挂载失败: %w", err)
	}

	// 3. 按表单ID查表单模板
	form, err := s.repo.GetByID(df.FormID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrFormNotFound
		}
		return nil, fmt.Errorf("查询表单失败: %w", err)
	}

	// 4. 解析表单内容为 map（widgetList 数组）
	data, err := parseFormContent(form.Content)
	if err != nil {
		return nil, ErrFormJSONInvalid
	}

	// 5. 返回解析后的表单 JSON
	return data, nil
}

// GetTaskFormData 任务表单回显，对标原项目 FlowTaskServiceImpl.flowTaskForm()
// 历史数据只读保护 + 当前节点新表单合并：历史字段 options.disabled=true，
// 新表单字段追加到历史字段之后，并在流程变量里预置新字段变量为 null
func (s *FormService) GetTaskFormData(taskID string) (map[string]interface{}, error) {
	// 1. 待办使用任务编号，已办流转记录使用活动编号，只回显实例中已提交的表单
	task, err := s.taskRepo.GetTaskByID(taskID)
	history := errors.Is(err, gorm.ErrRecordNotFound)
	var instanceID, formKey string
	if history {
		instanceID, err = s.instRepo.CompletedTaskInstanceID(taskID)
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrTaskNotFound
		}
		if err != nil {
			return nil, fmt.Errorf("查询历史活动失败: %w", err)
		}
	} else if err != nil {
		return nil, fmt.Errorf("查询任务失败: %w", err)
	} else {
		instanceID, formKey = task.ProcessInstanceID, task.FormKey
	}

	// 2. 取流程实例的全部变量
	allVars, err := s.instRepo.GetProcessVariables(instanceID)
	if err != nil {
		return nil, fmt.Errorf("查询流程变量失败: %w", err)
	}
	if allVars == nil {
		allVars = make(map[string]interface{})
	}

	// 3. 解析 formJson 变量（历史表单数据），取不到或解析失败则初始化为空表单
	formJSON := parseFormJSON(allVars["formJson"])
	if formJSON == nil {
		formJSON = map[string]interface{}{"widgetList": []interface{}{}}
	}

	// 4. 取历史字段列表（widgetList）
	oldWidgets := toWidgetSlice(formJSON["widgetList"])
	if history {
		formJSON["widgetList"] = oldWidgets
		values := map[string]interface{}{"formJson": formJSON}
		copySubmittedFields(oldWidgets, allVars, values)
		return values, nil
	}

	// 5. 历史数据只读保护：把每个历史字段的 options.disabled 置为 true
	for _, w := range oldWidgets {
		if wm, ok := w.(map[string]interface{}); ok {
			if opts, ok := wm["options"].(map[string]interface{}); ok {
				opts["disabled"] = true
			}
		}
	}

	// 6. 当前节点绑定了新表单 → 合并到历史字段之后
	if formKey != "" {
		// a. 解析 formKey 为表单ID
		formID, perr := strconv.ParseUint(formKey, 10, 64)
		if perr != nil || formID == 0 {
			return nil, ErrTaskFormKeyEmpty
		}

		// b. 查新表单模板
		newForm, ferr := s.repo.GetByID(uint(formID))
		if ferr != nil {
			if errors.Is(ferr, gorm.ErrRecordNotFound) {
				return nil, ErrFormNotFound
			}
			return nil, fmt.Errorf("查询表单失败: %w", ferr)
		}

		// c. 解析新表单内容，取 widgetList
		newData, derr := parseFormContent(newForm.Content)
		if derr != nil {
			return nil, ErrFormJSONInvalid
		}
		newWidgets := toWidgetSlice(newData["widgetList"])

		// d. 预置新字段变量为 null（图片上传组件兼容，字段ID 作为变量名）
		// 仅预置历史变量中不存在的字段，避免覆盖已填数据
		for _, w := range newWidgets {
			if wm, ok := w.(map[string]interface{}); ok {
				if fid, ok := wm["id"].(string); ok && fid != "" {
					if _, exists := allVars[fid]; !exists {
						allVars[fid] = nil
					}
				}
			}
		}

		// e. 新表单追加到历史字段后面
		oldWidgets = append(oldWidgets, newWidgets...)
	}

	// 7. 合并回 formJson 与 allVars（formJson 键为嵌套 map，前端可直接使用）
	formJSON["widgetList"] = oldWidgets
	allVars["formJson"] = formJSON

	// 8. 返回全部流程变量
	return allVars, nil
}

// copySubmittedFields 已办详情只读取可见表单字段，避免向页面返回流程控制变量
func copySubmittedFields(widgets []interface{}, vars, values map[string]interface{}) {
	for _, raw := range widgets {
		widget, ok := raw.(map[string]interface{})
		if !ok {
			continue
		}
		options, _ := widget["options"].(map[string]interface{})
		if options == nil {
			options = make(map[string]interface{})
			widget["options"] = options
		}
		options["disabled"] = true
		if options["hidden"] == true {
			continue
		}
		if widget["type"] == "card" || widget["category"] == "container" {
			copySubmittedFields(toWidgetSlice(widget["widgetList"]), vars, values)
			continue
		}
		switch widget["type"] {
		case "input", "textarea", "number", "select", "date", "radio", "checkbox":
		default:
			continue
		}
		id, _ := widget["id"].(string)
		switch id {
		case "", "formJson", model.VarNameInitiator, "approval", "approvers", "__proto__", "constructor", "prototype":
			continue
		}
		if value, exists := vars[id]; exists {
			values[id] = value
		}
	}
}

// parseFormContent 解析表单内容字符串为 map，失败返回错误
// 表单内容为前端拖拽设计器生成的 JSON（顶层含 widgetList 数组）
func parseFormContent(content string) (map[string]interface{}, error) {
	var data map[string]interface{}
	if err := json.Unmarshal([]byte(content), &data); err != nil {
		return nil, err
	}
	return data, nil
}

// parseFormJSON 解析流程变量里的 formJson
// 流程变量统一以字符串存储，formJson 存的是 JSON 字符串；非字符串或解析失败返回 nil
func parseFormJSON(raw interface{}) map[string]interface{} {
	s, ok := raw.(string)
	if !ok || s == "" {
		return nil
	}
	var m map[string]interface{}
	if err := json.Unmarshal([]byte(s), &m); err != nil {
		return nil
	}
	return m
}

// toWidgetSlice 把 widgetList 的值转为 []interface{}，类型不对时返回空切片
func toWidgetSlice(v interface{}) []interface{} {
	if list, ok := v.([]interface{}); ok {
		return list
	}
	return []interface{}{}
}
