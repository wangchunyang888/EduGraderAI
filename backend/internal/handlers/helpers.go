package handlers

import (
	"encoding/json"
	"errors"
	"strconv"
	"strings"
	"time"

	"edugraderai/backend/internal/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func paramUint(c *gin.Context, names ...string) (uint, error) {
	for _, name := range names {
		s := c.Param(name)
		if s == "" {
			continue
		}
		v, err := strconv.ParseUint(s, 10, 64)
		if err != nil {
			return 0, err
		}
		return uint(v), nil
	}
	return 0, strconv.ErrSyntax
}

func parseUintParam(c *gin.Context, names ...string) (uint, error) {
	if len(names) == 0 {
		names = []string{"id"}
	}
	return paramUint(c, names...)
}

func parseIDParam(c *gin.Context) (uint, error) {
	return parseUintParam(c, "id")
}

func formatTime(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.Format("2006-01-02 15:04:05")
}

func nullIfEmpty(s string) interface{} {
	if s == "" {
		return nil
	}
	return s
}

// optionsToJSON 非选择题返回 nil，避免 MySQL JSON 列写入空字符串报错。
func optionsToJSON(v interface{}) *string {
	if v == nil {
		return nil
	}
	switch t := v.(type) {
	case string:
		s := strings.TrimSpace(t)
		if s == "" {
			return nil
		}
		return &s
	default:
		b, err := json.Marshal(v)
		if err != nil || len(b) == 0 || string(b) == "null" {
			return nil
		}
		s := string(b)
		return &s
	}
}

func parseOptionsJSON(raw *string) interface{} {
	if raw == nil || strings.TrimSpace(*raw) == "" {
		return nil
	}
	var v interface{}
	if err := json.Unmarshal([]byte(*raw), &v); err != nil {
		return *raw
	}
	return v
}

func teacherOwnsClass(db *gorm.DB, teacherID, classID uint) bool {
	var class models.Class
	if err := db.Where("id = ? AND teacher_id = ?", classID, teacherID).First(&class).Error; err != nil {
		return false
	}
	return true
}

func teacherOwnsHomework(db *gorm.DB, teacherID, homeworkID uint) (models.Homework, error) {
	var hw models.Homework
	err := db.Where("id = ? AND teacher_id = ?", homeworkID, teacherID).First(&hw).Error
	return hw, err
}

func studentInClass(db *gorm.DB, studentID, classID uint) bool {
	var rel models.ClassStudent
	err := db.Where("class_id = ? AND student_id = ?", classID, studentID).First(&rel).Error
	return err == nil
}

func studentOwnsSubmission(db *gorm.DB, studentID, submissionID uint) (models.HomeworkSubmission, error) {
	var sub models.HomeworkSubmission
	err := db.Where("id = ? AND student_id = ?", submissionID, studentID).First(&sub).Error
	return sub, err
}

func studentOwnsAnswer(db *gorm.DB, studentID, answerID uint) (models.SubmissionAnswer, error) {
	var answer models.SubmissionAnswer
	err := db.Where("id = ?", answerID).First(&answer).Error
	if err != nil {
		return answer, err
	}
	var sub models.HomeworkSubmission
	if err := db.First(&sub, answer.SubmissionID).Error; err != nil {
		return answer, err
	}
	if sub.StudentID != studentID {
		return answer, errors.New("forbidden")
	}
	return answer, nil
}

func classStudentCount(db *gorm.DB, classID uint) int64 {
	var n int64
	db.Model(&models.ClassStudent{}).Where("class_id = ?", classID).Count(&n)
	return n
}