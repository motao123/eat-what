package handlers

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"ninimenu/internal/config"
	imgproc "ninimenu/internal/imaging"
	"ninimenu/internal/utils"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

func randomSuffix() string {
	var b [4]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "00000000"
	}
	return hex.EncodeToString(b[:])
}

var allowedImageMIMEs = map[string]bool{
	"image/jpeg": true,
	"image/png":  true,
	"image/webp": true,
}

var allowedImageExts = map[string]string{
	".jpg":  "image/jpeg",
	".jpeg": "image/jpeg",
	".png":  "image/png",
	".webp": "image/webp",
}

func sniffUploadedImage(file *multipart.FileHeader) (string, error) {
	src, err := file.Open()
	if err != nil {
		return "", err
	}
	defer src.Close()

	buf := make([]byte, 512)
	n, err := io.ReadFull(src, buf)
	if err != nil && err != io.ErrUnexpectedEOF && err != io.EOF {
		return "", err
	}
	buf = buf[:n]

	if len(buf) >= 12 && string(buf[0:4]) == "RIFF" && string(buf[8:12]) == "WEBP" {
		return "image/webp", nil
	}
	return http.DetectContentType(buf), nil
}

func validateUploadedImage(file *multipart.FileHeader) (string, error) {
	ext := strings.ToLower(filepath.Ext(file.Filename))
	expectedMIME, ok := allowedImageExts[ext]
	if !ok {
		return "", fmt.Errorf("仅支持 jpg/png/webp 格式")
	}

	mimeType := file.Header.Get("Content-Type")
	if mimeType != "" {
		mediaType, _, err := mime.ParseMediaType(mimeType)
		if err != nil || !allowedImageMIMEs[mediaType] {
			return "", fmt.Errorf("文件类型不正确")
		}
	}

	detectedMIME, err := sniffUploadedImage(file)
	if err != nil {
		return "", fmt.Errorf("读取图片失败")
	}
	if !allowedImageMIMEs[detectedMIME] || detectedMIME != expectedMIME {
		return "", fmt.Errorf("图片内容与格式不匹配")
	}

	if ext == ".jpeg" {
		return ".jpg", nil
	}
	return ext, nil
}

func UploadImage(c *gin.Context) {
	file, err := c.FormFile("image")
	if err != nil {
		utils.BadRequest(c, "请选择图片")
		return
	}

	if file.Size > config.C.MaxUploadSize {
		maxMB := config.C.MaxUploadSize / 1024 / 1024
		utils.BadRequest(c, fmt.Sprintf("图片大小不能超过%dMB", maxMB))
		return
	}

	ext, err := validateUploadedImage(file)
	if err != nil {
		utils.BadRequest(c, err.Error())
		return
	}

	now := time.Now()
	dateDir := now.Format("2006/01/02")
	baseName := fmt.Sprintf("%d-%s", now.UnixMilli(), randomSuffix())

	uploadSubDir := filepath.Join(config.C.UploadDir, dateDir)
	if err := os.MkdirAll(uploadSubDir, 0755); err != nil {
		utils.InternalError(c, "创建上传目录失败")
		return
	}

	backupSubDir := filepath.Join(config.C.BackupDir, dateDir)
	if err := os.MkdirAll(backupSubDir, 0700); err != nil {
		utils.InternalError(c, "创建备份目录失败")
		return
	}

	backupPath := filepath.Join(backupSubDir, baseName+ext)
	if err := c.SaveUploadedFile(file, backupPath); err != nil {
		utils.InternalError(c, "保存原始图片失败")
		return
	}

	compressedPath, err := imgproc.ProcessUpload(
		backupPath, uploadSubDir, baseName,
		config.C.CompressMaxDim, config.C.JpegQuality,
	)
	if err != nil {
		fallbackPath := filepath.Join(uploadSubDir, baseName+ext)
		if renameErr := os.Rename(backupPath, fallbackPath); renameErr != nil {
			utils.InternalError(c, "图片处理失败")
			return
		}
		url := "/uploads/" + dateDir + "/" + baseName + ext
		utils.Success(c, gin.H{"url": url, "filename": baseName + ext})
		return
	}

	filename := filepath.Base(compressedPath)
	url := "/uploads/" + dateDir + "/" + filename
	utils.Success(c, gin.H{"url": url, "filename": filename})
}

func DeleteImage(c *gin.Context) {
	var req struct {
		URL string `json:"url" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, "请提供图片URL")
		return
	}

	relURL := strings.TrimPrefix(req.URL, "/")
	if !strings.HasPrefix(relURL, "uploads/") {
		utils.BadRequest(c, "图片URL无效")
		return
	}

	uploadRoot, err := filepath.Abs(config.C.UploadDir)
	if err != nil {
		utils.InternalError(c, "上传目录无效")
		return
	}
	target, err := filepath.Abs(filepath.Join(uploadRoot, strings.TrimPrefix(relURL, "uploads/")))
	if err != nil {
		utils.BadRequest(c, "图片URL无效")
		return
	}

	rel, err := filepath.Rel(uploadRoot, target)
	if err != nil || rel == "." || strings.HasPrefix(rel, "..") || filepath.IsAbs(rel) {
		utils.BadRequest(c, "图片URL无效")
		return
	}

	if _, err := os.Stat(target); err == nil {
		if err := os.Remove(target); err != nil {
			utils.InternalError(c, "删除失败")
			return
		}
	}

	utils.SuccessMsg(c, "删除成功")
}
