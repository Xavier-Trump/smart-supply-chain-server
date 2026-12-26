package handler

import (
	"errors"
	"io"
	"log"
	"net/http"

	"github.com/Xavier-Trump/smart-supply-chain-server/internal/model"
	"github.com/Xavier-Trump/smart-supply-chain-server/internal/service"
	"github.com/Xavier-Trump/smart-supply-chain-server/pkg/response"

	"github.com/gin-gonic/gin"
)

// WfDefinitionHandler 流程定义 HTTP 处理器
// 对标原项目 FlowDefinitionController
type WfDefinitionHandler struct {
	svc *service.WfDefinitionService
}

// NewWfDefinitionHandler 创建流程定义处理器
func NewWfDefinitionHandler(svc *service.WfDefinitionService) *WfDefinitionHandler {
	return &WfDefinitionHandler{svc: svc}
}

// ImportFile 导入 BPMN 流程定义文件
// POST /flowable/definition/import
// 对标原项目 FlowDefinitionController.importFile()
// @Summary 导入 BPMN 流程定义文件
// @Description 上传 .bpmn 文件部署流程定义，文件名去除 .bpmn 后缀作为部署名称
// @Tags 流程定义
// @Accept multipart/form-data
// @Produce json
// @Param file formData file true "BPMN 流程定义文件（.bpmn）"
// @Success 200 {object} response.Response "导入成功，data 为流程定义详情"
// @Failure 400 {object} response.Response "请求参数错误"
// @Router /flowable/definition/import [post]
// @Security BearerAuth
func (h *WfDefinitionHandler) ImportFile(c *gin.Context) {
	// 接收 multipart/form-data 文件上传
	file, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusOK, response.Error("请选择要上传的 BPMN 文件"))
		return
	}

	// 读取文件内容
	f, err := file.Open()
	if err != nil {
		c.JSON(http.StatusOK, response.Error("无法读取上传文件"))
		return
	}
	defer f.Close()

	buf := make([]byte, file.Size)
	if _, err := io.ReadFull(f, buf); err != nil {
		c.JSON(http.StatusOK, response.Error("读取文件内容失败"))
		return
	}
	bpmnXML := string(buf)

	// 文件名去掉 .bpmn 后缀作为部署名称
	name := file.Filename
	if len(name) > 5 && name[len(name)-5:] == ".bpmn" {
		name = name[:len(name)-5]
	}

	pd, err := h.svc.ImportFile(name, bpmnXML)
	if err != nil {
		respondImportError(c, err)
		return
	}

	c.JSON(http.StatusOK, response.SuccessWithMsg("导入成功", pd))
}

// ImportJSON 通过 JSON 导入 BPMN 流程定义（前端设计器直接提交 XML 字符串）
// POST /flowable/definition/import/json
// 对标原项目 FlowDefinitionController.save()（前端设计器保存 XML）
// @Summary 通过 JSON 导入流程定义
// @Description 前端流程设计器保存，提交流程名称与 BPMN XML 字符串
// @Tags 流程定义
// @Accept json
// @Produce json
// @Param body body object true "流程定义保存请求体" SchemaExample({"name":"请假流程","xml":"<definitions>...</definitions>"})
// @Success 200 {object} response.Response "保存成功，data 为流程定义详情"
// @Router /flowable/definition/import/json [post]
// @Security BearerAuth
func (h *WfDefinitionHandler) ImportJSON(c *gin.Context) {
	var body struct {
		Name string `json:"name"` // 流程名称
		XML  string `json:"xml"`  // BPMN XML 字符串
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusOK, response.Error("参数格式错误"))
		return
	}
	if body.XML == "" {
		c.JSON(http.StatusOK, response.Error("BPMN XML 不能为空"))
		return
	}

	pd, err := h.svc.ImportFile(body.Name, body.XML)
	if err != nil {
		respondImportError(c, err)
		return
	}

	c.JSON(http.StatusOK, response.SuccessWithMsg("保存成功", pd))
}

// respondImportError 文件和 JSON 导入使用相同的校验提示
func respondImportError(c *gin.Context, err error) {
	if errors.Is(err, service.ErrInvalidBPMNXML) {
		c.JSON(http.StatusOK, response.Warn(err.Error()))
		return
	}
	log.Printf("[ERROR] 导入流程定义失败: %v", err)
	c.JSON(http.StatusOK, response.Error("系统繁忙，请稍后再试"))
}

// ReadXML 读取流程定义的 BPMN XML 内容
// GET /flowable/definition/read/xml/:id
// 对标原项目 FlowDefinitionController.readXml()
// @Summary 读取流程定义 BPMN XML
// @Description 按流程定义ID返回 BPMN XML 内容（data 为字符串）
// @Tags 流程定义
// @Produce json
// @Param id path string true "流程定义ID"
// @Success 200 {object} response.Response "查询成功，data 为 BPMN XML 字符串"
// @Router /flowable/definition/read/xml/{id} [get]
// @Security BearerAuth
func (h *WfDefinitionHandler) ReadXML(c *gin.Context) {
	id := c.Param("id")
	pd, err := h.svc.ReadXML(id)
	if err != nil {
		c.JSON(http.StatusOK, response.Error("流程定义不存在"))
		return
	}
	c.JSON(http.StatusOK, response.SuccessWithMsg("", pd.BPMNXML))
}

// List 分页查询流程定义列表
// GET /flowable/definition/list
// 对标原项目 FlowDefinitionController.list()
// @Summary 分页查询流程定义列表
// @Description 支持关键字模糊搜索，返回分页数据（rows 为流程定义数组）
// @Tags 流程定义
// @Produce json
// @Param keyword query string false "关键字（流程名称或标识）"
// @Param pageNum query int false "页码，默认 1" default(1)
// @Param pageSize query int false "每页条数，默认 10" default(10)
// @Success 200 {object} response.PageResult "查询成功"
// @Router /flowable/definition/list [get]
// @Security BearerAuth
func (h *WfDefinitionHandler) List(c *gin.Context) {
	keyword := c.Query("keyword")
	page := parseIntParam(c, "pageNum", 1)
	pageSize := parseIntParam(c, "pageSize", 10)

	list, total, err := h.svc.List(keyword, page, pageSize)
	if err != nil {
		c.JSON(http.StatusOK, response.Error("查询流程定义列表失败"))
		return
	}

	c.JSON(http.StatusOK, response.Page(total, list))
}

// GetInfo 查询流程定义详情
// GET /flowable/definition/:id
// @Summary 查询流程定义详情
// @Description 按流程定义ID查询详情
// @Tags 流程定义
// @Produce json
// @Param id path string true "流程定义ID"
// @Success 200 {object} response.Response "查询成功"
// @Router /flowable/definition/{id} [get]
// @Security BearerAuth
func (h *WfDefinitionHandler) GetInfo(c *gin.Context) {
	id := c.Param("id")
	pd, err := h.svc.GetByID(id)
	if err != nil {
		c.JSON(http.StatusOK, response.Error("流程定义不存在"))
		return
	}
	c.JSON(http.StatusOK, response.Success(pd))
}

// Remove 按部署 ID 删除未使用的流程定义
// DELETE /flowable/definition/:deploymentIDs
// 对标原项目 FlowDefinitionController.delete()
// @Summary 删除流程定义
// @Description 按部署ID批量删除流程定义及表单关联，多个ID用逗号分隔，已有实例时整批取消删除
// @Tags 流程定义
// @Produce json
// @Param deploymentIDs path string true "部署ID（多个用逗号分隔）"
// @Success 200 {object} response.Response "删除成功"
// @Router /flowable/definition/{deploymentIDs} [delete]
// @Security BearerAuth
func (h *WfDefinitionHandler) Remove(c *gin.Context) {
	ids := splitIDs(c.Param("deploymentIDs"))
	if len(ids) == 0 {
		c.JSON(http.StatusOK, response.Error("请选择要删除的流程定义"))
		return
	}

	if err := h.svc.DeleteBatch(ids); err != nil {
		if errors.Is(err, service.ErrDefinitionInUse) {
			c.JSON(http.StatusOK, response.Error(err.Error()))
		} else {
			log.Printf("[ERROR] 删除流程定义失败: %v", err)
			c.JSON(http.StatusOK, response.Error("系统繁忙，请稍后再试"))
		}
		return
	}
	c.JSON(http.StatusOK, response.Success(nil))
}

// UpdateState 设置流程定义状态（激活/挂起）
// PUT /flowable/definition/updateState
// 对标原项目 FlowDefinitionController.updateState()
// @Summary 设置流程定义状态
// @Description 激活（1）或挂起（2）流程定义，挂起后不可发起新流程
// @Tags 流程定义
// @Accept json
// @Produce json
// @Param body body object true "状态更新请求体" SchemaExample({"id":"procdef_xxx","suspensionState":2})
// @Success 200 {object} response.Response "操作成功"
// @Router /flowable/definition/updateState [put]
// @Security BearerAuth
func (h *WfDefinitionHandler) UpdateState(c *gin.Context) {
	var body struct {
		ID              string `json:"id" binding:"required"` // 流程定义ID
		SuspensionState int    `json:"suspensionState"`       // 1=激活 2=挂起
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusOK, response.Error("参数格式错误"))
		return
	}

	// 校验状态值
	if body.SuspensionState != model.ProcessStatusActive && body.SuspensionState != model.ProcessStatusSuspended {
		c.JSON(http.StatusOK, response.Error("状态值无效，必须为 1(激活) 或 2(挂起)"))
		return
	}

	if err := h.svc.UpdateStatus(body.ID, body.SuspensionState); err != nil {
		c.JSON(http.StatusOK, response.Error("操作失败: "+err.Error()))
		return
	}
	c.JSON(http.StatusOK, response.Success(nil))
}

// VersionHistory 查询流程定义的所有历史版本
// GET /flowable/definition/versions/:key
// @Summary 查询流程定义版本历史
// @Description 按流程标识Key查询所有历史版本（含最新版，按版本号倒序）
// @Tags 流程定义
// @Produce json
// @Param key path string true "流程标识Key"
// @Success 200 {object} response.Response "查询成功"
// @Router /flowable/definition/versions/{key} [get]
// @Security BearerAuth
func (h *WfDefinitionHandler) VersionHistory(c *gin.Context) {
	key := c.Param("key")
	if key == "" {
		c.JSON(http.StatusOK, response.Error("流程标识不能为空"))
		return
	}

	versions, err := h.svc.GetByKey(key)
	if err != nil {
		c.JSON(http.StatusOK, response.Error("查询版本历史失败"))
		return
	}

	c.JSON(http.StatusOK, response.Success(versions))
}

// ActiveList 获取所有激活状态流程定义（发起流程时的下拉选项）
// GET /flowable/definition/activeList
// @Summary 获取激活状态的流程定义列表
// @Description 发起流程时的下拉选项，返回所有激活的流程定义及版本号
// @Tags 流程定义
// @Produce json
// @Success 200 {object} response.Response "查询成功"
// @Router /flowable/definition/activeList [get]
// @Security BearerAuth
func (h *WfDefinitionHandler) ActiveList(c *gin.Context) {
	list, err := h.svc.GetActiveList()
	if err != nil {
		c.JSON(http.StatusOK, response.Error("查询可用流程定义列表失败"))
		return
	}
	c.JSON(http.StatusOK, response.Success(list))
}

// ReadImage 读取流程图（空图占位）
// GET /flowable/definition/readImage/:id
// 对标原项目 FlowDefinitionController.readImage()
// 当前返回空图占位，后续 Day 17 由前端 Vue Flow 渲染高亮
// @Summary 读取流程图
// @Description 当前返回空图占位，后续由前端 Vue Flow 渲染高亮流程图
// @Tags 流程定义
// @Produce json
// @Param id path string true "流程定义ID"
// @Success 200 {object} response.Response "查询成功"
// @Router /flowable/definition/readImage/{id} [get]
// @Security BearerAuth
func (h *WfDefinitionHandler) ReadImage(c *gin.Context) {
	// 确认流程定义存在
	id := c.Param("id")
	if _, err := h.svc.GetByID(id); err != nil {
		c.JSON(http.StatusOK, response.Error("流程定义不存在"))
		return
	}
	// 返回空图 URL 占位——后续前端用 Vue Flow 渲染
	c.JSON(http.StatusOK, response.SuccessWithMsg("", map[string]string{
		"imageUrl": "",
		"tip":      "流程图将在前端通过 Vue Flow 渲染，后端仅返回节点状态数据",
	}))
}

// parseIntParam 从查询参数中解析整数，失败返回默认值
func parseIntParam(c *gin.Context, key string, defaultVal int) int {
	val := c.Query(key)
	if val == "" {
		return defaultVal
	}
	n := 0
	for _, ch := range val {
		if ch < '0' || ch > '9' {
			return defaultVal
		}
		n = n*10 + int(ch-'0')
	}
	if n <= 0 {
		return defaultVal
	}
	return n
}

// splitIDs 将逗号分隔的 ID 字符串拆分
func splitIDs(s string) []string {
	var result []string
	start := 0
	for i := 0; i < len(s); i++ {
		if s[i] == ',' {
			if i > start {
				result = append(result, s[start:i])
			}
			start = i + 1
		}
	}
	if start < len(s) {
		result = append(result, s[start:])
	}
	return result
}
