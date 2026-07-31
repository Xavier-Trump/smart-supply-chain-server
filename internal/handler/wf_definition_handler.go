package handler

import (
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
	if _, err := f.Read(buf); err != nil {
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
		// 区分错误类型
		if err == service.ErrInvalidBPMNXML {
			c.JSON(http.StatusOK, response.Warn(err.Error()))
			return
		}
		c.JSON(http.StatusOK, response.Error(err.Error()))
		return
	}

	c.JSON(http.StatusOK, response.SuccessWithMsg("导入成功", pd))
}

// ImportJSON 通过 JSON 导入 BPMN 流程定义（前端设计器直接提交 XML 字符串）
// POST /flowable/definition/import/json
// 对标原项目 FlowDefinitionController.save()（前端设计器保存 XML）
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
		if err == service.ErrInvalidBPMNXML {
			c.JSON(http.StatusOK, response.Warn(err.Error()))
			return
		}
		c.JSON(http.StatusOK, response.Error(err.Error()))
		return
	}

	c.JSON(http.StatusOK, response.SuccessWithMsg("保存成功", pd))
}

// ReadXML 读取流程定义的 BPMN XML 内容
// GET /flowable/definition/read/xml/:id
// 对标原项目 FlowDefinitionController.readXml()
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
func (h *WfDefinitionHandler) GetInfo(c *gin.Context) {
	id := c.Param("id")
	pd, err := h.svc.GetByID(id)
	if err != nil {
		c.JSON(http.StatusOK, response.Error("流程定义不存在"))
		return
	}
	c.JSON(http.StatusOK, response.Success(pd))
}

// Remove 删除流程定义（按部署ID级联删除）
// DELETE /flowable/definition/:deploymentIDs
// 对标原项目 FlowDefinitionController.delete()
func (h *WfDefinitionHandler) Remove(c *gin.Context) {
	deployIDs := c.Param("deploymentIDs")
	if deployIDs == "" {
		c.JSON(http.StatusOK, response.Error("请选择要删除的流程定义"))
		return
	}

	// 支持批量删除（逗号分隔）
	ids := splitIDs(deployIDs)
	for _, id := range ids {
		if err := h.svc.Delete(id); err != nil {
			c.JSON(http.StatusOK, response.Error("删除失败: " + err.Error()))
			return
		}
	}
	c.JSON(http.StatusOK, response.Success(nil))
}

// UpdateState 设置流程定义状态（激活/挂起）
// PUT /flowable/definition/updateState
// 对标原项目 FlowDefinitionController.updateState()
func (h *WfDefinitionHandler) UpdateState(c *gin.Context) {
	var body struct {
		ID           string `json:"id" binding:"required"`           // 流程定义ID
		SuspensionState int `json:"suspensionState"`                 // 1=激活 2=挂起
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
