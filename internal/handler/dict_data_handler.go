package handler

import (
	"errors"
	"log"
	"net/http"
	"strconv"

	"github.com/Xavier-Trump/smart-supply-chain-server/internal/model"
	"github.com/Xavier-Trump/smart-supply-chain-server/internal/repository"
	"github.com/Xavier-Trump/smart-supply-chain-server/internal/service"
	"github.com/Xavier-Trump/smart-supply-chain-server/pkg/excel"
	"github.com/Xavier-Trump/smart-supply-chain-server/pkg/response"
	"github.com/Xavier-Trump/smart-supply-chain-server/pkg/utils/conv"
	"github.com/gin-gonic/gin"
)

// DictDataHandler 字典数据管理请求处理器
type DictDataHandler struct {
	dictSvc *service.DictService
}

// NewDictDataHandler 创建字典数据管理处理器
func NewDictDataHandler(dictSvc *service.DictService) *DictDataHandler {
	return &DictDataHandler{dictSvc: dictSvc}
}

// List 处理字典数据分页查询请求，对标原项目 SysDictDataController.list()
// GET /system/dict/data/list
// @Summary 分页查询字典数据列表
// @Description 按字典类型精确过滤、字典标签模糊搜索并分页返回字典数据
// @Tags 字典
// @Accept json
// @Produce json
// @Param dictType query string false "字典类型"
// @Param dictLabel query string false "字典标签模糊搜索"
// @Param status query string false "状态 0正常 1停用"
// @Param pageNum query int false "页码，默认 1" default(1)
// @Param pageSize query int false "每页条数，默认 10" default(10)
// @Success 200 {object} response.PageResult "查询成功"
// @Router /system/dict/data/list [get]
// @Security BearerAuth
func (h *DictDataHandler) List(c *gin.Context) {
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

	filter := repository.DictDataFilter{
		DictType:  c.Query("dictType"),
		DictLabel: c.Query("dictLabel"),
		Status:    c.Query("status"),
	}

	pageResult, err := h.dictSvc.ListDictData(pageNum, pageSize, filter)
	if err != nil {
		log.Printf("[ERROR] 查询字典数据列表失败: %v", err)
		c.JSON(http.StatusOK, response.Error("系统繁忙，请稍后再试"))
		return
	}

	c.JSON(http.StatusOK, pageResult)
}

// GetDataByType 按字典类型返回启用的字典数据，对标原项目 SysDictDataController.dictType()
// GET /system/dict/data/type/:dictType
// 该接口仅要求登录，用于前端渲染下拉框、标签回显等公共场景
// @Summary 按字典类型查询字典数据
// @Description 返回指定类型下所有启用的字典数据，按 dict_sort 升序；优先命中 Redis 缓存
// @Tags 字典
// @Accept json
// @Produce json
// @Param dictType path string true "字典类型"
// @Success 200 {object} response.Response "查询成功"
// @Router /system/dict/data/type/{dictType} [get]
// @Security BearerAuth
func (h *DictDataHandler) GetDataByType(c *gin.Context) {
	dictType := c.Param("dictType")
	if dictType == "" {
		c.JSON(http.StatusOK, response.Error("dictType 参数格式错误"))
		return
	}

	list, err := h.dictSvc.GetDictDataByType(dictType)
	if err != nil {
		log.Printf("[ERROR] 按字典类型查询数据失败: %v", err)
		c.JSON(http.StatusOK, response.Error("系统繁忙，请稍后再试"))
		return
	}

	c.JSON(http.StatusOK, response.Success(list))
}

// GetInfo 返回字典数据详情，对标原项目 SysDictDataController.getInfo()
// GET /system/dict/data/:dictCode
// @Summary 查询字典数据详情
// @Description 按字典编码查询字典数据详情
// @Tags 字典
// @Accept json
// @Produce json
// @Param dictCode path int true "字典编码"
// @Success 200 {object} response.Response "查询成功"
// @Router /system/dict/data/{dictCode} [get]
// @Security BearerAuth
func (h *DictDataHandler) GetInfo(c *gin.Context) {
	dictCode, err := conv.ParseInt64(c.Param("dictCode"), 0)
	if err != nil {
		c.JSON(http.StatusOK, response.Error("dictCode 参数格式错误"))
		return
	}

	data, err := h.dictSvc.GetDictData(dictCode)
	if err != nil {
		if errors.Is(err, service.ErrDictDataNotFound) {
			c.JSON(http.StatusOK, response.Error(err.Error()))
			return
		}
		log.Printf("[ERROR] 查询字典数据详情失败: %v", err)
		c.JSON(http.StatusOK, response.Error("系统繁忙，请稍后再试"))
		return
	}

	c.JSON(http.StatusOK, response.Success(data))
}

// Add 处理新增字典数据请求，对标原项目 SysDictDataController.add()
// POST /system/dict/data
// @Summary 新增字典数据
// @Description 新增字典数据，写入成功后刷新所属字典类型的缓存
// @Tags 字典
// @Accept json
// @Produce json
// @Param body body model.CreateDictDataBody true "字典数据请求体"
// @Success 200 {object} response.Response "操作成功"
// @Router /system/dict/data [post]
// @Security BearerAuth
func (h *DictDataHandler) Add(c *gin.Context) {
	var body model.CreateDictDataBody
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusOK, response.Error("请求参数格式错误"))
		return
	}

	if err := h.dictSvc.CreateDictData(c, &body); err != nil {
		if errors.Is(err, service.ErrDictTypeNotFound) {
			c.JSON(http.StatusOK, response.Error(err.Error()))
			return
		}
		log.Printf("[ERROR] 新增字典数据失败: %v", err)
		c.JSON(http.StatusOK, response.Error("系统繁忙，请稍后再试"))
		return
	}

	c.JSON(http.StatusOK, response.Success(nil))
}

// Edit 处理编辑字典数据请求，对标原项目 SysDictDataController.edit()
// PUT /system/dict/data
// @Summary 编辑字典数据
// @Description 编辑字典数据，写入成功后刷新所属字典类型的缓存
// @Tags 字典
// @Accept json
// @Produce json
// @Param body body model.UpdateDictDataBody true "字典数据请求体"
// @Success 200 {object} response.Response "操作成功"
// @Router /system/dict/data [put]
// @Security BearerAuth
func (h *DictDataHandler) Edit(c *gin.Context) {
	var body model.UpdateDictDataBody
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusOK, response.Error("请求参数格式错误"))
		return
	}

	if err := h.dictSvc.UpdateDictData(c, &body); err != nil {
		if errors.Is(err, service.ErrDictTypeNotFound) || errors.Is(err, service.ErrDictDataNotFound) {
			c.JSON(http.StatusOK, response.Error(err.Error()))
			return
		}
		log.Printf("[ERROR] 编辑字典数据失败: %v", err)
		c.JSON(http.StatusOK, response.Error("系统繁忙，请稍后再试"))
		return
	}

	c.JSON(http.StatusOK, response.Success(nil))
}

// Remove 处理物理删除字典数据请求，对标原项目 SysDictDataController.remove()
// DELETE /system/dict/data/:dictCodes
// @Summary 删除字典数据
// @Description 按字典编码删除字典数据，支持逗号分隔批量删除；删除后刷新所属类型缓存
// @Tags 字典
// @Accept json
// @Produce json
// @Param dictCodes path string true "字典编码（多个用逗号分隔）"
// @Success 200 {object} response.Response "删除成功"
// @Router /system/dict/data/{dictCodes} [delete]
// @Security BearerAuth
func (h *DictDataHandler) Remove(c *gin.Context) {
	dictCodes, ok := parseIDList(c, "dictCodes")
	if !ok {
		return
	}

	if err := h.dictSvc.DeleteDictData(dictCodes); err != nil {
		if errors.Is(err, service.ErrDictDataNotFound) {
			c.JSON(http.StatusOK, response.Error(err.Error()))
			return
		}
		log.Printf("[ERROR] 删除字典数据失败: %v", err)
		c.JSON(http.StatusOK, response.Error("系统繁忙，请稍后再试"))
		return
	}

	c.JSON(http.StatusOK, response.Success(nil))
}

// Export 处理字典数据导出请求，对标原项目 SysDictDataController.export()
// POST /system/dict/data/export
// @Summary 导出字典数据
// @Description 按筛选条件导出全部字典数据为 Excel 文件
// @Tags 字典
// @Accept json
// @Produce json
// @Param dictType query string false "字典类型"
// @Param dictLabel query string false "字典标签模糊搜索"
// @Param status query string false "状态 0正常 1停用"
// @Success 200 {object} response.Response "导出成功"
// @Router /system/dict/data/export [post]
// @Security BearerAuth
func (h *DictDataHandler) Export(c *gin.Context) {
	filter := repository.DictDataFilter{
		DictType:  c.Query("dictType"),
		DictLabel: c.Query("dictLabel"),
		Status:    c.Query("status"),
	}

	list, err := h.dictSvc.ExportDictData(filter)
	if err != nil {
		log.Printf("[ERROR] 导出字典数据失败: %v", err)
		c.JSON(http.StatusOK, response.Error("系统繁忙，请稍后再试"))
		return
	}

	headers := []string{"字典编码", "字典排序", "字典标签", "字典键值", "字典类型", "是否默认", "状态", "备注"}
	rows := make([][]string, 0, len(list))
	for _, data := range list {
		row := []string{
			strconv.FormatInt(data.DictCode, 10),
			strconv.Itoa(data.DictSort),
			data.DictLabel,
			data.DictValue,
			data.DictType,
			data.IsDefault,
			data.Status,
			derefString(data.Remark),
		}
		rows = append(rows, row)
	}

	data, err := excel.ExportExcel(headers, rows, "字典数据")
	if err != nil {
		log.Printf("[ERROR] 导出Excel失败: %v", err)
		c.JSON(http.StatusOK, response.Error("系统繁忙，请稍后再试"))
		return
	}

	c.Header("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	c.Header("Content-Disposition", "attachment; filename=字典数据.xlsx")
	c.Header("Content-Transfer-Encoding", "binary")
	c.Data(http.StatusOK, "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", data)
}
