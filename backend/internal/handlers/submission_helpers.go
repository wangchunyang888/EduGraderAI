package handlers

import (
	"errors"
	"time"

	"edugraderai/backend/internal/models"
	"edugraderai/backend/internal/response"
	"edugraderai/backend/internal/services"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type answerPayload struct {
	QuestionID    uint
	StudentAnswer string
}

var (
	ErrHomeworkNotPublished = errors.New("homework is not published")
	ErrNotInClass           = errors.New("not in this class")
	ErrInvalidQuestion      = errors.New("invalid questionId in answers")
	ErrAlreadyPublished     = errors.New("homework result already published, cannot resubmit")
	ErrHomeworkNotFound     = errors.New("homework not found")
)

func persistHomeworkSubmission(db *gorm.DB, grading *services.GradingService, studentID, homeworkID uint, answers []answerPayload, sourceFileID *uint) (models.HomeworkSubmission, error) {
	var hw models.Homework
	if err := db.First(&hw, homeworkID).Error; err != nil {
		return models.HomeworkSubmission{}, ErrHomeworkNotFound
	}
	if hw.Status != "published" {
		return models.HomeworkSubmission{}, ErrHomeworkNotPublished
	}
	if !studentInClass(db, studentID, hw.ClassID) {
		return models.HomeworkSubmission{}, ErrNotInClass
	}

	var questions []models.HomeworkQuestion
	db.Where("homework_id = ?", hw.ID).Find(&questions)
	qMap := map[uint]models.HomeworkQuestion{}
	for _, q := range questions {
		qMap[q.ID] = q
	}
	for _, a := range answers {
		if _, ok := qMap[a.QuestionID]; !ok {
			return models.HomeworkSubmission{}, ErrInvalidQuestion
		}
	}

	var subs []models.HomeworkSubmission
	if err := db.Where("homework_id = ? AND student_id = ?", homeworkID, studentID).Limit(1).Find(&subs).Error; err != nil {
		return models.HomeworkSubmission{}, err
	}
	var sub models.HomeworkSubmission
	now := time.Now()
	if len(subs) == 0 {
		sub = models.HomeworkSubmission{
			HomeworkID:   homeworkID,
			StudentID:    studentID,
			SubmitTime:   now,
			Status:       "submitted",
			SourceFileID: sourceFileID,
		}
		if err := db.Create(&sub).Error; err != nil {
			return models.HomeworkSubmission{}, err
		}
	} else {
		sub = subs[0]
		if sub.Status == "published" {
			return models.HomeworkSubmission{}, ErrAlreadyPublished
		}
		updates := map[string]interface{}{
			"submit_time": now,
			"status":      "submitted",
		}
		if sourceFileID != nil {
			updates["source_file_id"] = *sourceFileID
		}
		db.Model(&sub).Updates(updates)
		db.Where("submission_id = ?", sub.ID).Delete(&models.SubmissionAnswer{})
	}

	for _, a := range answers {
		row := models.SubmissionAnswer{
			SubmissionID:  sub.ID,
			QuestionID:    a.QuestionID,
			StudentAnswer: a.StudentAnswer,
			ReviewStatus:  "need_review",
		}
		if err := db.Create(&row).Error; err != nil {
			return models.HomeworkSubmission{}, err
		}
	}

	db.Model(&sub).Update("status", "grading")
	if err := grading.GradeSubmission(sub.ID); err != nil {
		return models.HomeworkSubmission{}, err
	}
	_ = db.First(&sub, sub.ID)
	return sub, nil
}

func mapSubmitError(c *gin.Context, err error) bool {
	switch {
	case errors.Is(err, ErrHomeworkNotFound):
		response.NotFound(c, "homework not found")
	case errors.Is(err, ErrHomeworkNotPublished):
		response.BadRequest(c, err.Error())
	case errors.Is(err, ErrNotInClass):
		response.Forbidden(c, err.Error())
	case errors.Is(err, ErrInvalidQuestion):
		response.BadRequest(c, err.Error())
	case errors.Is(err, ErrAlreadyPublished):
		response.BadRequest(c, err.Error())
	default:
		return false
	}
	return true
}