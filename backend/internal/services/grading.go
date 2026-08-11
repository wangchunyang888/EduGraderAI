package services

import (
	"strings"
	"time"

	"edugraderai/backend/internal/models"

	"gorm.io/gorm"
)

type GradingService struct {
	db *gorm.DB
}

type GradeResult struct {
	Score             float64
	IsCorrect         bool
	Confidence        float64
	Comment           string
	ErrorType         string
	KnowledgePoints   string
	ReviewStatus      string
	NeedTeacherReview bool
}

func NewGradingService(db *gorm.DB) *GradingService {
	return &GradingService{db: db}
}

func (s *GradingService) GradeSubmission(submissionID uint) error {
	var answers []models.SubmissionAnswer
	if err := s.db.Where("submission_id = ?", submissionID).Find(&answers).Error; err != nil {
		return err
	}

	s.db.Model(&models.HomeworkSubmission{}).Where("id = ?", submissionID).Update("status", "grading")

	for _, answer := range answers {
		var question models.HomeworkQuestion
		if err := s.db.First(&question, answer.QuestionID).Error; err != nil {
			return err
		}

		result := s.gradeAnswer(question, answer.StudentAnswer)
		isCorrect := result.IsCorrect
		updates := map[string]interface{}{
			"ai_score":         result.Score,
			"final_score":      result.Score,
			"ai_comment":       result.Comment,
			"final_comment":    result.Comment,
			"confidence":       result.Confidence,
			"is_correct":       &isCorrect,
			"review_status":    result.ReviewStatus,
			"error_type":       result.ErrorType,
			"knowledge_points": result.KnowledgePoints,
		}
		if err := s.db.Model(&models.SubmissionAnswer{}).Where("id = ?", answer.ID).Updates(updates).Error; err != nil {
			return err
		}

		if question.QuestionType == "short_answer" || question.QuestionType == "fill_blank" {
			s.db.Create(&models.AIGradingLog{
				SubmissionID: submissionID,
				AnswerID:     answer.ID,
				QuestionID:   question.ID,
				ModelName:    "mock-mvp-grader",
				PromptText:   "MVP mock grading",
				AIResponse:   result.Comment,
				Confidence:   result.Confidence,
				LatencyMS:    100,
				Success:      true,
			})
		}
	}

	return s.RecalculateSubmission(submissionID)
}

func (s *GradingService) RecalculateSubmission(submissionID uint) error {
	var answers []models.SubmissionAnswer
	if err := s.db.Where("submission_id = ?", submissionID).Find(&answers).Error; err != nil {
		return err
	}

	var total float64
	var confidenceSum float64
	needReviewCount := 0
	for _, answer := range answers {
		total += answer.FinalScore
		confidenceSum += answer.Confidence
		if answer.ReviewStatus == "need_review" {
			needReviewCount++
		}
	}

	avgConfidence := 0.0
	if len(answers) > 0 {
		avgConfidence = confidenceSum / float64(len(answers))
	}

	updates := map[string]interface{}{
		"total_score":       total,
		"avg_confidence":    avgConfidence,
		"need_review_count": needReviewCount,
	}

	var sub models.HomeworkSubmission
	if err := s.db.Select("status").First(&sub, submissionID).Error; err != nil {
		return err
	}
	// 成绩已发布给学生后，订正只更新分数，不能把 status 改回 ai_graded，否则其余错题无法继续订正。
	if sub.Status != "published" && sub.Status != "returned" {
		status := "ai_graded"
		if needReviewCount > 0 {
			status = "need_review"
		}
		updates["status"] = status
	}

	return s.db.Model(&models.HomeworkSubmission{}).Where("id = ?", submissionID).Updates(updates).Error
}

func (s *GradingService) CheckCorrection(studentID uint, answer models.SubmissionAnswer, correctedAnswer string) models.CorrectionRecord {
	var question models.HomeworkQuestion
	s.db.First(&question, answer.QuestionID)

	result := s.gradeAnswer(question, correctedAnswer)
	isCorrect := result.IsCorrect
	return models.CorrectionRecord{
		AnswerID:        answer.ID,
		StudentID:       studentID,
		OldAnswer:       answer.StudentAnswer,
		CorrectedAnswer: correctedAnswer,
		CorrectedScore:  result.Score,
		IsCorrect:       &isCorrect,
		AIFeedback:      result.Comment,
		Status:          "ai_checked",
	}
}

func (s *GradingService) gradeAnswer(question models.HomeworkQuestion, studentAnswer string) GradeResult {
	normalizedStudent := normalize(studentAnswer)
	normalizedStandard := normalize(question.StandardAnswer)

	switch question.QuestionType {
	case "single_choice", "true_false", "multiple_choice":
		if normalizedStudent == normalizedStandard {
			return correct(question.Score, 0.99, "回答正确。", question.KnowledgePoints)
		}
		return wrong(0, 0.99, "答案不正确，请对照标准答案订正。", "基础判断错误", question.KnowledgePoints, "auto_pass")
	case "fill_blank":
		if normalizedStudent == normalizedStandard {
			return correct(question.Score, 0.95, "回答正确。", question.KnowledgePoints)
		}
		if strings.Contains(normalizedStandard, normalizedStudent) && normalizedStudent != "" {
			return GradeResult{Score: question.Score * 0.5, IsCorrect: false, Confidence: 0.78, Comment: "答案接近，但表达不完整，请教师复核。", ErrorType: "表达不完整", KnowledgePoints: question.KnowledgePoints, ReviewStatus: "need_review", NeedTeacherReview: true}
		}
		return wrong(0, 0.88, "答案不正确，请重新检查关键概念或计算过程。", "概念或计算错误", question.KnowledgePoints, "auto_pass")
	case "short_answer":
		if normalizedStudent == normalizedStandard {
			return correct(question.Score, 0.92, "要点完整，回答正确。", question.KnowledgePoints)
		}
		if normalizedStudent != "" && overlap(normalizedStudent, normalizedStandard) {
			return GradeResult{Score: question.Score * 0.7, IsCorrect: false, Confidence: 0.82, Comment: "回答包含部分关键点，但还不完整，建议教师复核。", ErrorType: "要点不完整", KnowledgePoints: question.KnowledgePoints, ReviewStatus: "need_review", NeedTeacherReview: true}
		}
		return GradeResult{Score: question.Score * 0.3, IsCorrect: false, Confidence: 0.75, Comment: "回答与参考答案差异较大，建议重新梳理答题要点。", ErrorType: "要点缺失", KnowledgePoints: question.KnowledgePoints, ReviewStatus: "need_review", NeedTeacherReview: true}
	default:
		return GradeResult{Score: 0, IsCorrect: false, Confidence: 0.5, Comment: "该题型需要教师复核。", ErrorType: "需要人工判断", KnowledgePoints: question.KnowledgePoints, ReviewStatus: "need_review", NeedTeacherReview: true}
	}
}

func correct(score, confidence float64, comment, knowledgePoints string) GradeResult {
	return GradeResult{Score: score, IsCorrect: true, Confidence: confidence, Comment: comment, KnowledgePoints: knowledgePoints, ReviewStatus: "auto_pass"}
}

func wrong(score, confidence float64, comment, errorType, knowledgePoints, reviewStatus string) GradeResult {
	return GradeResult{Score: score, IsCorrect: false, Confidence: confidence, Comment: comment, ErrorType: errorType, KnowledgePoints: knowledgePoints, ReviewStatus: reviewStatus}
}

func normalize(value string) string {
	value = strings.TrimSpace(value)
	value = strings.ToLower(value)
	value = strings.ReplaceAll(value, " ", "")
	value = strings.ReplaceAll(value, "，", ",")
	return value
}

func overlap(a, b string) bool {
	if len([]rune(a)) < 2 || len([]rune(b)) < 2 {
		return false
	}
	for _, r := range a {
		if strings.ContainsRune(b, r) {
			return true
		}
	}
	return false
}

func NowPtr() *time.Time {
	now := time.Now()
	return &now
}
