package handlers

import (
	"edugraderai/backend/internal/models"
	"edugraderai/backend/internal/response"
	"edugraderai/backend/internal/services"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type StudentHandler struct {
	db      *gorm.DB
	grading *services.GradingService
}

func NewStudentHandler(db *gorm.DB, grading *services.GradingService) *StudentHandler {
	return &StudentHandler{db: db, grading: grading}
}

func (h *StudentHandler) ListHomeworks(c *gin.Context) {
	studentID := c.GetUint("userId")
	var classIDs []uint
	h.db.Model(&models.ClassStudent{}).Where("student_id = ?", studentID).Pluck("class_id", &classIDs)
	if len(classIDs) == 0 {
		response.OK(c, gin.H{"items": []gin.H{}})
		return
	}
	var list []models.Homework
	h.db.Where("class_id IN ? AND status = ?", classIDs, "published").Order("id DESC").Find(&list)
	items := make([]gin.H, 0, len(list))
	for _, hw := range list {
		var class models.Class
		_ = h.db.First(&class, hw.ClassID)
		displayStatus := "todo"
		var submissionID interface{}
		var totalScore interface{}
		var subs []models.HomeworkSubmission
		h.db.Where("homework_id = ? AND student_id = ?", hw.ID, studentID).Limit(1).Find(&subs)
		if len(subs) > 0 {
			sub := subs[0]
			submissionID = sub.ID
			totalScore = sub.TotalScore
			displayStatus = mapSubmissionDisplayStatus(sub, h.db)
		}
		items = append(items, gin.H{
			"homeworkId":   hw.ID,
			"title":        hw.Title,
			"subject":      hw.Subject,
			"className":    class.ClassName,
			"deadline":     formatTime(hw.Deadline),
			"status":       displayStatus,
			"submissionId": submissionID,
			"totalScore":   totalScore,
		})
	}
	response.OK(c, gin.H{"items": items})
}

// submissionNeedsCorrection 仍有错题且该题没有「订正正确」记录时视为待订正。
func submissionNeedsCorrection(submissionID uint, db *gorm.DB) bool {
	var answers []models.SubmissionAnswer
	db.Where("submission_id = ?", submissionID).Find(&answers)
	for _, a := range answers {
		if a.IsCorrect == nil || *a.IsCorrect {
			continue
		}
		var okCount int64
		db.Model(&models.CorrectionRecord{}).
			Where("answer_id = ? AND is_correct = ?", a.ID, true).
			Count(&okCount)
		if okCount == 0 {
			return true
		}
	}
	return false
}

func answerNeedsCorrection(answer models.SubmissionAnswer, db *gorm.DB) bool {
	if answer.IsCorrect == nil || *answer.IsCorrect {
		return false
	}
	var okCount int64
	db.Model(&models.CorrectionRecord{}).
		Where("answer_id = ? AND is_correct = ?", answer.ID, true).
		Count(&okCount)
	return okCount == 0
}

func mapSubmissionDisplayStatus(sub models.HomeworkSubmission, db *gorm.DB) string {
	switch sub.Status {
	case "submitted", "grading":
		return "grading"
	case "ai_graded", "need_review", "reviewed":
		return "graded"
	case "published":
		if submissionNeedsCorrection(sub.ID, db) {
			return "need_correction"
		}
		return "done"
	default:
		return "submitted"
	}
}

func (h *StudentHandler) GetHomework(c *gin.Context) {
	studentID := c.GetUint("userId")
	homeworkID, err := parseIDParam(c)
	if err != nil {
		response.BadRequest(c, "invalid homework id")
		return
	}
	var hw models.Homework
	if err := h.db.First(&hw, homeworkID).Error; err != nil {
		response.NotFound(c, "homework not found")
		return
	}
	if hw.Status != "published" {
		response.BadRequest(c, "homework is not available")
		return
	}
	if !studentInClass(h.db, studentID, hw.ClassID) {
		response.Forbidden(c, "not in this class")
		return
	}
	var questions []models.HomeworkQuestion
	h.db.Where("homework_id = ?", hw.ID).Order("question_no ASC").Find(&questions)
	qItems := make([]gin.H, 0, len(questions))
	for _, q := range questions {
		qItems = append(qItems, gin.H{
			"id":              q.ID,
			"questionNo":      q.QuestionNo,
			"questionType":    q.QuestionType,
			"questionContent": q.QuestionContent,
			"optionsJson":     parseOptionsJSON(q.OptionsJSON),
			"score":           q.Score,
		})
	}
	response.OK(c, gin.H{
		"id":          hw.ID,
		"title":       hw.Title,
		"subject":     hw.Subject,
		"description": hw.Description,
		"deadline":    formatTime(hw.Deadline),
		"questions":   qItems,
	})
}

type submitAnswerItem struct {
	QuestionID    uint   `json:"questionId" binding:"required"`
	StudentAnswer string `json:"studentAnswer"`
}

type submitHomeworkRequest struct {
	Answers []submitAnswerItem `json:"answers" binding:"required,min=1"`
}

func (h *StudentHandler) SubmitHomework(c *gin.Context) {
	studentID := c.GetUint("userId")
	homeworkID, err := parseIDParam(c)
	if err != nil {
		response.BadRequest(c, "invalid homework id")
		return
	}
	var req submitHomeworkRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	payload := make([]answerPayload, 0, len(req.Answers))
	for _, a := range req.Answers {
		payload = append(payload, answerPayload{QuestionID: a.QuestionID, StudentAnswer: a.StudentAnswer})
	}
	sub, err := persistHomeworkSubmission(h.db, h.grading, studentID, homeworkID, payload, nil)
	if mapSubmitError(c, err) {
		return
	}
	if err != nil {
		response.Internal(c, "submit failed")
		return
	}
	response.OK(c, gin.H{"submissionId": sub.ID, "status": sub.Status})
}

type recognitionAnswerItem struct {
	QuestionID              uint    `json:"questionId" binding:"required"`
	StudentAnswer           string  `json:"studentAnswer"`
	Source                  string  `json:"source"`
	RecognitionConfidence   float64 `json:"recognitionConfidence"`
}

type submitByRecognitionRequest struct {
	FileID  uint                    `json:"fileId" binding:"required"`
	Answers []recognitionAnswerItem `json:"answers" binding:"required,min=1"`
}

func (h *StudentHandler) SubmitByRecognition(c *gin.Context) {
	studentID := c.GetUint("userId")
	homeworkID, err := parseIDParam(c)
	if err != nil {
		response.BadRequest(c, "invalid homework id")
		return
	}
	var req submitByRecognitionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	var file models.File
	if err := h.db.First(&file, req.FileID).Error; err != nil {
		response.NotFound(c, "file not found")
		return
	}
	if file.OwnerID != studentID {
		response.Forbidden(c, "file access denied")
		return
	}
	payload := make([]answerPayload, 0, len(req.Answers))
	for _, a := range req.Answers {
		payload = append(payload, answerPayload{QuestionID: a.QuestionID, StudentAnswer: a.StudentAnswer})
	}
	fid := req.FileID
	sub, err := persistHomeworkSubmission(h.db, h.grading, studentID, homeworkID, payload, &fid)
	if mapSubmitError(c, err) {
		return
	}
	if err != nil {
		response.Internal(c, "submit failed")
		return
	}
	for _, a := range req.Answers {
		if a.RecognitionConfidence > 0 && a.RecognitionConfidence < 0.80 {
			var ans models.SubmissionAnswer
			if err := h.db.Where("submission_id = ? AND question_id = ?", sub.ID, a.QuestionID).First(&ans).Error; err == nil {
				if ans.ReviewStatus == "auto_pass" {
					h.db.Model(&ans).Update("review_status", "need_review")
				}
			}
		}
	}
	_ = h.grading.RecalculateSubmission(sub.ID)
	_ = h.db.First(&sub, sub.ID)
	response.OK(c, gin.H{"submissionId": sub.ID, "status": sub.Status})
}

func (h *StudentHandler) GetResult(c *gin.Context) {
	studentID := c.GetUint("userId")
	submissionID, err := parseIDParam(c)
	if err != nil {
		response.BadRequest(c, "invalid submission id")
		return
	}
	sub, err := studentOwnsSubmission(h.db, studentID, submissionID)
	if err != nil {
		response.Forbidden(c, "submission not found")
		return
	}
	allowView := sub.Status == "published" || sub.Status == "returned" ||
		sub.Status == "ai_graded" || sub.Status == "need_review" || sub.Status == "reviewed"
	if !allowView {
		response.BadRequest(c, "result not ready yet")
		return
	}
	var answers []models.SubmissionAnswer
	h.db.Where("submission_id = ?", sub.ID).Find(&answers)
	answerItems := make([]gin.H, 0, len(answers))
	for _, a := range answers {
		var q models.HomeworkQuestion
		_ = h.db.First(&q, a.QuestionID)
		canCorrect := sub.Status == "published" && answerNeedsCorrection(a, h.db)
		answerItems = append(answerItems, gin.H{
			"answerId":        a.ID,
			"questionNo":      q.QuestionNo,
			"questionType":    q.QuestionType,
			"questionContent": q.QuestionContent,
			"studentAnswer":   a.StudentAnswer,
			"standardAnswer":  q.StandardAnswer,
			"finalScore":      a.FinalScore,
			"score":           q.Score,
			"isCorrect":       a.IsCorrect,
			"finalComment":    a.FinalComment,
			"errorType":       nullIfEmpty(a.ErrorType),
			"knowledgePoints": coalesce(a.KnowledgePoints, q.KnowledgePoints),
			"canCorrect":      canCorrect,
		})
	}
	response.OK(c, gin.H{
		"submissionId": sub.ID,
		"status":       sub.Status,
		"totalScore":   sub.TotalScore,
		"answers":      answerItems,
	})
}

type correctionRequest struct {
	CorrectedAnswer string `json:"correctedAnswer" binding:"required"`
}

func (h *StudentHandler) SubmitCorrection(c *gin.Context) {
	studentID := c.GetUint("userId")
	answerID, err := parseIDParam(c)
	if err != nil {
		response.BadRequest(c, "invalid answer id")
		return
	}
	answer, err := studentOwnsAnswer(h.db, studentID, answerID)
	if err != nil {
		response.Forbidden(c, "answer not found")
		return
	}
	var sub models.HomeworkSubmission
	if err := h.db.First(&sub, answer.SubmissionID).Error; err != nil {
		response.NotFound(c, "submission not found")
		return
	}
	if sub.Status != "published" {
		response.BadRequest(c, "corrections only allowed after result is published")
		return
	}
	var req correctionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	var attemptNo int64
	h.db.Model(&models.CorrectionRecord{}).Where("answer_id = ?", answerID).Count(&attemptNo)
	record := h.grading.CheckCorrection(studentID, answer, req.CorrectedAnswer)
	record.AttemptNo = int(attemptNo) + 1
	if err := h.db.Create(&record).Error; err != nil {
		response.Internal(c, "save correction failed")
		return
	}
	if record.IsCorrect != nil && *record.IsCorrect {
		isCorrect := true
		comment := "订正正确。" + record.AIFeedback
		if err := h.db.Model(&answer).Updates(map[string]interface{}{
			"is_correct":    &isCorrect,
			"final_score":   record.CorrectedScore,
			"final_comment": comment,
			"student_answer": req.CorrectedAnswer,
		}).Error; err != nil {
			response.Internal(c, "update answer after correction failed")
			return
		}
		_ = h.grading.RecalculateSubmission(sub.ID)
	}
	feedback := record.AIFeedback
	if record.IsCorrect != nil && *record.IsCorrect {
		feedback = "订正正确。" + feedback
	}
	response.OK(c, gin.H{
		"correctionId":   record.ID,
		"status":         record.Status,
		"isCorrect":      record.IsCorrect,
		"correctedScore": record.CorrectedScore,
		"aiFeedback":     feedback,
	})
}

func (h *StudentHandler) ListCorrections(c *gin.Context) {
	studentID := c.GetUint("userId")
	var records []models.CorrectionRecord
	if err := h.db.Where("student_id = ?", studentID).Order("id DESC").Find(&records).Error; err != nil {
		response.Internal(c, "query corrections failed")
		return
	}
	items := make([]gin.H, 0, len(records))
	for _, rec := range records {
		var answer models.SubmissionAnswer
		if err := h.db.First(&answer, rec.AnswerID).Error; err != nil {
			continue
		}
		var q models.HomeworkQuestion
		_ = h.db.First(&q, answer.QuestionID)
		var sub models.HomeworkSubmission
		_ = h.db.First(&sub, answer.SubmissionID)
		var hw models.Homework
		_ = h.db.First(&hw, sub.HomeworkID)
		items = append(items, gin.H{
			"correctionId":    rec.ID,
			"answerId":        rec.AnswerID,
			"homeworkTitle":   hw.Title,
			"questionNo":      q.QuestionNo,
			"attemptNo":       rec.AttemptNo,
			"correctedAnswer": rec.CorrectedAnswer,
			"isCorrect":       rec.IsCorrect,
			"aiFeedback":      rec.AIFeedback,
			"createdAt":       formatTime(rec.CreatedAt),
		})
	}
	response.OK(c, gin.H{"items": items})
}

func coalesce(a, b string) string {
	if a != "" {
		return a
	}
	return b
}