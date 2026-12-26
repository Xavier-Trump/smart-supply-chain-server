package handler

import (
	"log"
	"net/http"

	"github.com/Xavier-Trump/smart-supply-chain-server/internal/service"
	"github.com/Xavier-Trump/smart-supply-chain-server/pkg/response"
	"github.com/gin-gonic/gin"
)

// ServerHandler 服务器监控请求处理器
type ServerHandler struct {
	serverSvc *service.ServerService
}

func NewServerHandler(serverSvc *service.ServerService) *ServerHandler {
	return &ServerHandler{serverSvc: serverSvc}
}

// GetInfo 获取服务器监控信息，对标原项目 ServerController.getInfo()
// @Summary 获取服务器监控信息
// @Description 获取 CPU、内存、磁盘使用率和 Go 运行信息，容量单位为字节，时长单位为秒
// @Tags 服务器监控
// @Produce json
// @Success 200 {object} response.Response{data=model.ServerInfo} "查询成功"
// @Router /monitor/server [get]
// @Security BearerAuth
func (h *ServerHandler) GetInfo(c *gin.Context) {
	info, err := h.serverSvc.GetInfo(c.Request.Context())
	if err != nil {
		log.Printf("[ERROR] 获取服务器监控信息失败: %v", err)
		c.JSON(http.StatusOK, response.Error("系统繁忙，请稍后再试"))
		return
	}
	c.JSON(http.StatusOK, response.Success(info))
}
