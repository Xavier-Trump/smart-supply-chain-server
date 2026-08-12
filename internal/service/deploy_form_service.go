package service

import (
	"errors"
	"fmt"

	"github.com/Xavier-Trump/smart-supply-chain-server/internal/model"
	"github.com/Xavier-Trump/smart-supply-chain-server/internal/repository"
	"gorm.io/gorm"
)

// ErrFormAlreadyDeployed 该流程已挂载其他表单
var ErrFormAlreadyDeployed = errors.New("该流程已挂载表单")

// ErrFormIDRequired formId 不能为空
var ErrFormIDRequired = errors.New("formId 不能为空")

// ErrDeployIDRequired deployId 不能为空
var ErrDeployIDRequired = errors.New("deployId 不能为空")

// DeployFormService 表单挂载关联业务服务
type DeployFormService struct {
	dfRepo    *repository.DeployFormRepo
	formRepo  *repository.FormRepo
	wfDefRepo *repository.WfDefinitionRepo
}

// NewDeployFormService 创建表单挂载服务
func NewDeployFormService(dfRepo *repository.DeployFormRepo, formRepo *repository.FormRepo, wfDefRepo *repository.WfDefinitionRepo) *DeployFormService {
	return &DeployFormService{dfRepo: dfRepo, formRepo: formRepo, wfDefRepo: wfDefRepo}
}

// AddDeployForm 挂载表单到流程，对标原项目 SysDeployFormServiceImpl.insertSysDeployForm
// 幂等：同一流程重复挂载同一表单直接返回已存在记录，挂载其他表单则报错
func (s *DeployFormService) AddDeployForm(formID uint, deployID string) (*model.DeployForm, error) {
	if formID == 0 {
		return nil, ErrFormIDRequired
	}
	if deployID == "" {
		return nil, ErrDeployIDRequired
	}

	// 校验表单存在
	if _, err := s.formRepo.GetByID(formID); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrFormNotFound
		}
		return nil, fmt.Errorf("查询表单失败: %w", err)
	}

	// 校验流程定义存在（deployId 对应 wf_process_definition 表的 id）
	if _, err := s.wfDefRepo.GetProcessDefinitionByID(deployID); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrProcessDefinitionNotFound
		}
		return nil, fmt.Errorf("查询流程定义失败: %w", err)
	}

	// 幂等判断：按 deployId 查已有挂载
	existing, err := s.dfRepo.GetByDeployID(deployID)
	if err == nil {
		// 已存在挂载记录
		if existing.FormID == formID {
			// 挂载同一表单，直接返回已存在记录（对标原项目 return 1）
			return existing, nil
		}
		return nil, ErrFormAlreadyDeployed
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, fmt.Errorf("查询表单挂载失败: %w", err)
	}

	// 插入新挂载记录
	df := &model.DeployForm{
		FormID:   formID,
		DeployID: deployID,
	}
	if err := s.dfRepo.Insert(df); err != nil {
		return nil, fmt.Errorf("挂载表单失败: %w", err)
	}
	return df, nil
}
