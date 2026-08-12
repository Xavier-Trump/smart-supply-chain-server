package handler

import (
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/Xavier-Trump/smart-supply-chain-server/internal/model"
	"github.com/Xavier-Trump/smart-supply-chain-server/internal/service"
	"github.com/Xavier-Trump/smart-supply-chain-server/pkg/excel"
	"github.com/Xavier-Trump/smart-supply-chain-server/pkg/response"
	"github.com/Xavier-Trump/smart-supply-chain-server/pkg/utils/conv"
	"github.com/gin-gonic/gin"
)

// FormHandler 动态表单模板请求处理器
type FormHandler struct {
	formSvc *service.FormService
}

// NewFormHandler 创建表单模板处理器
func NewFormHandler(formSvc *service.FormService) *FormHandler {
	return &FormHandler{formSvc: formSvc}
}

// List 处理表单列表分页查询请求，对标原项目 SysFormController.list()
// GET /flowable/form/list
// @Summary 分页查询表单列表
// @Description 按表单名称模糊搜索并分页返回表单模板列表
// @Tags 表单
// @Accept json
// @Produce json
// @Param formName query string false "表单名称模糊搜索"
// @Param pageNum query int false "页码，默认 1" default(1)
// @Param pageSize query int false "每页条数，默认 10" default(10)
// @Success 200 {object} response.PageResult "查询成功"
// @Router /flowable/form/list [get]
// @Security BearerAuth
func (h *FormHandler) List(c *gin.Context) {
	pageNum, err := conv.ParseInt(c.Query("pageNum"), 1)
	if err != nil {
		c.JSON(http.StatusOK, response.Error("pageNum 参数格式错误"))
		return
	}
	pageSize, err := conv.ParseInt(c.Query("pageSize"), 10)
	if err != nil {
		c.JSON(http.StatusOK, response.Error("pageSize 参数格式错误"))
		return
	}

	name := c.Query("formName")

	list, total, err := h.formSvc.ListForms(pageNum, pageSize, name)
	if err != nil {
		log.Printf("[ERROR] 查询表单列表失败: %v", err)
		c.JSON(http.StatusOK, response.Error("系统繁忙，请稍后再试"))
		return
	}

	c.JSON(http.StatusOK, response.Page(total, list))
}

// FormList 返回全部表单（不分页），对标原项目 SysFormController.formList()
// GET /flowable/form/formList
// @Summary 获取全部表单列表
// @Description 不分页返回全部表单模板，按表单名称模糊搜索（发起流程选择表单时使用）
// @Tags 表单
// @Accept json
// @Produce json
// @Param formName query string false "表单名称模糊搜索"
// @Success 200 {object} response.Response "查询成功"
// @Router /flowable/form/formList [get]
// @Security BearerAuth
func (h *FormHandler) FormList(c *gin.Context) {
	name := c.Query("formName")

	list, err := h.formSvc.GetAllForms(name)
	if err != nil {
		log.Printf("[ERROR] 查询全部表单失败: %v", err)
		c.JSON(http.StatusOK, response.Error("系统繁忙，请稍后再试"))
		return
	}

	c.JSON(http.StatusOK, response.Success(list))
}

// GetInfo 返回表单详情，对标原项目 SysFormController.getInfo()
// GET /flowable/form/:formId
// @Summary 查询表单详情
// @Description 按表单ID查询表单模板详情
// @Tags 表单
// @Accept json
// @Produce json
// @Param formId path int true "表单ID"
// @Success 200 {object} response.Response "查询成功"
// @Router /flowable/form/{formId} [get]
// @Security BearerAuth
func (h *FormHandler) GetInfo(c *gin.Context) {
	formID, err := conv.ParseInt64(c.Param("formId"), 0)
	if err != nil {
		c.JSON(http.StatusOK, response.Error("formId 参数格式错误"))
		return
	}

	form, err := h.formSvc.GetFormByID(uint(formID))
	if err != nil {
		if errors.Is(err, service.ErrFormNotFound) {
			c.JSON(http.StatusOK, response.Error(err.Error()))
			return
		}
		log.Printf("[ERROR] 查询表单详情失败: %v", err)
		c.JSON(http.StatusOK, response.Error("系统繁忙，请稍后再试"))
		return
	}

	c.JSON(http.StatusOK, response.Success(form))
}

// Add 处理新增表单请求，对标原项目 SysFormController.add()
// POST /flowable/form
// @Summary 新增表单模板
// @Description 新增动态表单模板，formContent 为前端拖拽设计器生成的 JSON 定义
// @Tags 表单
// @Accept json
// @Produce json
// @Param body body object true "表单请求体" SchemaExample({"formName":"请假申请单","formContent":"{\"widgetList\":[]}"})
// @Success 200 {object} response.Response "操作成功"
// @Router /flowable/form [post]
// @Security BearerAuth
func (h *FormHandler) Add(c *gin.Context) {
	var body struct {
		Name    string `json:"formName"`    // 表单名称
		Content string `json:"formContent"` // 表单内容（JSON 格式 widgetList）
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusOK, response.Error("请求参数格式错误"))
		return
	}

	form := &model.Form{
		Name:    body.Name,
		Content: body.Content,
	}

	err := h.formSvc.CreateForm(form)
	if err != nil {
		if errors.Is(err, service.ErrFormNameRequired) || errors.Is(err, service.ErrFormContentRequired) {
			c.JSON(http.StatusOK, response.Error(err.Error()))
			return
		}
		log.Printf("[ERROR] 新增表单失败: %v", err)
		c.JSON(http.StatusOK, response.Error("系统繁忙，请稍后再试"))
		return
	}

	c.JSON(http.StatusOK, response.Success(nil))
}

// Edit 处理编辑表单请求，对标原项目 SysFormController.edit()
// PUT /flowable/form
// @Summary 编辑表单模板
// @Description 按表单ID编辑动态表单模板
// @Tags 表单
// @Accept json
// @Produce json
// @Param body body object true "表单请求体" SchemaExample({"formId":1,"formName":"请假申请单","formContent":"{\"widgetList\":[]}"})
// @Success 200 {object} response.Response "操作成功"
// @Router /flowable/form [put]
// @Security BearerAuth
func (h *FormHandler) Edit(c *gin.Context) {
	var body struct {
		ID      uint   `json:"formId"`      // 表单ID
		Name    string `json:"formName"`    // 表单名称
		Content string `json:"formContent"` // 表单内容（JSON 格式 widgetList）
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusOK, response.Error("请求参数格式错误"))
		return
	}
	if body.ID == 0 {
		c.JSON(http.StatusOK, response.Error("formId 参数格式错误"))
		return
	}

	form := &model.Form{
		ID:      body.ID,
		Name:    body.Name,
		Content: body.Content,
	}

	err := h.formSvc.UpdateForm(form)
	if err != nil {
		if errors.Is(err, service.ErrFormNotFound) || errors.Is(err, service.ErrFormNameRequired) || errors.Is(err, service.ErrFormContentRequired) {
			c.JSON(http.StatusOK, response.Error(err.Error()))
			return
		}
		log.Printf("[ERROR] 编辑表单失败: %v", err)
		c.JSON(http.StatusOK, response.Error("系统繁忙，请稍后再试"))
		return
	}

	c.JSON(http.StatusOK, response.Success(nil))
}

// Remove 处理物理删除表单请求，对标原项目 SysFormController.remove()
// DELETE /flowable/form/:formIds
// @Summary 删除表单模板
// @Description 按表单ID删除表单模板，支持逗号分隔批量删除
// @Tags 表单
// @Accept json
// @Produce json
// @Param formIds path string true "表单ID（多个用逗号分隔）"
// @Success 200 {object} response.Response "删除成功"
// @Router /flowable/form/{formIds} [delete]
// @Security BearerAuth
func (h *FormHandler) Remove(c *gin.Context) {
	formIDsStr := c.Param("formIds")

	var formIDs []uint
	for _, s := range strings.Split(formIDsStr, ",") {
		s = strings.TrimSpace(s)
		if s == "" {
			continue
		}
		id, err := conv.ParseInt64(s, 0)
		if err != nil {
			c.JSON(http.StatusOK, response.Error("formIds 参数格式错误"))
			return
		}
		formIDs = append(formIDs, uint(id))
	}

	if len(formIDs) == 0 {
		c.JSON(http.StatusOK, response.Error("formIds 参数格式错误"))
		return
	}

	err := h.formSvc.DeleteForms(formIDs)
	if err != nil {
		log.Printf("[ERROR] 删除表单失败: %v", err)
		c.JSON(http.StatusOK, response.Error("系统繁忙，请稍后再试"))
		return
	}

	c.JSON(http.StatusOK, response.Success(nil))
}

// Export 处理表单数据导出请求，对标原项目 SysFormController.export()
// POST /flowable/form/export
// @Summary 导出表单模板
// @Description 按表单名称过滤并导出全部表单模板为 Excel 文件
// @Tags 表单
// @Accept json
// @Produce json
// @Param formName query string false "表单名称模糊搜索"
// @Success 200 {object} response.Response "导出成功"
// @Router /flowable/form/export [post]
// @Security BearerAuth
func (h *FormHandler) Export(c *gin.Context) {
	name := c.Query("formName")

	forms, err := h.formSvc.GetAllForms(name)
	if err != nil {
		log.Printf("[ERROR] 导出表单数据失败: %v", err)
		c.JSON(http.StatusOK, response.Error("系统繁忙，请稍后再试"))
		return
	}

	headers := []string{"表单ID", "表单名称", "表单内容", "创建时间"}
	rows := make([][]string, 0, len(forms))
	for _, form := range forms {
		row := []string{
			strconv.FormatUint(uint64(form.ID), 10),
			form.Name,
			form.Content,
			formatFormTime(form.CreateTime),
		}
		rows = append(rows, row)
	}

	data, err := excel.ExportExcel(headers, rows, "表单数据")
	if err != nil {
		log.Printf("[ERROR] 导出Excel失败: %v", err)
		c.JSON(http.StatusOK, response.Error("系统繁忙，请稍后再试"))
		return
	}

	c.Header("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	c.Header("Content-Disposition", "attachment; filename=表单数据.xlsx")
	c.Header("Content-Transfer-Encoding", "binary")
	c.Data(http.StatusOK, "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", data)
}

// formatFormTime 将时间指针转为字符串
func formatFormTime(t *time.Time) string {
	if t == nil {
		return ""
	}
	return t.Format("2006-01-02 15:04:05")
}

// GetStartFormData 发起流程时获取初始表单数据
// GET /flowable/form/startFormData
// 对标原项目 FlowTaskController.flowFormData()
// @Summary 获取发起流程时的表单数据
// @Description 按流程定义ID（deployId）返回其挂载的初始表单内容 JSON
// @Tags 表单
// @Accept json
// @Produce json
// @Param deployId query string true "流程定义ID（deployId）"
// @Success 200 {object} response.Response "查询成功"
// @Router /flowable/form/startFormData [get]
// @Security BearerAuth
func (h *FormHandler) GetStartFormData(c *gin.Context) {
	deployID := c.Query("deployId")
	if deployID == "" {
		c.JSON(http.StatusOK, response.Error("deployId 不能为空"))
		return
	}

	data, err := h.formSvc.GetStartFormData(deployID)
	if err != nil {
		if errors.Is(err, service.ErrFormNotConfigured) || errors.Is(err, service.ErrFormNotFound) || errors.Is(err, service.ErrFormJSONInvalid) || errors.Is(err, service.ErrDeployIDRequired) {
			c.JSON(http.StatusOK, response.Error(err.Error()))
			return
		}
		log.Printf("[ERROR] 获取发起流程表单数据失败: %v", err)
		c.JSON(http.StatusOK, response.Error("系统繁忙，请稍后再试"))
		return
	}

	c.JSON(http.StatusOK, response.Success(data))
}

// GetTaskFormData 审批时获取任务表单回显数据
// GET /flowable/form/taskFormData
// 对标原项目 FlowTaskController.flowTaskForm()
// @Summary 获取任务表单回显数据
// @Description 按任务ID返回流程变量：历史字段只读（disabled=true） + 当前节点新表单字段合并
// @Tags 表单
// @Accept json
// @Produce json
// @Param taskId query string true "任务ID"
// @Success 200 {object} response.Response "查询成功"
// @Router /flowable/form/taskFormData [get]
// @Security BearerAuth
func (h *FormHandler) GetTaskFormData(c *gin.Context) {
	taskID := c.Query("taskId")
	if taskID == "" {
		c.JSON(http.StatusOK, response.Error("taskId 不能为空"))
		return
	}

	data, err := h.formSvc.GetTaskFormData(taskID)
	if err != nil {
		if errors.Is(err, service.ErrTaskNotFound) {
			c.JSON(http.StatusOK, response.Warn("任务不存在或已被处理"))
			return
		}
		if errors.Is(err, service.ErrTaskFormKeyEmpty) || errors.Is(err, service.ErrFormNotFound) || errors.Is(err, service.ErrFormJSONInvalid) {
			c.JSON(http.StatusOK, response.Error(err.Error()))
			return
		}
		log.Printf("[ERROR] 获取任务表单回显数据失败: %v", err)
		c.JSON(http.StatusOK, response.Error("系统繁忙，请稍后再试"))
		return
	}

	c.JSON(http.StatusOK, response.Success(data))
}
