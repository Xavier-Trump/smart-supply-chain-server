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
	"github.com/Xavier-Trump/smart-supply-chain-server/pkg/excel"
	"github.com/Xavier-Trump/smart-supply-chain-server/pkg/response"
	"github.com/Xavier-Trump/smart-supply-chain-server/pkg/utils/conv"
	"github.com/gin-gonic/gin"
)

// DictTypeHandler 字典类型管理请求处理器
type DictTypeHandler struct {
	dictSvc *service.DictService
}

// NewDictTypeHandler 创建字典类型管理处理器
func NewDictTypeHandler(dictSvc *service.DictService) *DictTypeHandler {
	return &DictTypeHandler{dictSvc: dictSvc}
}

// List 处理字典类型分页查询请求，对标原项目 SysDictTypeController.list()
// GET /system/dict/type/list
// @Summary 分页查询字典类型列表
// @Description 按字典名称、字典类型模糊搜索，按状态精确过滤并分页返回
// @Tags 字典
// @Accept json
// @Produce json
// @Param dictName query string false "字典名称模糊搜索"
// @Param dictType query string false "字典类型模糊搜索"
// @Param status query string false "状态 0正常 1停用"
// @Param pageNum query int false "页码，默认 1" default(1)
// @Param pageSize query int false "每页条数，默认 10" default(10)
// @Success 200 {object} response.PageResult "查询成功"
// @Router /system/dict/type/list [get]
// @Security BearerAuth
func (h *DictTypeHandler) List(c *gin.Context) {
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

	filter := repository.DictTypeFilter{
		DictName: c.Query("dictName"),
		DictType: c.Query("dictType"),
		Status:   c.Query("status"),
	}

	pageResult, err := h.dictSvc.ListDictTypes(pageNum, pageSize, filter)
	if err != nil {
		log.Printf("[ERROR] 查询字典类型列表失败: %v", err)
		c.JSON(http.StatusOK, response.Error("系统繁忙，请稍后再试"))
		return
	}

	c.JSON(http.StatusOK, pageResult)
}

// OptionSelect 返回字典类型下拉选项，对标原项目 SysDictTypeController.optionselect()
// GET /system/dict/type/optionselect
// @Summary 获取字典类型下拉列表
// @Description 不分页返回全部字典类型，供字典数据页面选择所属类型
// @Tags 字典
// @Accept json
// @Produce json
// @Success 200 {object} response.Response "查询成功"
// @Router /system/dict/type/optionselect [get]
// @Security BearerAuth
func (h *DictTypeHandler) OptionSelect(c *gin.Context) {
	list, err := h.dictSvc.GetAllDictTypes()
	if err != nil {
		log.Printf("[ERROR] 查询字典类型列表失败: %v", err)
		c.JSON(http.StatusOK, response.Error("系统繁忙，请稍后再试"))
		return
	}
	c.JSON(http.StatusOK, response.Success(list))
}

// RefreshCache 刷新字典缓存，对标原项目 SysDictTypeController.refreshCache()
// DELETE /system/dict/type/refreshCache
// @Summary 刷新字典缓存
// @Description 清空所有字典缓存键并按数据库中的启用数据重新预热
// @Tags 字典
// @Accept json
// @Produce json
// @Success 200 {object} response.Response "刷新成功"
// @Router /system/dict/type/refreshCache [delete]
// @Security BearerAuth
func (h *DictTypeHandler) RefreshCache(c *gin.Context) {
	if err := h.dictSvc.RefreshDictCache(); err != nil {
		log.Printf("[ERROR] 刷新字典缓存失败: %v", err)
		c.JSON(http.StatusOK, response.Error("系统繁忙，请稍后再试"))
		return
	}
	c.JSON(http.StatusOK, response.Success(nil))
}

// GetInfo 返回字典类型详情，对标原项目 SysDictTypeController.getInfo()
// GET /system/dict/type/:dictId
// @Summary 查询字典类型详情
// @Description 按字典主键查询字典类型详情
// @Tags 字典
// @Accept json
// @Produce json
// @Param dictId path int true "字典主键"
// @Success 200 {object} response.Response "查询成功"
// @Router /system/dict/type/{dictId} [get]
// @Security BearerAuth
func (h *DictTypeHandler) GetInfo(c *gin.Context) {
	dictID, err := conv.ParseInt64(c.Param("dictId"), 0)
	if err != nil {
		c.JSON(http.StatusOK, response.Error("dictId 参数格式错误"))
		return
	}

	dictType, err := h.dictSvc.GetDictType(dictID)
	if err != nil {
		if errors.Is(err, service.ErrDictTypeNotFound) {
			c.JSON(http.StatusOK, response.Error(err.Error()))
			return
		}
		log.Printf("[ERROR] 查询字典类型详情失败: %v", err)
		c.JSON(http.StatusOK, response.Error("系统繁忙，请稍后再试"))
		return
	}

	c.JSON(http.StatusOK, response.Success(dictType))
}

// Add 处理新增字典类型请求，对标原项目 SysDictTypeController.add()
// POST /system/dict/type
// @Summary 新增字典类型
// @Description 新增字典类型，字典类型字段不可重复
// @Tags 字典
// @Accept json
// @Produce json
// @Param body body model.CreateDictTypeBody true "字典类型请求体"
// @Success 200 {object} response.Response "操作成功"
// @Router /system/dict/type [post]
// @Security BearerAuth
func (h *DictTypeHandler) Add(c *gin.Context) {
	var body model.CreateDictTypeBody
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusOK, response.Error("请求参数格式错误"))
		return
	}

	if err := h.dictSvc.CreateDictType(c, &body); err != nil {
		if errors.Is(err, service.ErrDictTypeDuplicate) {
			c.JSON(http.StatusOK, response.Error(err.Error()))
			return
		}
		log.Printf("[ERROR] 新增字典类型失败: %v", err)
		c.JSON(http.StatusOK, response.Error("系统繁忙，请稍后再试"))
		return
	}

	c.JSON(http.StatusOK, response.Success(nil))
}

// Edit 处理编辑字典类型请求，对标原项目 SysDictTypeController.edit()
// PUT /system/dict/type
// @Summary 编辑字典类型
// @Description 编辑字典类型，修改字典类型时会同步迁移该类型下的字典数据
// @Tags 字典
// @Accept json
// @Produce json
// @Param body body model.UpdateDictTypeBody true "字典类型请求体"
// @Success 200 {object} response.Response "操作成功"
// @Router /system/dict/type [put]
// @Security BearerAuth
func (h *DictTypeHandler) Edit(c *gin.Context) {
	var body model.UpdateDictTypeBody
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusOK, response.Error("请求参数格式错误"))
		return
	}

	if err := h.dictSvc.UpdateDictType(c, &body); err != nil {
		if errors.Is(err, service.ErrDictTypeDuplicate) || errors.Is(err, service.ErrDictTypeNotFound) {
			c.JSON(http.StatusOK, response.Error(err.Error()))
			return
		}
		log.Printf("[ERROR] 编辑字典类型失败: %v", err)
		c.JSON(http.StatusOK, response.Error("系统繁忙，请稍后再试"))
		return
	}

	c.JSON(http.StatusOK, response.Success(nil))
}

// Remove 处理物理删除字典类型请求，对标原项目 SysDictTypeController.remove()
// DELETE /system/dict/type/:dictIds
// @Summary 删除字典类型
// @Description 按字典主键删除字典类型，支持逗号分隔批量删除；已分配字典数据的类型不允许删除
// @Tags 字典
// @Accept json
// @Produce json
// @Param dictIds path string true "字典主键（多个用逗号分隔）"
// @Success 200 {object} response.Response "删除成功"
// @Router /system/dict/type/{dictIds} [delete]
// @Security BearerAuth
func (h *DictTypeHandler) Remove(c *gin.Context) {
	dictIDs, ok := parseIDList(c, "dictIds")
	if !ok {
		return
	}

	if err := h.dictSvc.DeleteDictTypes(dictIDs); err != nil {
		if errors.Is(err, service.ErrDictTypeHasData) || errors.Is(err, service.ErrDictTypeNotFound) {
			c.JSON(http.StatusOK, response.Error(err.Error()))
			return
		}
		log.Printf("[ERROR] 删除字典类型失败: %v", err)
		c.JSON(http.StatusOK, response.Error("系统繁忙，请稍后再试"))
		return
	}

	c.JSON(http.StatusOK, response.Success(nil))
}

// Export 处理字典类型数据导出请求，对标原项目 SysDictTypeController.export()
// POST /system/dict/type/export
// @Summary 导出字典类型
// @Description 按筛选条件导出全部字典类型为 Excel 文件
// @Tags 字典
// @Accept json
// @Produce json
// @Param dictName query string false "字典名称模糊搜索"
// @Param dictType query string false "字典类型模糊搜索"
// @Param status query string false "状态 0正常 1停用"
// @Success 200 {object} response.Response "导出成功"
// @Router /system/dict/type/export [post]
// @Security BearerAuth
func (h *DictTypeHandler) Export(c *gin.Context) {
	filter := repository.DictTypeFilter{
		DictName: c.Query("dictName"),
		DictType: c.Query("dictType"),
		Status:   c.Query("status"),
	}

	list, err := h.dictSvc.ExportDictTypes(filter)
	if err != nil {
		log.Printf("[ERROR] 导出字典类型数据失败: %v", err)
		c.JSON(http.StatusOK, response.Error("系统繁忙，请稍后再试"))
		return
	}

	headers := []string{"字典主键", "字典名称", "字典类型", "状态", "备注"}
	rows := make([][]string, 0, len(list))
	for _, dictType := range list {
		row := []string{
			strconv.FormatInt(dictType.DictID, 10),
			dictType.DictName,
			dictType.DictType,
			dictType.Status,
			derefString(dictType.Remark),
		}
		rows = append(rows, row)
	}

	data, err := excel.ExportExcel(headers, rows, "字典类型")
	if err != nil {
		log.Printf("[ERROR] 导出Excel失败: %v", err)
		c.JSON(http.StatusOK, response.Error("系统繁忙，请稍后再试"))
		return
	}

	c.Header("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	c.Header("Content-Disposition", "attachment; filename=字典类型.xlsx")
	c.Header("Content-Transfer-Encoding", "binary")
	c.Data(http.StatusOK, "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", data)
}

// parseIDList 解析路径参数中逗号分隔的 ID 列表，解析失败时已写入响应并返回 ok=false
func parseIDList(c *gin.Context, paramName string) ([]int64, bool) {
	raw := c.Param(paramName)

	var ids []int64
	for _, s := range strings.Split(raw, ",") {
		// 批量删除必须整组有效，避免跳过空编号后继续删除其余记录
		id, err := conv.ParseInt64(strings.TrimSpace(s), 0)
		if err != nil || id <= 0 {
			c.JSON(http.StatusOK, response.Error(paramName+" 参数格式错误"))
			return nil, false
		}
		ids = append(ids, id)
	}

	return ids, true
}

// derefString 安全解引用字符串指针，nil 返回空串
func derefString(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}
