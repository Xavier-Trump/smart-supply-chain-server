package handler

import (
	"errors"
	"log"
	"net/http"

	"github.com/Xavier-Trump/smart-supply-chain-server/internal/service"
	"github.com/Xavier-Trump/smart-supply-chain-server/pkg/response"
	"github.com/gin-gonic/gin"
)

// DeployFormHandler 表单挂载关联请求处理器
type DeployFormHandler struct {
	deployFormSvc *service.DeployFormService
}

// NewDeployFormHandler 创建表单挂载处理器
func NewDeployFormHandler(deployFormSvc *service.DeployFormService) *DeployFormHandler {
	return &DeployFormHandler{deployFormSvc: deployFormSvc}
}

// AddDeployForm 处理挂载表单到流程请求，对标原项目 SysDeployFormController.addDeployForm()
// POST /flowable/form/addDeployForm
// @Summary 挂载表单到流程
// @Description 幂等挂载，同一流程重复挂载同一表单直接返回成功
// @Tags 表单
// @Accept json
// @Produce json
// @Param body body object true "挂载请求体" SchemaExample({"formId":1,"deployId":"leave:1:xxxxxx"})
// @Success 200 {object} response.Response "挂载成功"
// @Router /flowable/form/addDeployForm [post]
// @Security BearerAuth
func (h *DeployFormHandler) AddDeployForm(c *gin.Context) {
	var body struct {
		FormID   uint   `json:"formId"`   // 表单ID
		DeployID string `json:"deployId"` // 流程定义ID
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusOK, response.Error("参数格式错误"))
		return
	}

	df, err := h.deployFormSvc.AddDeployForm(body.FormID, body.DeployID)
	if err != nil {
		if errors.Is(err, service.ErrFormIDRequired) ||
			errors.Is(err, service.ErrDeployIDRequired) ||
			errors.Is(err, service.ErrFormNotFound) ||
			errors.Is(err, service.ErrProcessDefinitionNotFound) ||
			errors.Is(err, service.ErrFormAlreadyDeployed) {
			c.JSON(http.StatusOK, response.Error(err.Error()))
			return
		}
		log.Printf("[ERROR] 挂载表单到流程失败: %v", err)
		c.JSON(http.StatusOK, response.Error("系统繁忙，请稍后再试"))
		return
	}

	c.JSON(http.StatusOK, response.SuccessWithMsg("挂载成功", df))
}
