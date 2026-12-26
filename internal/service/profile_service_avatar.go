package service

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"image"
	_ "image/jpeg"
	"image/png"
	"io"
	"log"
	"os"
	"regexp"
	"strings"

	"github.com/gin-gonic/gin"
)

const (
	MaxAvatarSize = 5 << 20
	avatarDir     = "uploads/avatar"
	avatarPrefix  = "/profile/avatar/"
)

var avatarFilename = regexp.MustCompile(`^[0-9a-f]{32}\.png$`)

// decodeAvatar 限制原始字节数，解码前检查真实格式和尺寸
func decodeAvatar(file io.Reader) (image.Image, error) {
	data, err := io.ReadAll(io.LimitReader(file, MaxAvatarSize+1))
	if err != nil || len(data) > MaxAvatarSize {
		return nil, ErrProfileAvatar
	}
	config, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || (format != "jpeg" && format != "png") || config.Width <= 0 || config.Height <= 0 || config.Width > 2048 || config.Height > 2048 {
		return nil, ErrProfileAvatar
	}
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, ErrProfileAvatar
	}
	return img, nil
}

// openAvatarDir 将文件读写限制在项目内的头像目录
func openAvatarDir(create bool) (*os.Root, error) {
	root, err := os.OpenRoot(".")
	if err != nil {
		return nil, err
	}
	defer root.Close()
	if create {
		if err := root.MkdirAll(avatarDir, 0750); err != nil {
			return nil, err
		}
	}
	return root.OpenRoot(avatarDir)
}

// removeAvatar 只清理由本服务生成的文件
func removeAvatar(dir *os.Root, path string) {
	name, ok := strings.CutPrefix(path, avatarPrefix)
	if !ok || !avatarFilename.MatchString(name) {
		return
	}
	if err := dir.Remove(name); err != nil && !os.IsNotExist(err) {
		log.Printf("[ERROR] 清理用户头像失败: %T", err)
	}
}

// Avatar 统一重编码为 PNG，写入成功后替换数据库路径
func (s *ProfileService) Avatar(c *gin.Context, file io.Reader) (string, error) {
	userID, err := profileUserID(c)
	if err != nil {
		return "", err
	}
	img, err := decodeAvatar(file)
	if err != nil {
		return "", err
	}
	dir, err := openAvatarDir(true)
	if err != nil {
		return "", err
	}
	defer dir.Close()
	var id [16]byte
	rand.Read(id[:])
	name := hex.EncodeToString(id[:]) + ".png"
	path := avatarPrefix + name
	out, err := dir.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return "", err
	}
	encodeErr := png.Encode(out, img)
	if err := errors.Join(encodeErr, out.Close()); err != nil {
		removeAvatar(dir, path)
		return "", err
	}
	previous, err := s.repo.UpdateAvatar(userID, path)
	if err != nil {
		removeAvatar(dir, path)
		return "", err
	}
	removeAvatar(dir, previous)
	return path, nil
}

// OpenAvatar 只允许读取随机文件名对应的普通图片文件
func (s *ProfileService) OpenAvatar(name string) (*os.File, error) {
	if !avatarFilename.MatchString(name) {
		return nil, os.ErrNotExist
	}
	dir, err := openAvatarDir(false)
	if err != nil {
		return nil, err
	}
	defer dir.Close()
	info, err := dir.Lstat(name)
	if err != nil || !info.Mode().IsRegular() {
		return nil, os.ErrNotExist
	}
	return dir.Open(name)
}
