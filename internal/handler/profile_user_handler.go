package handler

import (
	"errors"
	"log"
	"net/http"

	"github.com/Xavier-Trump/smart-supply-chain-server/internal/model"
	"github.com/Xavier-Trump/smart-supply-chain-server/internal/service"
	"github.com/Xavier-Trump/smart-supply-chain-server/pkg/response"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// UserProfileHandler 个人中心请求处理器
type UserProfileHandler struct {
	profileSvc *service.ProfileService
}

// NewUserProfileHandler 创建个人中心处理器
func NewUserProfileHandler(profileSvc *service.ProfileService) *UserProfileHandler {
	return &UserProfileHandler{profileSvc: profileSvc}
}

// profileError 只返回已知业务错误，避免在日志中记录密码或文件路径
func profileError(c *gin.Context, err error) {
	if errors.Is(err, service.ErrProfileLogin) || errors.Is(err, gorm.ErrRecordNotFound) {
		c.JSON(http.StatusOK, response.ErrorWithCode(response.CodeUnauthorized, service.ErrProfileLogin.Error()))
		return
	}
	for _, target := range []error{service.ErrPhoneDuplicate, service.ErrEmailDuplicate, service.ErrProfileInvalid,
		service.ErrProfilePassword, service.ErrProfileSamePassword, service.ErrProfileNewPassword, service.ErrProfileAvatar} {
		if errors.Is(err, target) {
			c.JSON(http.StatusOK, response.Error(target.Error()))
			return
		}
	}
	log.Printf("[ERROR] 个人中心请求失败 %s: %T", c.FullPath(), err)
	c.JSON(http.StatusOK, response.Error("系统繁忙，请稍后再试"))
}

// GetProfile 查询个人信息，对标原项目 SysProfileController.profile()
// @Summary 查询个人信息
// @Tags 个人中心
// @Produce json
// @Success 200 {object} response.Response{data=model.ProfileDetail,roleGroup=string,postGroup=string} "查询成功"
// @Router /system/user/profile [get]
// @Security BearerAuth
func (h *UserProfileHandler) GetProfile(c *gin.Context) {
	user, err := h.profileSvc.GetProfile(c)
	if err != nil {
		profileError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"code": response.CodeSuccess, "msg": "查询成功", "data": user,
		"roleGroup": user.RoleGroup, "postGroup": user.PostGroup,
	})
}

// UpdateProfile 修改个人资料，对标原项目 SysProfileController.updateProfile()
// @Summary 修改个人资料
// @Tags 个人中心
// @Accept json
// @Produce json
// @Param body body model.ProfileBody true "个人资料"
// @Success 200 {object} response.Response "修改成功"
// @Router /system/user/profile [put]
// @Security BearerAuth
func (h *UserProfileHandler) UpdateProfile(c *gin.Context) {
	var body model.ProfileBody
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusOK, response.Error("个人资料格式错误"))
		return
	}
	if err := h.profileSvc.UpdateProfile(c, &body); err != nil {
		profileError(c, err)
		return
	}
	c.JSON(http.StatusOK, response.Success(nil))
}

// UpdatePwd 修改当前用户密码，对标原项目 SysProfileController.updatePwd()
// @Summary 修改本人密码
// @Tags 个人中心
// @Accept json
// @Produce json
// @Param body body model.ProfilePasswordBody true "旧密码和新密码"
// @Success 200 {object} response.Response "修改成功"
// @Router /system/user/profile/updatePwd [put]
// @Security BearerAuth
func (h *UserProfileHandler) UpdatePwd(c *gin.Context) {
	var body model.ProfilePasswordBody
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusOK, response.Error("请输入旧密码，新密码至少 6 个字符且不超过 20 字节"))
		return
	}
	if err := h.profileSvc.UpdatePwd(c, &body); err != nil {
		profileError(c, err)
		return
	}
	c.JSON(http.StatusOK, response.Success(nil))
}

// Avatar 上传头像，对标原项目 SysProfileController.avatar()
// @Summary 上传本人头像
// @Tags 个人中心
// @Accept multipart/form-data
// @Produce json
// @Param avatarfile formData file true "JPG 或 PNG，最大 5 MB，宽高不超过 2048 像素"
// @Success 200 {object} response.Response{imgUrl=string} "上传成功"
// @Router /system/user/profile/avatar [post]
// @Security BearerAuth
func (h *UserProfileHandler) Avatar(c *gin.Context) {
	// 额外预留 64 KB 给表单边界和请求头
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, service.MaxAvatarSize+64*1024)
	file, header, err := c.Request.FormFile("avatarfile")
	if err != nil {
		profileError(c, service.ErrProfileAvatar)
		return
	}
	defer file.Close()
	if header.Size > service.MaxAvatarSize {
		profileError(c, service.ErrProfileAvatar)
		return
	}
	path, err := h.profileSvc.Avatar(c, file)
	if err != nil {
		profileError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": response.CodeSuccess, "msg": "上传成功", "imgUrl": path})
}

// AvatarFile 读取个人中心生成的头像
// @Summary 获取头像图片
// @Tags 个人中心
// @Produce image/png
// @Param filename path string true "头像文件名"
// @Success 200 {file} file "头像图片"
// @Failure 404 {string} string "头像不存在"
// @Router /profile/avatar/{filename} [get]
func (h *UserProfileHandler) AvatarFile(c *gin.Context) {
	file, err := h.profileSvc.OpenAvatar(c.Param("filename"))
	if err != nil {
		c.Status(http.StatusNotFound)
		return
	}
	defer file.Close()
	c.Header("X-Content-Type-Options", "nosniff")
	c.DataFromReader(http.StatusOK, -1, "image/png", file, nil)
}
