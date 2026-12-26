package handler

import (
	"errors"
	"log"
	"net/http"
	"strings"

	"github.com/Xavier-Trump/smart-supply-chain-server/internal/model"
	"github.com/Xavier-Trump/smart-supply-chain-server/internal/repository"
	"github.com/Xavier-Trump/smart-supply-chain-server/internal/service"
	"github.com/Xavier-Trump/smart-supply-chain-server/pkg/response"
	"github.com/Xavier-Trump/smart-supply-chain-server/pkg/utils/conv"
	"github.com/gin-gonic/gin"
)

// NoticeHandler 通知公告请求处理器
type NoticeHandler struct {
	noticeSvc *service.NoticeService
}

// NewNoticeHandler 创建通知公告处理器
func NewNoticeHandler(noticeSvc *service.NoticeService) *NoticeHandler {
	return &NoticeHandler{noticeSvc: noticeSvc}
}

func writeNoticeError(c *gin.Context, err error) {
	for _, businessErr := range []error{
		service.ErrNoticeNotFound, service.ErrNoticeInvalidID, service.ErrNoticePage,
		service.ErrNoticeTitle, service.ErrNoticeText, service.ErrNoticeType, service.ErrNoticeStatus,
	} {
		if errors.Is(err, businessErr) {
			c.JSON(http.StatusOK, response.Error(businessErr.Error()))
			return
		}
	}
	log.Printf("[ERROR] 通知公告 %s %s 失败: %v", c.Request.Method, c.FullPath(), err)
	c.JSON(http.StatusOK, response.Error("系统繁忙，请稍后再试"))
}

// List 分页查询通知公告摘要
// @Summary 分页查询通知公告摘要
// @Tags 通知公告
// @Produce json
// @Param noticeTitle query string false "公告标题模糊搜索"
// @Param createBy query string false "创建者模糊搜索"
// @Param noticeType query string false "公告类型 1通知 2公告"
// @Param pageNum query int false "页码" default(1)
// @Param pageSize query int false "每页条数" default(10)
// @Success 200 {object} response.PageResult{rows=[]model.SysNotice} "查询成功"
// @Router /system/notice/list [get]
// @Security BearerAuth
func (h *NoticeHandler) List(c *gin.Context) {
	page, err := conv.ParseInt(c.Query("pageNum"), 1)
	if err != nil {
		c.JSON(http.StatusOK, response.Error("pageNum 参数格式错误"))
		return
	}
	size, err := conv.ParseInt(c.Query("pageSize"), 10)
	if err != nil {
		c.JSON(http.StatusOK, response.Error("pageSize 参数格式错误"))
		return
	}
	filter := repository.NoticeFilter{
		NoticeTitle: strings.TrimSpace(c.Query("noticeTitle")),
		NoticeType:  c.Query("noticeType"),
		CreateBy:    strings.TrimSpace(c.Query("createBy")),
	}
	pageResult, err := h.noticeSvc.ListNotices(page, size, filter)
	if err != nil {
		writeNoticeError(c, err)
		return
	}
	c.JSON(http.StatusOK, pageResult)
}

// GetInfo 查询通知公告详情
// @Summary 查询通知公告详情
// @Tags 通知公告
// @Produce json
// @Param noticeId path int true "公告编号"
// @Success 200 {object} response.Response{data=model.SysNotice} "查询成功"
// @Router /system/notice/{noticeId} [get]
// @Security BearerAuth
func (h *NoticeHandler) GetInfo(c *gin.Context) {
	id, err := conv.ParseInt64(c.Param("noticeId"), 0)
	if err != nil {
		c.JSON(http.StatusOK, response.Error("noticeId 参数格式错误"))
		return
	}
	notice, err := h.noticeSvc.GetNotice(id)
	if err != nil {
		writeNoticeError(c, err)
		return
	}
	c.JSON(http.StatusOK, response.Success(notice))
}

// Add 新增通知公告
// @Summary 新增通知公告
// @Tags 通知公告
// @Accept json
// @Produce json
// @Param body body model.CreateNoticeBody true "公告表单"
// @Success 200 {object} response.Response "操作成功"
// @Router /system/notice [post]
// @Security BearerAuth
func (h *NoticeHandler) Add(c *gin.Context) {
	var body model.CreateNoticeBody
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusOK, response.Error("请求参数格式错误"))
		return
	}
	if err := h.noticeSvc.CreateNotice(c, &body); err != nil {
		writeNoticeError(c, err)
		return
	}
	c.JSON(http.StatusOK, response.Success(nil))
}

// Edit 修改通知公告
// @Summary 修改通知公告
// @Tags 通知公告
// @Accept json
// @Produce json
// @Param body body model.UpdateNoticeBody true "公告表单"
// @Success 200 {object} response.Response "操作成功"
// @Router /system/notice [put]
// @Security BearerAuth
func (h *NoticeHandler) Edit(c *gin.Context) {
	var body model.UpdateNoticeBody
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusOK, response.Error("请求参数格式错误"))
		return
	}
	if err := h.noticeSvc.UpdateNotice(c, &body); err != nil {
		writeNoticeError(c, err)
		return
	}
	c.JSON(http.StatusOK, response.Success(nil))
}

// Remove 批量删除通知公告
// @Summary 删除通知公告
// @Tags 通知公告
// @Produce json
// @Param noticeIds path string true "公告编号，多个用逗号分隔"
// @Success 200 {object} response.Response "操作成功"
// @Router /system/notice/{noticeIds} [delete]
// @Security BearerAuth
func (h *NoticeHandler) Remove(c *gin.Context) {
	ids, ok := parseIDList(c, "noticeIds")
	if !ok {
		return
	}
	if err := h.noticeSvc.DeleteNotices(ids); err != nil {
		writeNoticeError(c, err)
		return
	}
	c.JSON(http.StatusOK, response.Success(nil))
}
