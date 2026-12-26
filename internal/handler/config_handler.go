package handler

import (
	"errors"
	"log"
	"math"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/Xavier-Trump/smart-supply-chain-server/internal/model"
	"github.com/Xavier-Trump/smart-supply-chain-server/internal/repository"
	"github.com/Xavier-Trump/smart-supply-chain-server/internal/service"
	"github.com/Xavier-Trump/smart-supply-chain-server/pkg/excel"
	"github.com/Xavier-Trump/smart-supply-chain-server/pkg/response"
	"github.com/Xavier-Trump/smart-supply-chain-server/pkg/utils/conv"
	"github.com/gin-gonic/gin"
)

// ConfigHandler 参数配置请求处理器
type ConfigHandler struct {
	configSvc *service.ConfigService
}

// NewConfigHandler 创建参数配置处理器
func NewConfigHandler(configSvc *service.ConfigService) *ConfigHandler {
	return &ConfigHandler{configSvc: configSvc}
}

// configError 仅向前端返回已知的参数配置业务错误
func configError(c *gin.Context, err error) {
	for _, target := range []error{service.ErrConfigNotFound, service.ErrConfigBuiltIn, service.ErrConfigKeyDuplicate, service.ErrConfigBlank} {
		if errors.Is(err, target) {
			c.JSON(http.StatusOK, response.Error(target.Error()))
			return
		}
	}
	log.Printf("[ERROR] 参数配置处理失败: %v", err)
	c.JSON(http.StatusOK, response.Error("系统繁忙，请稍后再试"))
}

// parseConfigFilter 查询和导出共用筛选条件，结束日期包含当天的全部记录
func parseConfigFilter(c *gin.Context) (repository.ConfigFilter, bool) {
	filter := repository.ConfigFilter{
		ConfigName: c.Query("configName"),
		ConfigKey:  c.Query("configKey"),
		ConfigType: c.Query("configType"),
	}
	if filter.ConfigType != "" && filter.ConfigType != "Y" && filter.ConfigType != "N" {
		c.JSON(http.StatusOK, response.Error("configType 参数格式错误"))
		return filter, false
	}
	if raw := c.Query("params[beginTime]"); raw != "" {
		begin, err := time.ParseInLocation(time.DateOnly, raw, time.Local)
		if err != nil {
			c.JSON(http.StatusOK, response.Error("开始日期格式错误"))
			return filter, false
		}
		filter.BeginTime = &begin
	}
	if raw := c.Query("params[endTime]"); raw != "" {
		end, err := time.ParseInLocation(time.DateOnly, raw, time.Local)
		if err != nil {
			c.JSON(http.StatusOK, response.Error("结束日期格式错误"))
			return filter, false
		}
		if filter.BeginTime != nil && end.Before(*filter.BeginTime) {
			c.JSON(http.StatusOK, response.Error("结束日期不能早于开始日期"))
			return filter, false
		}
		end = end.AddDate(0, 0, 1)
		filter.EndTime = &end
	}
	return filter, true
}

// List 处理参数配置分页查询请求，对标原项目 SysConfigController.list()
// @Summary 分页查询参数配置
// @Tags 参数配置
// @Produce json
// @Param configName query string false "参数名称"
// @Param configKey query string false "参数键名"
// @Param configType query string false "系统内置 Y是 N否"
// @Param params[beginTime] query string false "开始日期 YYYY-MM-DD"
// @Param params[endTime] query string false "结束日期 YYYY-MM-DD"
// @Param pageNum query int false "页码" default(1)
// @Param pageSize query int false "每页条数" default(10)
// @Success 200 {object} response.PageResult "查询成功"
// @Router /system/config/list [get]
// @Security BearerAuth
func (h *ConfigHandler) List(c *gin.Context) {
	page, err := conv.ParseInt(c.Query("pageNum"), 1)
	if err != nil || page < 1 {
		c.JSON(http.StatusOK, response.Error("pageNum 参数格式错误"))
		return
	}
	size, err := conv.ParseInt(c.Query("pageSize"), 10)
	if err != nil || size < 1 || page-1 > math.MaxInt/size {
		c.JSON(http.StatusOK, response.Error("pageSize 参数格式错误"))
		return
	}
	filter, ok := parseConfigFilter(c)
	if !ok {
		return
	}
	result, err := h.configSvc.ListConfigs(page, size, filter)
	if err != nil {
		configError(c, err)
		return
	}
	c.JSON(http.StatusOK, result)
}

// GetInfo 根据编号查询参数详情
// @Summary 查询参数配置详情
// @Tags 参数配置
// @Produce json
// @Param configId path int true "参数主键"
// @Success 200 {object} response.Response "查询成功"
// @Router /system/config/{configId} [get]
// @Security BearerAuth
func (h *ConfigHandler) GetInfo(c *gin.Context) {
	id, err := conv.ParseInt64(c.Param("configId"), 0)
	if err != nil || id <= 0 {
		c.JSON(http.StatusOK, response.Error("configId 参数格式错误"))
		return
	}
	config, err := h.configSvc.GetConfig(id)
	if err != nil {
		configError(c, err)
		return
	}
	c.JSON(http.StatusOK, response.Success(config))
}

// ConfigKey 按键名查询单个参数值
// @Summary 根据参数键名查询参数值
// @Tags 参数配置
// @Produce json
// @Param configKey path string true "完整参数键名"
// @Success 200 {object} response.Response "查询成功"
// @Router /system/config/configKey/{configKey} [get]
// @Security BearerAuth
func (h *ConfigHandler) ConfigKey(c *gin.Context) {
	key := c.Param("configKey")
	if strings.TrimSpace(key) == "" || utf8.RuneCountInString(key) > 100 {
		c.JSON(http.StatusOK, response.Error("configKey 参数格式错误"))
		return
	}
	value, err := h.configSvc.GetConfigByKey(key)
	if err != nil {
		configError(c, err)
		return
	}
	c.JSON(http.StatusOK, response.Success(value))
}

// Add 新增参数配置
// @Summary 新增参数配置
// @Tags 参数配置
// @Accept json
// @Produce json
// @Param body body model.CreateConfigBody true "新增参数配置请求体"
// @Success 200 {object} response.Response "操作成功"
// @Router /system/config [post]
// @Security BearerAuth
func (h *ConfigHandler) Add(c *gin.Context) {
	var body model.CreateConfigBody
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusOK, response.Error("请求参数格式错误"))
		return
	}
	if err := h.configSvc.CreateConfig(c, &body); err != nil {
		configError(c, err)
		return
	}
	c.JSON(http.StatusOK, response.Success(nil))
}

// Edit 编辑参数配置
// @Summary 修改参数配置
// @Tags 参数配置
// @Accept json
// @Produce json
// @Param body body model.UpdateConfigBody true "修改参数配置请求体"
// @Success 200 {object} response.Response "操作成功"
// @Router /system/config [put]
// @Security BearerAuth
func (h *ConfigHandler) Edit(c *gin.Context) {
	var body model.UpdateConfigBody
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusOK, response.Error("请求参数格式错误"))
		return
	}
	if err := h.configSvc.UpdateConfig(c, &body); err != nil {
		configError(c, err)
		return
	}
	c.JSON(http.StatusOK, response.Success(nil))
}

// Remove 批量删除非内置参数
// @Summary 删除参数配置
// @Tags 参数配置
// @Produce json
// @Param configIds path string true "参数主键（多个用逗号分隔）"
// @Success 200 {object} response.Response "操作成功"
// @Router /system/config/{configIds} [delete]
// @Security BearerAuth
func (h *ConfigHandler) Remove(c *gin.Context) {
	ids, ok := parseIDList(c, "configIds")
	if !ok {
		return
	}
	if err := h.configSvc.DeleteConfigs(ids); err != nil {
		configError(c, err)
		return
	}
	c.JSON(http.StatusOK, response.Success(nil))
}

// RefreshCache 刷新全部参数缓存
// @Summary 刷新参数缓存
// @Tags 参数配置
// @Produce json
// @Success 200 {object} response.Response "刷新成功"
// @Router /system/config/refreshCache [delete]
// @Security BearerAuth
func (h *ConfigHandler) RefreshCache(c *gin.Context) {
	if err := h.configSvc.RefreshConfigCache(); err != nil {
		configError(c, err)
		return
	}
	c.JSON(http.StatusOK, response.Success(nil))
}

// Export 按筛选条件导出全部参数配置
// @Summary 导出参数配置
// @Tags 参数配置
// @Produce application/vnd.openxmlformats-officedocument.spreadsheetml.sheet
// @Param configName query string false "参数名称"
// @Param configKey query string false "参数键名"
// @Param configType query string false "系统内置 Y是 N否"
// @Param params[beginTime] query string false "开始日期 YYYY-MM-DD"
// @Param params[endTime] query string false "结束日期 YYYY-MM-DD"
// @Success 200 {file} file "参数数据"
// @Router /system/config/export [post]
// @Security BearerAuth
func (h *ConfigHandler) Export(c *gin.Context) {
	filter, ok := parseConfigFilter(c)
	if !ok {
		return
	}
	list, err := h.configSvc.ExportConfigs(filter)
	if err != nil {
		configError(c, err)
		return
	}
	headers := []string{"参数主键", "参数名称", "参数键名", "参数键值", "系统内置", "备注"}
	rows := make([][]string, 0, len(list))
	for _, config := range list {
		builtIn := "否"
		if config.ConfigType == "Y" {
			builtIn = "是"
		}
		rows = append(rows, []string{
			strconv.FormatInt(config.ConfigID, 10),
			config.ConfigName,
			config.ConfigKey,
			config.ConfigValue,
			builtIn,
			derefString(config.Remark),
		})
	}
	data, err := excel.ExportExcel(headers, rows, "参数数据")
	if err != nil {
		configError(c, err)
		return
	}
	c.Header("Content-Disposition", "attachment; filename=参数数据.xlsx")
	c.Header("Content-Transfer-Encoding", "binary")
	c.Data(http.StatusOK, "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", data)
}
