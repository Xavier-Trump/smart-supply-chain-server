package handler

import (
	"archive/zip"
	"bytes"
	"log"
	"net/http"

	"github.com/Xavier-Trump/smart-supply-chain-server/internal/generator"
	"github.com/Xavier-Trump/smart-supply-chain-server/internal/service"
	"github.com/Xavier-Trump/smart-supply-chain-server/pkg/response"
	"github.com/gin-gonic/gin"
)

// GenHandler 代码生成结果仅供预览和下载，服务端不落盘。
type GenHandler struct{ svc *service.GenService }

func NewGenHandler(svc *service.GenService) *GenHandler { return &GenHandler{svc: svc} }

func genError(c *gin.Context, err error) {
	switch err {
	case generator.ErrTable, generator.ErrSchema, generator.ErrOptions:
		c.JSON(http.StatusOK, response.Error(err.Error()))
	default:
		log.Printf("[ERROR] 生成代码失败: %v", err)
		c.JSON(http.StatusOK, response.Error("生成代码失败，请检查表结构或稍后重试"))
	}
}

// Tables 获取支持代码生成的数据表
// @Summary 查询可生成代码的表
// @Tags 代码生成
// @Produce json
// @Param tableName query string false "表名关键字"
// @Success 200 {object} response.Response{data=[]service.GenTable}
// @Router /tool/gen/tables [get]
// @Security BearerAuth
func (h *GenHandler) Tables(c *gin.Context) {
	tables, err := h.svc.Tables(c.Request.Context(), c.Query("tableName"))
	if err != nil {
		genError(c, err)
		return
	}
	c.JSON(http.StatusOK, response.Success(tables))
}

// Table 按表结构生成初始字段配置
// @Summary 获取生成配置
// @Tags 代码生成
// @Produce json
// @Param tableName path string true "表名"
// @Success 200 {object} response.Response{data=generator.Spec}
// @Router /tool/gen/table/{tableName} [get]
// @Security BearerAuth
func (h *GenHandler) Table(c *gin.Context) {
	spec, err := h.svc.Spec(c.Request.Context(), c.Param("tableName"))
	if err != nil {
		genError(c, err)
		return
	}
	c.JSON(http.StatusOK, response.Success(spec))
}

// Preview 预览生成文件
// @Summary 预览生成代码
// @Tags 代码生成
// @Accept json
// @Produce json
// @Param body body generator.Spec true "生成配置"
// @Success 200 {object} response.Response{data=[]generator.File}
// @Router /tool/gen/preview [post]
// @Security BearerAuth
func (h *GenHandler) Preview(c *gin.Context) { h.generate(c, false) }

// Download 下载生成文件
// @Summary 打包下载生成代码
// @Tags 代码生成
// @Accept json
// @Produce application/zip
// @Param body body generator.Spec true "生成配置"
// @Success 200 {file} file "ZIP 压缩包"
// @Router /tool/gen/download [post]
// @Security BearerAuth
func (h *GenHandler) Download(c *gin.Context) { h.generate(c, true) }

func (h *GenHandler) generate(c *gin.Context, download bool) {
	var input generator.Spec
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 1<<20)
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusOK, response.Error("生成配置格式错误或超出大小限制"))
		return
	}
	files, err := h.svc.Generate(c.Request.Context(), input)
	if err != nil {
		genError(c, err)
		return
	}
	if !download {
		c.JSON(http.StatusOK, response.Success(files))
		return
	}
	data, err := genArchive(files)
	if err != nil {
		genError(c, err)
		return
	}
	c.Header("Content-Disposition", "attachment; filename="+input.ModuleName+".zip")
	c.Data(http.StatusOK, "application/zip", data)
}

// 完整写入压缩包后再发送响应，避免半途失败时下载损坏文件。
func genArchive(files []generator.File) ([]byte, error) {
	var buf bytes.Buffer
	archive := zip.NewWriter(&buf)
	for _, file := range files {
		w, err := archive.Create(file.Path)
		if err != nil {
			return nil, err
		}
		if _, err = w.Write([]byte(file.Content)); err != nil {
			return nil, err
		}
	}
	if err := archive.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
