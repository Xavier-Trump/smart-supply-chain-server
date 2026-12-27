package handler

import (
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/Xavier-Trump/smart-supply-chain-server/internal/model"
	"github.com/Xavier-Trump/smart-supply-chain-server/internal/repository"
	"github.com/Xavier-Trump/smart-supply-chain-server/internal/service"
	"github.com/Xavier-Trump/smart-supply-chain-server/pkg/excel"
	"github.com/Xavier-Trump/smart-supply-chain-server/pkg/response"
	"github.com/Xavier-Trump/smart-supply-chain-server/pkg/utils/conv"
	"github.com/gin-gonic/gin"
)

// PostHandler 岗位管理请求处理器
type PostHandler struct {
	postSvc *service.PostService
}

// NewPostHandler 创建岗位管理处理器
func NewPostHandler(postSvc *service.PostService) *PostHandler {
	return &PostHandler{postSvc: postSvc}
}

// List 处理岗位列表查询请求，对标原项目 SysPostController.list()
// @Summary 分页查询岗位列表
// @Description 按岗位编码、岗位名称模糊搜索，按状态精确过滤并分页返回岗位列表，需要 system:post:list 权限
// @Tags 岗位管理
// @Produce json
// @Param postCode query string false "岗位编码，模糊匹配"
// @Param postName query string false "岗位名称，模糊匹配"
// @Param status query string false "状态 0正常 1停用"
// @Param pageNum query int false "页码" default(1)
// @Param pageSize query int false "每页条数" default(10)
// @Success 200 {object} response.PageResult{rows=[]model.SysPost} "查询成功"
// @Router /system/post/list [get]
// @Security BearerAuth
func (h *PostHandler) List(c *gin.Context) {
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

	filter := repository.PostFilter{
		PostCode: c.Query("postCode"),
		PostName: c.Query("postName"),
		Status:   c.Query("status"),
	}

	pageResult, err := h.postSvc.ListPosts(pageNum, pageSize, filter)
	if err != nil {
		log.Printf("[ERROR] 查询岗位列表失败: %v", err)
		c.JSON(http.StatusOK, response.Error("系统繁忙，请稍后再试"))
		return
	}

	c.JSON(http.StatusOK, pageResult)
}

// OptionSelect 返回岗位下拉选项，对标原项目 SysPostController.optionselect()
// @Summary 获取岗位下拉选项
// @Description 不分页返回全部岗位，按显示顺序升序排列，供选择岗位等场景使用
// @Tags 岗位管理
// @Produce json
// @Success 200 {object} response.Response{data=[]model.SysPost} "查询成功"
// @Router /system/post/optionselect [get]
// @Security BearerAuth
func (h *PostHandler) OptionSelect(c *gin.Context) {
	posts, err := h.postSvc.GetAllPosts()
	if err != nil {
		log.Printf("[ERROR] 查询岗位列表失败: %v", err)
		c.JSON(http.StatusOK, response.Error("系统繁忙，请稍后再试"))
		return
	}
	c.JSON(http.StatusOK, response.Success(posts))
}

// GetInfo 返回岗位详情，对标原项目 SysPostController.getInfo()
// @Summary 查询岗位详情
// @Description 按岗位ID查询岗位详情，需要 system:post:query 权限
// @Tags 岗位管理
// @Produce json
// @Param postId path int true "岗位ID"
// @Success 200 {object} response.Response{data=model.SysPost} "查询成功"
// @Router /system/post/{postId} [get]
// @Security BearerAuth
func (h *PostHandler) GetInfo(c *gin.Context) {
	postID, err := conv.ParseInt64(c.Param("postId"), 0)
	if err != nil {
		c.JSON(http.StatusOK, response.Error("postId 参数格式错误"))
		return
	}

	post, err := h.postSvc.GetPostDetail(postID)
	if err != nil {
		log.Printf("[ERROR] 查询岗位详情失败: %v", err)
		c.JSON(http.StatusOK, response.Error("系统繁忙，请稍后再试"))
		return
	}

	c.JSON(http.StatusOK, response.Success(post))
}

// Add 处理新增岗位请求，对标原项目 SysPostController.add()
// @Summary 新增岗位
// @Description 新增岗位，岗位编码和岗位名称不可重复，需要 system:post:add 权限
// @Tags 岗位管理
// @Accept json
// @Produce json
// @Param body body model.CreatePostBody true "新增岗位请求体"
// @Success 200 {object} response.Response "操作成功"
// @Router /system/post [post]
// @Security BearerAuth
func (h *PostHandler) Add(c *gin.Context) {
	var body model.CreatePostBody
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusOK, response.Error("请求参数格式错误"))
		return
	}

	err := h.postSvc.InsertPost(c, &body)
	if err != nil {
		if errors.Is(err, service.ErrPostNameDuplicate) {
			c.JSON(http.StatusOK, response.Error(err.Error()))
			return
		}
		if errors.Is(err, service.ErrPostCodeDuplicate) {
			c.JSON(http.StatusOK, response.Error(err.Error()))
			return
		}
		log.Printf("[ERROR] 新增岗位失败: %v", err)
		c.JSON(http.StatusOK, response.Error("系统繁忙，请稍后再试"))
		return
	}

	c.JSON(http.StatusOK, response.Success(nil))
}

// Edit 处理编辑岗位请求，对标原项目 SysPostController.edit()
// @Summary 修改岗位
// @Description 修改岗位信息，岗位编码和岗位名称不可与其他岗位重复，需要 system:post:edit 权限
// @Tags 岗位管理
// @Accept json
// @Produce json
// @Param body body model.UpdatePostBody true "修改岗位请求体"
// @Success 200 {object} response.Response "操作成功"
// @Router /system/post [put]
// @Security BearerAuth
func (h *PostHandler) Edit(c *gin.Context) {
	var body model.UpdatePostBody
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusOK, response.Error("请求参数格式错误"))
		return
	}

	err := h.postSvc.UpdatePost(c, &body)
	if err != nil {
		if errors.Is(err, service.ErrPostNameDuplicate) {
			c.JSON(http.StatusOK, response.Error(err.Error()))
			return
		}
		if errors.Is(err, service.ErrPostCodeDuplicate) {
			c.JSON(http.StatusOK, response.Error(err.Error()))
			return
		}
		log.Printf("[ERROR] 编辑岗位失败: %v", err)
		c.JSON(http.StatusOK, response.Error("系统繁忙，请稍后再试"))
		return
	}

	c.JSON(http.StatusOK, response.Success(nil))
}

// Remove 处理物理删除岗位请求，对标原项目 SysPostController.remove()
// @Summary 删除岗位
// @Description 按岗位ID批量删除岗位，多个ID用逗号分隔，已分配用户的岗位不允许删除，需要 system:post:remove 权限
// @Tags 岗位管理
// @Produce json
// @Param postIds path string true "岗位ID，多个用逗号分隔"
// @Success 200 {object} response.Response "删除成功"
// @Router /system/post/{postIds} [delete]
// @Security BearerAuth
func (h *PostHandler) Remove(c *gin.Context) {
	postIDsStr := c.Param("postIds")

	var postIDs []int64
	for _, s := range strings.Split(postIDsStr, ",") {
		s = strings.TrimSpace(s)
		if s == "" {
			continue
		}
		id, err := conv.ParseInt64(s, 0)
		if err != nil {
			c.JSON(http.StatusOK, response.Error("postIds 参数格式错误"))
			return
		}
		postIDs = append(postIDs, id)
	}

	if len(postIDs) == 0 {
		c.JSON(http.StatusOK, response.Error("postIds 参数格式错误"))
		return
	}

	err := h.postSvc.DeletePosts(postIDs)
	if err != nil {
		if strings.Contains(err.Error(), "已分配用户") {
			c.JSON(http.StatusOK, response.Error(err.Error()))
			return
		}
		log.Printf("[ERROR] 删除岗位失败: %v", err)
		c.JSON(http.StatusOK, response.Error("系统繁忙，请稍后再试"))
		return
	}

	c.JSON(http.StatusOK, response.Success(nil))
}

// Export 处理岗位数据导出请求，对标原项目 SysPostController.export()
// @Summary 导出岗位
// @Description 按岗位编码、岗位名称和状态筛选并导出所有匹配岗位为 Excel 文件，需要 system:post:export 权限
// @Tags 岗位管理
// @Produce application/vnd.openxmlformats-officedocument.spreadsheetml.sheet
// @Param postCode query string false "岗位编码，模糊匹配"
// @Param postName query string false "岗位名称，模糊匹配"
// @Param status query string false "状态 0正常 1停用"
// @Success 200 {file} file "岗位数据.xlsx"
// @Router /system/post/export [post]
// @Security BearerAuth
func (h *PostHandler) Export(c *gin.Context) {
	filter := repository.PostFilter{
		PostCode: c.Query("postCode"),
		PostName: c.Query("postName"),
		Status:   c.Query("status"),
	}

	posts, err := h.postSvc.GetAllPostsFiltered(filter)
	if err != nil {
		log.Printf("[ERROR] 导出岗位数据失败: %v", err)
		c.JSON(http.StatusOK, response.Error("系统繁忙，请稍后再试"))
		return
	}

	headers := []string{"岗位ID", "岗位编码", "岗位名称", "显示顺序", "状态", "创建时间"}
	rows := make([][]string, 0, len(posts))
	for _, post := range posts {
		row := []string{
			strconv.FormatInt(post.PostID, 10),
			post.PostCode,
			post.PostName,
			strconv.Itoa(post.PostSort),
			post.Status,
			formatPostTime(post.CreateTime),
		}
		rows = append(rows, row)
	}

	data, err := excel.ExportExcel(headers, rows, "岗位数据")
	if err != nil {
		log.Printf("[ERROR] 导出Excel失败: %v", err)
		c.JSON(http.StatusOK, response.Error("系统繁忙，请稍后再试"))
		return
	}

	c.Header("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	c.Header("Content-Disposition", "attachment; filename=岗位数据.xlsx")
	c.Header("Content-Transfer-Encoding", "binary")
	c.Data(http.StatusOK, "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", data)
}

// formatPostTime 将时间指针转为字符串
func formatPostTime(t *time.Time) string {
	if t == nil {
		return ""
	}
	return t.Format("2006-01-02 15:04:05")
}
