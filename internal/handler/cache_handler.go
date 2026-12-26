package handler

import (
	"errors"
	"log"
	"net/http"

	"github.com/Xavier-Trump/smart-supply-chain-server/internal/service"
	"github.com/Xavier-Trump/smart-supply-chain-server/pkg/response"
	"github.com/gin-gonic/gin"
)

// CacheHandler 缓存监控请求处理器
type CacheHandler struct {
	cacheSvc *service.CacheService
}

// NewCacheHandler 创建缓存监控请求处理器
func NewCacheHandler(cacheSvc *service.CacheService) *CacheHandler {
	return &CacheHandler{cacheSvc: cacheSvc}
}

// Names 查询可管理的缓存名称
// @Summary 获取缓存名称
// @Description 返回系统允许管理的缓存前缀及说明
// @Tags 缓存监控
// @Produce json
// @Success 200 {object} response.Response{data=[]service.CacheName} "查询成功"
// @Router /monitor/cache/getNames [get]
// @Security BearerAuth
func (h *CacheHandler) Names(c *gin.Context) {
	c.JSON(http.StatusOK, response.Success(h.cacheSvc.Names()))
}

// Keys 查询指定缓存前缀下的完整键名
// @Summary 获取缓存键名
// @Description 仅支持受管缓存前缀，返回按字典序排列的完整键名
// @Tags 缓存监控
// @Produce json
// @Param cacheName query string true "缓存前缀"
// @Success 200 {object} response.Response{data=[]string} "查询成功"
// @Router /monitor/cache/getKeys [get]
// @Security BearerAuth
func (h *CacheHandler) Keys(c *gin.Context) {
	keys, err := h.cacheSvc.Keys(c.Request.Context(), c.Query("cacheName"))
	if err != nil {
		writeCacheError(c, err)
		return
	}
	c.JSON(http.StatusOK, response.Success(keys))
}

// Value 查询指定缓存键的字符串值
// @Summary 获取缓存内容
// @Description 仅支持受管缓存键，键不存在时返回空字符串
// @Tags 缓存监控
// @Produce json
// @Param cacheName query string true "缓存前缀"
// @Param cacheKey query string true "完整缓存键名"
// @Success 200 {object} response.Response{data=service.CacheValue} "查询成功"
// @Router /monitor/cache/getValue [get]
// @Security BearerAuth
func (h *CacheHandler) Value(c *gin.Context) {
	value, err := h.cacheSvc.Value(c.Request.Context(), c.Query("cacheName"), c.Query("cacheKey"))
	if err != nil {
		writeCacheError(c, err)
		return
	}
	c.JSON(http.StatusOK, response.Success(value))
}

// ClearKey 删除单个受管缓存键
// @Summary 清除指定缓存键
// @Description 仅支持受管缓存键，重复清除仍视为成功
// @Tags 缓存监控
// @Produce json
// @Param cacheKey query string true "完整缓存键名"
// @Success 200 {object} response.Response "清除成功"
// @Router /monitor/cache/clearCacheKey [delete]
// @Security BearerAuth
func (h *CacheHandler) ClearKey(c *gin.Context) {
	if err := h.cacheSvc.ClearKey(c.Request.Context(), c.Query("cacheKey")); err != nil {
		writeCacheError(c, err)
		return
	}
	c.JSON(http.StatusOK, response.Success(nil))
}

// ClearName 删除指定受管缓存前缀下的全部键
// @Summary 清除缓存名称
// @Description 按受管缓存前缀分批清理，重复清除仍视为成功
// @Tags 缓存监控
// @Produce json
// @Param cacheName query string true "缓存前缀"
// @Success 200 {object} response.Response "清除成功"
// @Router /monitor/cache/clearCacheName [delete]
// @Security BearerAuth
func (h *CacheHandler) ClearName(c *gin.Context) {
	if err := h.cacheSvc.ClearName(c.Request.Context(), c.Query("cacheName")); err != nil {
		writeCacheError(c, err)
		return
	}
	c.JSON(http.StatusOK, response.Success(nil))
}

// ClearAll 删除全部受管缓存
// @Summary 清除全部缓存
// @Description 仅清理受管缓存前缀，不影响登录会话等其他 Redis 键
// @Tags 缓存监控
// @Produce json
// @Success 200 {object} response.Response "清除成功"
// @Router /monitor/cache/clearCacheAll [delete]
// @Security BearerAuth
func (h *CacheHandler) ClearAll(c *gin.Context) {
	if err := h.cacheSvc.ClearAll(c.Request.Context()); err != nil {
		writeCacheError(c, err)
		return
	}
	c.JSON(http.StatusOK, response.Success(nil))
}

// writeCacheError 只返回参数提示，不向客户端暴露 Redis 底层错误
func writeCacheError(c *gin.Context, err error) {
	if errors.Is(err, service.ErrCacheNameInvalid) || errors.Is(err, service.ErrCacheKeyInvalid) {
		c.JSON(http.StatusOK, response.Error(err.Error()))
		return
	}
	log.Printf("[ERROR] 缓存监控操作失败: %v", err)
	c.JSON(http.StatusOK, response.Error("系统繁忙，请稍后再试"))
}
