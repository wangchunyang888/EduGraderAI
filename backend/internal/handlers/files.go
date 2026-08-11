package handlers

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"edugraderai/backend/internal/models"
	"edugraderai/backend/internal/response"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type FileHandler struct {
	db         *gorm.DB
	uploadRoot string
}

func NewFileHandler(db *gorm.DB, uploadRoot string) *FileHandler {
	if uploadRoot == "" {
		uploadRoot = "uploads"
	}
	return &FileHandler{db: db, uploadRoot: uploadRoot}
}

const maxUploadSize = 10 << 20

var allowedUploadTypes = map[string]bool{
	"image/jpeg": true,
	"image/png":  true,
	"image/webp": true,
}

func (h *FileHandler) Upload(c *gin.Context) {
	ownerID := c.GetUint("userId")
	relatedType := c.PostForm("relatedType")
	relatedIDStr := c.PostForm("relatedId")
	var relatedID uint
	if relatedIDStr != "" {
		v, err := parseUintString(relatedIDStr)
		if err != nil {
			response.BadRequest(c, "invalid relatedId")
			return
		}
		relatedID = v
	}

	file, err := c.FormFile("file")
	if err != nil {
		response.BadRequest(c, "file is required")
		return
	}
	if file.Size <= 0 || file.Size > maxUploadSize {
		response.BadRequest(c, "file size must be between 1 byte and 10 MB")
		return
	}
	contentType := file.Header.Get("Content-Type")
	if !allowedUploadTypes[contentType] {
		response.BadRequest(c, "only jpeg, png, and webp images are allowed")
		return
	}

	subdir := time.Now().Format("2006/01")
	dir := filepath.Join(h.uploadRoot, subdir)
	if err := os.MkdirAll(dir, 0755); err != nil {
		response.Internal(c, "create upload dir failed")
		return
	}
	safeName := fmt.Sprintf("%d_%s", time.Now().UnixNano(), filepath.Base(file.Filename))
	dest := filepath.Join(dir, safeName)
	if err := c.SaveUploadedFile(file, dest); err != nil {
		response.Internal(c, "save file failed")
		return
	}
	if detectedType, err := detectFileContentType(dest); err != nil {
		_ = os.Remove(dest)
		response.Internal(c, "inspect file failed")
		return
	} else if !allowedUploadTypes[detectedType] {
		_ = os.Remove(dest)
		response.BadRequest(c, "uploaded file content is not an allowed image type")
		return
	}
	urlPath := "/" + strings.ReplaceAll(filepath.Join(h.uploadRoot, subdir, safeName), "\\", "/")

	row := models.File{
		OwnerID:     ownerID,
		RelatedType: relatedType,
		RelatedID:   relatedID,
		FileURL:     urlPath,
		FileName:    file.Filename,
		FileType:    contentType,
		FileSize:    file.Size,
		OCRStatus:   "pending",
		OCRProvider: "qwen",
	}
	if err := h.db.Create(&row).Error; err != nil {
		response.Internal(c, "save file record failed")
		return
	}
	response.OK(c, gin.H{
		"fileId":    row.ID,
		"fileUrl":   row.FileURL,
		"ocrStatus": row.OCRStatus,
	})
}

func detectFileContentType(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()

	buf := make([]byte, 512)
	n, err := f.Read(buf)
	if err != nil {
		return "", err
	}
	return http.DetectContentType(buf[:n]), nil
}

func parseUintString(s string) (uint, error) {
	var v uint64
	_, err := fmt.Sscanf(s, "%d", &v)
	return uint(v), err
}