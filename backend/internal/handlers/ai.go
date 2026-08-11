package handlers

import (
	"encoding/json"

	"edugraderai/backend/internal/config"
	"edugraderai/backend/internal/models"
	"edugraderai/backend/internal/response"
	"edugraderai/backend/internal/services"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type AIHandler struct {
	db         *gorm.DB
	uploadRoot string
}

func NewAIHandler(db *gorm.DB, uploadRoot string) *AIHandler {
	if uploadRoot == "" {
		uploadRoot = "uploads"
	}
	return &AIHandler{db: db, uploadRoot: uploadRoot}
}

type recognizeHomeworkImageRequest struct {
	FileID       uint `json:"fileId" binding:"required"`
	HomeworkID   uint `json:"homeworkId" binding:"required"`
	SubmissionID uint `json:"submissionId"`
}

func (h *AIHandler) RecognizeHomeworkImage(c *gin.Context) {
	userID := c.GetUint("userId")
	var req recognizeHomeworkImageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	var file models.File
	if err := h.db.First(&file, req.FileID).Error; err != nil {
		response.NotFound(c, "file not found")
		return
	}
	if file.OwnerID != userID {
		response.Forbidden(c, "file access denied")
		return
	}
	var hw models.Homework
	if err := h.db.First(&hw, req.HomeworkID).Error; err != nil {
		response.NotFound(c, "homework not found")
		return
	}
	if hw.Status != "published" {
		response.BadRequest(c, "homework is not published")
		return
	}
	role, _ := c.Get("role")
	if role == "student" && !studentInClass(h.db, userID, hw.ClassID) {
		response.Forbidden(c, "not in this class")
		return
	}

	var questions []models.HomeworkQuestion
	h.db.Where("homework_id = ?", req.HomeworkID).Order("question_no ASC").Find(&questions)

	qwenCfg := config.Get().Qwen
	useMock := qwenCfg.APIKey == "" && qwenCfg.UseMockWhenNoKey
	if useMock {
		items, avgConf := mockQwenRecognition(h.db, req.HomeworkID)
		ocrJSON, _ := json.Marshal(items)
		h.db.Model(&file).Updates(map[string]interface{}{
			"ocr_status":      "success",
			"ocr_provider":    "qwen",
			"ocr_confidence":  avgConf,
			"ocr_result_json": string(ocrJSON),
			"related_type":    "homework",
			"related_id":      req.HomeworkID,
		})
		response.OK(c, gin.H{
			"fileId":     file.ID,
			"ocrStatus":  "success",
			"provider":   "qwen",
			"confidence": avgConf,
			"items":      items,
			"mock":       true,
		})
		return
	}

	if qwenCfg.APIKey == "" {
		response.Internal(c, "qwen api_key is empty; configure QWEN_API_KEY or enable use_mock_when_no_key")
		return
	}

	visionItems, avgConf, err := services.RecognizeHomeworkImage(h.uploadRoot, file.FileURL, questions, qwenCfg)
	if err != nil {
		h.db.Model(&file).Updates(map[string]interface{}{
			"ocr_status":        "failed",
			"ocr_error_message": err.Error(),
		})
		response.Internal(c, "qwen recognition failed: "+err.Error())
		return
	}

	items := services.MapVisionItemsToAPI(visionItems, questions)
	ocrJSON, _ := json.Marshal(items)
	h.db.Model(&file).Updates(map[string]interface{}{
		"ocr_status":      "success",
		"ocr_provider":    "qwen",
		"ocr_confidence":  avgConf,
		"ocr_result_json": string(ocrJSON),
		"related_type":    "homework",
		"related_id":      req.HomeworkID,
	})
	response.OK(c, gin.H{
		"fileId":     file.ID,
		"ocrStatus":  "success",
		"provider":   "qwen",
		"confidence": avgConf,
		"items":      items,
		"mock":       false,
	})
}

func mockQwenRecognition(db *gorm.DB, homeworkID uint) ([]gin.H, float64) {
	var questions []models.HomeworkQuestion
	db.Where("homework_id = ?", homeworkID).Order("question_no ASC").Find(&questions)
	items := make([]gin.H, 0, len(questions))
	var sum float64
	for _, q := range questions {
		conf := 0.92
		status := "matched"
		recognized := q.StandardAnswer
		if q.QuestionType == "short_answer" || q.QuestionType == "essay" {
			conf = 0.72
			status = "low_confidence"
			recognized = ""
		}
		sum += conf
		items = append(items, gin.H{
			"questionNo":       q.QuestionNo,
			"questionId":       q.ID,
			"recognizedAnswer": recognized,
			"confidence":       conf,
			"status":           status,
		})
	}
	avg := 0.0
	if len(questions) > 0 {
		avg = sum / float64(len(questions))
	}
	return items, avg
}