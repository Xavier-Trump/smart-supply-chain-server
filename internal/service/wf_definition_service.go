package service

import (
	"crypto/md5"
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/Xavier-Trump/smart-supply-chain-server/internal/bpmn"
	"github.com/Xavier-Trump/smart-supply-chain-server/internal/model"
	"github.com/Xavier-Trump/smart-supply-chain-server/internal/repository"
	"github.com/google/uuid"
)

// 流程定义相关的业务哨兵错误
var (
	ErrProcessDefinitionNotFound = errors.New("流程定义不存在")
	ErrDefinitionInUse           = repository.ErrDefinitionInUse
	ErrProcessKeyDuplicate       = errors.New("流程标识已存在")
	ErrInvalidBPMNXML            = errors.New("BPMN XML 格式无效")
)

// WfDefinitionService 流程定义业务服务
// 对标原项目 FlowDefinitionServiceImpl
type WfDefinitionService struct {
	repo *repository.WfDefinitionRepo
}

// NewWfDefinitionService 创建流程定义服务
func NewWfDefinitionService(repo *repository.WfDefinitionRepo) *WfDefinitionService {
	return &WfDefinitionService{repo: repo}
}

// ImportFile 导入 BPMN 流程定义文件
// 对标原项目 FlowDefinitionServiceImpl.importFile(name, category, inputStream)
//
// 业务流程：
//  1. 解析 BPMN XML，提取 Process ID → 生成 Process Key
//  2. 查重——同 Key 已有相同 XML 则跳过（幂等）
//  3. 创建部署记录 → 分配版本号 → 保存流程定义
//
// 返回导入后生成的流程定义记录
func (s *WfDefinitionService) ImportFile(name string, bpmnXML string) (*model.ProcessDefinition, error) {
	// 1. 解析 BPMN XML，验证格式并提取流程标识
	bpmnModel, err := bpmn.Parse(bpmnXML)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidBPMNXML, err)
	}

	// Process ID 作为流程 Key（对标原项目 BPMN definition key）
	processKey := bpmnModel.ProcessID
	if processKey == "" {
		return nil, fmt.Errorf("%w: <process> 元素缺少 id 属性", ErrInvalidBPMNXML)
	}

	// 若没有配置流程名称则不传或回退为 process key
	processName := bpmnModel.ProcessName
	if processName == "" {
		processName = name
	}
	if processName == "" {
		processName = processKey
	}

	// 2. 查重——同一 Key 下，相同 XML 内容（MD5）已导入则跳过，实现幂等
	hash := md5.Sum([]byte(bpmnXML))
	hashStr := fmt.Sprintf("%x", hash)
	existing, _ := s.repo.GetProcessDefinitionByKey(processKey)
	if existing != nil && existing.BPMNXML != "" {
		existingHash := fmt.Sprintf("%x", md5.Sum([]byte(existing.BPMNXML)))
		if existingHash == hashStr {
			log.Printf("[INFO] 流程定义 %s 未变更，跳过导入", processKey)
			return existing, nil
		}
	}

	// 3. 创建部署记录
	deployID := fmt.Sprintf("deploy_%s_%d", processKey, time.Now().UnixMilli())
	deployment := &model.Deployment{
		ID:         deployID,
		Name:       name,
		DeployTime: timePtr(time.Now()),
	}
	if err := s.repo.SaveDeployment(deployment); err != nil {
		return nil, fmt.Errorf("保存部署记录失败: %w", err)
	}

	// 4. 分配版本号（自动递增）
	version := s.repo.GetMaxVersionByKey(processKey) + 1

	// 5. 生成流程定义 ID 并保存
	// 格式: <processKey>:<version>:<uuid8>（对标 Flowable 的 procDefId 格式）
	procDefID := fmt.Sprintf("%s:%d:%s", processKey, version, uuid.New().String()[:8])

	pd := &model.ProcessDefinition{
		ID:           procDefID,
		Key:          processKey,
		Name:         processName,
		Version:      version,
		DeploymentID: deployID,
		BPMNXML:      bpmnXML,
		Status:       model.ProcessStatusActive,
	}
	if err := s.repo.SaveProcessDefinition(pd); err != nil {
		return nil, fmt.Errorf("保存流程定义失败: %w", err)
	}

	log.Printf("[INFO] 流程定义导入成功: id=%s, key=%s, version=%d, name=%s",
		procDefID, processKey, version, processName)
	return pd, nil
}

// ReadXML 读取流程定义的 BPMN XML 内容
// 对标原项目 FlowDefinitionServiceImpl.readXml(deployId)
func (s *WfDefinitionService) ReadXML(id string) (*model.ProcessDefinition, error) {
	pd, err := s.repo.GetProcessDefinitionByID(id)
	if err != nil {
		return nil, ErrProcessDefinitionNotFound
	}
	return pd, nil
}

// List 分页查询流程定义列表
func (s *WfDefinitionService) List(keyword string, page, pageSize int) ([]model.ProcessDefinition, int64, error) {
	return s.repo.ListProcessDefinitions(keyword, page, pageSize)
}

// Delete 删除未使用的流程定义
func (s *WfDefinitionService) Delete(deploymentID string) error {
	return s.repo.DeleteProcessDefinitionByDeploymentID(deploymentID)
}

// DeleteBatch 按部署 ID 批量删除未使用的流程定义
func (s *WfDefinitionService) DeleteBatch(deploymentIDs []string) error {
	return s.repo.DeleteDeployments(deploymentIDs)
}

// UpdateStatus 设置流程定义状态（1=激活, 2=挂起）
// 对标原项目 FlowDefinitionController.updateState / updateProcDefState
func (s *WfDefinitionService) UpdateStatus(id string, status int) error {
	pd, err := s.repo.GetProcessDefinitionByID(id)
	if err != nil {
		return ErrProcessDefinitionNotFound
	}
	_ = pd // 确认存在
	return s.repo.UpdateProcessDefinitionStatus(id, status)
}

// GetByID 按 ID 查询流程定义
func (s *WfDefinitionService) GetByID(id string) (*model.ProcessDefinition, error) {
	return s.repo.GetProcessDefinitionByID(id)
}

// GetByKey 按 Key 查询该流程定义的所有历史版本
func (s *WfDefinitionService) GetByKey(key string) ([]model.ProcessDefinition, error) {
	return s.repo.GetProcessDefinitionsByKey(key)
}

// GetActiveList 获取所有激活状态流程定义（用于发起流程时的下拉选项）
func (s *WfDefinitionService) GetActiveList() ([]model.ProcessDefinition, error) {
	return s.repo.GetActiveProcessDefinitions()
}

// timePtr 返回 time.Time 指针（Helper）
func timePtr(t time.Time) *time.Time {
	return &t
}
