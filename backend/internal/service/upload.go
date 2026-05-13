package service

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

var allowedImageTypes = map[string]string{
	"image/jpeg": ".jpg",
	"image/png":  ".png",
	"image/gif":  ".gif",
	"image/webp": ".webp",
}

type UploadService struct {
	uploadDir string
}

var uploadServiceInstance *UploadService

func GetUploadService(uploadDir string) *UploadService {
	if uploadServiceInstance == nil {
		uploadServiceInstance = &UploadService{uploadDir: uploadDir}
	}
	return uploadServiceInstance
}

func (s *UploadService) EnsureUploadDir() error {
	return os.MkdirAll(s.uploadDir, 0755)
}

func (s *UploadService) ValidateImage(contentType string, size int64, maxSize int64) error {
	if _, ok := allowedImageTypes[contentType]; !ok {
		return fmt.Errorf("不支持的文件类型，仅支持 JPG/PNG/GIF/WebP")
	}
	if size > maxSize {
		return fmt.Errorf("文件大小超过限制（最大 %dMB）", maxSize/1024/1024)
	}
	return nil
}

func (s *UploadService) SaveImage(contentType string, data []byte) (string, error) {
	ext, ok := allowedImageTypes[contentType]
	if !ok {
		return "", fmt.Errorf("不支持的文件类型")
	}

	randBytes := make([]byte, 16)
	if _, err := rand.Read(randBytes); err != nil {
		return "", fmt.Errorf("生成文件名失败")
	}
	filename := hex.EncodeToString(randBytes) + ext

	now := time.Now()
	subDir := filepath.Join(
		fmt.Sprintf("%04d", now.Year()),
		fmt.Sprintf("%02d", now.Month()),
		fmt.Sprintf("%02d", now.Day()),
	)

	fullDir := filepath.Join(s.uploadDir, subDir)
	if err := os.MkdirAll(fullDir, 0755); err != nil {
		return "", fmt.Errorf("创建目录失败")
	}

	fullPath := filepath.Join(fullDir, filename)
	if err := os.WriteFile(fullPath, data, 0644); err != nil {
		return "", fmt.Errorf("保存文件失败")
	}

	urlPath := "/" + strings.ReplaceAll(filepath.Join("uploads", subDir, filename), `\`, "/")
	return urlPath, nil
}
