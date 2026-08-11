package handlers

import (
	"strconv"
	"strings"
	"time"

	"edugraderai/backend/internal/models"
	"edugraderai/backend/internal/response"
	"edugraderai/backend/internal/services"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type TeacherHandler struct {
	db      *gorm.DB
	grading *services.GradingService
}

func NewTeacherHandler(db *gorm.DB, grading *services.GradingService) *TeacherHandler {
	return &TeacherHandler{db: db, grading: grading}
}

type createClassRequest struct {
	ClassName string `json:"className" binding:"required"`
	Grade     string `json:"grade"`
}

func (h *TeacherHandler) CreateClass(c *gin.Context) {
	teacherID := c.GetUint("userId")
	var req createClassRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	class := models.Class{
		ClassName: req.ClassName,
		Grade:     req.Grade,
		TeacherID: teacherID,
	}
	if err := h.db.Create(&class).Error; err != nil {
		response.Internal(c, "create class failed")
		return
	}
	response.Created(c, gin.H{
		"id":        class.ID,
		"className": class.ClassName,
		"grade":     class.Grade,
	})
}

func (h *TeacherHandler) Dashboard(c *gin.Context) {
	teacherID := c.GetUint("userId")
	var classIDs []uint
	h.db.Model(&models.Class{}).Where("teacher_id = ?", teacherID).Pluck("id", &classIDs)
	if len(classIDs) == 0 {
		response.OK(c, gin.H{
			"pendingReviewSubmissions": 0,
			"pendingReviewAnswers":     0,
			"awaitingPublishCount":     0,
			"correctionsToView":        0,
			"recentHomeworks":          []gin.H{},
		})
		return
	}
	var homeworkIDs []uint
	h.db.Model(&models.Homework{}).Where("teacher_id = ?", teacherID).Pluck("id", &homeworkIDs)

	var pendingReviewSubmissions int64
	var pendingReviewAnswers int64
	if len(homeworkIDs) > 0 {
		h.db.Model(&models.HomeworkSubmission{}).
			Where("homework_id IN ? AND status = ?", homeworkIDs, "need_review").
			Count(&pendingReviewSubmissions)
		h.db.Model(&models.SubmissionAnswer{}).
			Joins("JOIN homework_submissions ON homework_submissions.id = submission_answers.submission_id").
			Where("homework_submissions.homework_id IN ? AND submission_answers.review_status = ?", homeworkIDs, "need_review").
			Count(&pendingReviewAnswers)
	}

	var awaitingPublishCount int64
	if len(homeworkIDs) > 0 {
		h.db.Model(&models.HomeworkSubmission{}).
			Where("homework_id IN ?", homeworkIDs).
			Where("status IN ?", []string{"ai_graded", "reviewed", "need_review"}).
			Where("need_review_count = 0 OR teacher_reviewed = ?", true).
			Count(&awaitingPublishCount)
	}

	var correctionsToView int64
	h.db.Model(&models.CorrectionRecord{}).
		Joins("JOIN submission_answers ON submission_answers.id = correction_records.answer_id").
		Joins("JOIN homework_submissions ON homework_submissions.id = submission_answers.submission_id").
		Joins("JOIN homeworks ON homeworks.id = homework_submissions.homework_id").
		Where("homeworks.teacher_id = ?", teacherID).
		Count(&correctionsToView)

	var recent []models.Homework
	h.db.Where("teacher_id = ?", teacherID).Order("id DESC").Limit(5).Find(&recent)
	recentItems := make([]gin.H, 0, len(recent))
	for _, hw := range recent {
		studentCount := classStudentCount(h.db, hw.ClassID)
		var submittedCount int64
		h.db.Model(&models.HomeworkSubmission{}).Where("homework_id = ?", hw.ID).Count(&submittedCount)
		var needReview int64
		h.db.Model(&models.HomeworkSubmission{}).Where("homework_id = ?", hw.ID).
			Select("COALESCE(SUM(need_review_count),0)").Scan(&needReview)
		var class models.Class
		_ = h.db.First(&class, hw.ClassID)
		recentItems = append(recentItems, gin.H{
			"id":              hw.ID,
			"title":           hw.Title,
			"className":       class.ClassName,
			"status":          hw.Status,
			"submittedCount":  submittedCount,
			"studentCount":    studentCount,
			"needReviewCount": needReview,
		})
	}

	response.OK(c, gin.H{
		"pendingReviewSubmissions": pendingReviewSubmissions,
		"pendingReviewAnswers":     pendingReviewAnswers,
		"awaitingPublishCount":     awaitingPublishCount,
		"correctionsToView":        correctionsToView,
		"recentHomeworks":          recentItems,
	})
}

// ListSubjects 课程定义（小学常规科目，启用项按 sort_order）
func (h *TeacherHandler) ListSubjects(c *gin.Context) {
	var list []models.Subject
	if err := h.db.Where("is_active = ?", true).Order("sort_order ASC, id ASC").Find(&list).Error; err != nil {
		response.Internal(c, "query subjects failed")
		return
	}
	items := make([]gin.H, 0, len(list))
	for _, s := range list {
		items = append(items, gin.H{
			"id":        s.ID,
			"code":      s.Code,
			"name":      s.Name,
			"sortOrder": s.SortOrder,
		})
	}
	response.OK(c, gin.H{"items": items})
}

func (h *TeacherHandler) ListClasses(c *gin.Context) {
	teacherID := c.GetUint("userId")
	var classes []models.Class
	if err := h.db.Where("teacher_id = ?", teacherID).Find(&classes).Error; err != nil {
		response.Internal(c, "query classes failed")
		return
	}
	items := make([]gin.H, 0, len(classes))
	for _, cl := range classes {
		items = append(items, gin.H{
			"id":           cl.ID,
			"className":    cl.ClassName,
			"grade":        cl.Grade,
			"studentCount": classStudentCount(h.db, cl.ID),
		})
	}
	response.OK(c, gin.H{"items": items})
}

func (h *TeacherHandler) ListClassStudents(c *gin.Context) {
	teacherID := c.GetUint("userId")
	classID, err := paramUint(c, "classId")
	if err != nil {
		response.BadRequest(c, "invalid classId")
		return
	}
	if !teacherOwnsClass(h.db, teacherID, classID) {
		response.Forbidden(c, "class not found or access denied")
		return
	}
	var rels []models.ClassStudent
	if err := h.db.Where("class_id = ?", classID).Find(&rels).Error; err != nil {
		response.Internal(c, "query students failed")
		return
	}
	items := make([]gin.H, 0)
	for _, rel := range rels {
		var u models.User
		if err := h.db.First(&u, rel.StudentID).Error; err != nil {
			continue
		}
		items = append(items, gin.H{
			"id":       u.ID,
			"realName": u.RealName,
			"username": u.Username,
		})
	}
	response.OK(c, gin.H{"items": items})
}

// ListStudents 学生管理：按班级 + 姓名/学号(账号) 模糊查询
func (h *TeacherHandler) ListStudents(c *gin.Context) {
	teacherID := c.GetUint("userId")
	classIDStr := c.Query("classId")
	grade := strings.TrimSpace(c.Query("grade"))
	keyword := strings.TrimSpace(c.Query("keyword"))

	var classIDs []uint
	if classIDStr != "" {
		classID, err := strconv.ParseUint(classIDStr, 10, 64)
		if err != nil {
			response.BadRequest(c, "invalid classId")
			return
		}
		if !teacherOwnsClass(h.db, teacherID, uint(classID)) {
			response.Forbidden(c, "class not found or access denied")
			return
		}
		classIDs = []uint{uint(classID)}
	} else if grade != "" {
		h.db.Model(&models.Class{}).Where("teacher_id = ? AND grade = ?", teacherID, grade).Pluck("id", &classIDs)
	} else {
		h.db.Model(&models.Class{}).Where("teacher_id = ?", teacherID).Pluck("id", &classIDs)
	}

	if len(classIDs) == 0 {
		response.OK(c, gin.H{"items": []gin.H{}, "total": 0})
		return
	}

	var rels []models.ClassStudent
	if err := h.db.Where("class_id IN ?", classIDs).Find(&rels).Error; err != nil {
		response.Internal(c, "query students failed")
		return
	}

	items := make([]gin.H, 0)
	for _, rel := range rels {
		var u models.User
		if err := h.db.First(&u, rel.StudentID).Error; err != nil || u.Role != "student" {
			continue
		}
		if keyword != "" {
			kw := strings.ToLower(keyword)
			name := strings.ToLower(u.RealName)
			user := strings.ToLower(u.Username)
			idStr := strconv.FormatUint(uint64(u.ID), 10)
			if !strings.Contains(name, kw) && !strings.Contains(user, kw) && !strings.Contains(idStr, kw) {
				continue
			}
		}
		var cl models.Class
		_ = h.db.First(&cl, rel.ClassID)
		items = append(items, gin.H{
			"id":        u.ID,
			"studentNo": u.Username,
			"realName":  u.RealName,
			"username":  u.Username,
			"classId":   cl.ID,
			"className": cl.ClassName,
			"grade":     cl.Grade,
		})
	}

	response.OK(c, gin.H{"items": items, "total": len(items)})
}

type questionInput struct {
	QuestionNo      int         `json:"questionNo" binding:"required"`
	QuestionType    string      `json:"questionType" binding:"required"`
	QuestionContent string      `json:"questionContent" binding:"required"`
	OptionsJSON     interface{} `json:"optionsJson"`
	StandardAnswer  string      `json:"standardAnswer"`
	AnswerAnalysis  string      `json:"answerAnalysis"`
	GradingRubric   string      `json:"gradingRubric"`
	Score           float64     `json:"score"`
	KnowledgePoints string      `json:"knowledgePoints"`
}

type createHomeworkRequest struct {
	Title       string          `json:"title" binding:"required"`
	Subject     string          `json:"subject"`
	ClassID     uint            `json:"classId" binding:"required"`
	Description string          `json:"description"`
	Deadline    string          `json:"deadline"`
	Questions   []questionInput `json:"questions" binding:"required,min=1"`
}

func (h *TeacherHandler) CreateHomework(c *gin.Context) {
	teacherID := c.GetUint("userId")
	var req createHomeworkRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	if !teacherOwnsClass(h.db, teacherID, req.ClassID) {
		response.Forbidden(c, "class not found or access denied")
		return
	}
	var deadline time.Time
	if req.Deadline != "" {
		t, err := time.ParseInLocation("2006-01-02 15:04:05", req.Deadline, time.Local)
		if err != nil {
			t, err = time.ParseInLocation("2006-01-02T15:04:05", req.Deadline, time.Local)
			if err != nil {
				response.BadRequest(c, "invalid deadline format, use 2006-01-02 15:04:05")
				return
			}
		}
		deadline = t
	}
	hw := models.Homework{
		Title:       req.Title,
		Subject:     req.Subject,
		Description: req.Description,
		TeacherID:   teacherID,
		ClassID:     req.ClassID,
		Status:      "draft",
		Deadline:    deadline,
	}
	err := h.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&hw).Error; err != nil {
			return err
		}
		for _, q := range req.Questions {
			qrow := models.HomeworkQuestion{
				HomeworkID:      hw.ID,
				QuestionNo:      q.QuestionNo,
				QuestionType:    q.QuestionType,
				QuestionContent: q.QuestionContent,
				OptionsJSON:     optionsToJSON(q.OptionsJSON),
				StandardAnswer:  q.StandardAnswer,
				AnswerAnalysis:  q.AnswerAnalysis,
				GradingRubric:   q.GradingRubric,
				Score:           q.Score,
				KnowledgePoints: q.KnowledgePoints,
			}
			if err := tx.Create(&qrow).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		response.Internal(c, "create homework failed")
		return
	}
	response.Created(c, gin.H{"id": hw.ID, "status": hw.Status})
}

func (h *TeacherHandler) ListHomeworks(c *gin.Context) {
	teacherID := c.GetUint("userId")
	q := h.db.Model(&models.Homework{}).Where("teacher_id = ?", teacherID)
	if classID := c.Query("classId"); classID != "" {
		q = q.Where("class_id = ?", classID)
	}
	if status := c.Query("status"); status != "" {
		q = q.Where("status = ?", status)
	}
	var list []models.Homework
	if err := q.Order("id DESC").Find(&list).Error; err != nil {
		response.Internal(c, "query homeworks failed")
		return
	}
	items := make([]gin.H, 0, len(list))
	for _, hw := range list {
		var class models.Class
		_ = h.db.First(&class, hw.ClassID)
		studentCount := classStudentCount(h.db, hw.ClassID)
		var submittedCount int64
		h.db.Model(&models.HomeworkSubmission{}).Where("homework_id = ?", hw.ID).Count(&submittedCount)
		var needReviewTotal int64
		h.db.Model(&models.HomeworkSubmission{}).Where("homework_id = ?", hw.ID).
			Select("COALESCE(SUM(need_review_count),0)").Scan(&needReviewTotal)
		items = append(items, gin.H{
			"id":              hw.ID,
			"title":           hw.Title,
			"subject":         hw.Subject,
			"classId":         hw.ClassID,
			"className":       class.ClassName,
			"status":          hw.Status,
			"deadline":        formatTime(hw.Deadline),
			"submittedCount":  submittedCount,
			"studentCount":    studentCount,
			"needReviewCount": needReviewTotal,
		})
	}
	response.OK(c, gin.H{"items": items})
}

func (h *TeacherHandler) GetHomework(c *gin.Context) {
	teacherID := c.GetUint("userId")
	homeworkID, err := parseUintParam(c, "id")
	if err != nil {
		response.BadRequest(c, "invalid homework id")
		return
	}
	hw, err := teacherOwnsHomework(h.db, teacherID, homeworkID)
	if err != nil {
		response.NotFound(c, "homework not found")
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
			"standardAnswer":  q.StandardAnswer,
			"answerAnalysis":  q.AnswerAnalysis,
			"gradingRubric":   q.GradingRubric,
			"score":           q.Score,
			"knowledgePoints": q.KnowledgePoints,
		})
	}
	response.OK(c, gin.H{
		"id":          hw.ID,
		"title":       hw.Title,
		"subject":     hw.Subject,
		"classId":     hw.ClassID,
		"description": hw.Description,
		"status":      hw.Status,
		"deadline":    formatTime(hw.Deadline),
		"questions":   qItems,
	})
}

func (h *TeacherHandler) PublishHomework(c *gin.Context) {
	teacherID := c.GetUint("userId")
	homeworkID, err := parseUintParam(c, "id")
	if err != nil {
		response.BadRequest(c, "invalid homework id")
		return
	}
	hw, err := teacherOwnsHomework(h.db, teacherID, homeworkID)
	if err != nil {
		response.NotFound(c, "homework not found")
		return
	}
	if hw.Status != "draft" && hw.Status != "published" {
		response.BadRequest(c, "homework cannot be published in current status")
		return
	}
	now := time.Now()
	updates := map[string]interface{}{
		"status":       "published",
		"published_at": now,
	}
	if err := h.db.Model(&hw).Updates(updates).Error; err != nil {
		response.Internal(c, "publish failed")
		return
	}
	response.OK(c, gin.H{
		"id":          hw.ID,
		"status":      "published",
		"publishedAt": formatTime(now),
	})
}

func (h *TeacherHandler) ListSubmissions(c *gin.Context) {
	teacherID := c.GetUint("userId")
	homeworkID, err := parseUintParam(c, "id")
	if err != nil {
		response.BadRequest(c, "invalid homework id")
		return
	}
	if _, err := teacherOwnsHomework(h.db, teacherID, homeworkID); err != nil {
		response.NotFound(c, "homework not found")
		return
	}
	var subs []models.HomeworkSubmission
	if err := h.db.Where("homework_id = ?", homeworkID).Order("submit_time DESC").Find(&subs).Error; err != nil {
		response.Internal(c, "query submissions failed")
		return
	}
	items := make([]gin.H, 0, len(subs))
	for _, sub := range subs {
		var st models.User
		_ = h.db.First(&st, sub.StudentID)
		items = append(items, gin.H{
			"submissionId":    sub.ID,
			"studentId":       sub.StudentID,
			"studentName":     st.RealName,
			"submitTime":      formatTimePtr(sub.SubmitTime),
			"status":          sub.Status,
			"totalScore":      sub.TotalScore,
			"avgConfidence":   sub.AvgConfidence,
			"needReviewCount": sub.NeedReviewCount,
			"teacherReviewed": sub.TeacherReviewed,
		})
	}
	response.OK(c, gin.H{"items": items})
}

func (h *TeacherHandler) GetSubmission(c *gin.Context) {
	teacherID := c.GetUint("userId")
	submissionID, err := parseUintParam(c, "id")
	if err != nil {
		response.BadRequest(c, "invalid submission id")
		return
	}
	var sub models.HomeworkSubmission
	if err := h.db.First(&sub, submissionID).Error; err != nil {
		response.NotFound(c, "submission not found")
		return
	}
	hw, err := teacherOwnsHomework(h.db, teacherID, sub.HomeworkID)
	if err != nil {
		response.Forbidden(c, "access denied")
		return
	}
	var student models.User
	_ = h.db.First(&student, sub.StudentID)
	var answers []models.SubmissionAnswer
	h.db.Where("submission_id = ?", sub.ID).Find(&answers)
	answerItems := make([]gin.H, 0, len(answers))
	for _, a := range answers {
		var q models.HomeworkQuestion
		_ = h.db.First(&q, a.QuestionID)
		answerItems = append(answerItems, gin.H{
			"answerId":        a.ID,
			"questionId":      a.QuestionID,
			"questionNo":      q.QuestionNo,
			"questionType":    q.QuestionType,
			"questionContent": q.QuestionContent,
			"standardAnswer":  q.StandardAnswer,
			"studentAnswer":   a.StudentAnswer,
			"aiScore":         a.AIScore,
			"teacherScore":    a.TeacherScore,
			"finalScore":      a.FinalScore,
			"aiComment":       a.AIComment,
			"teacherComment":  a.TeacherComment,
			"finalComment":    a.FinalComment,
			"confidence":      a.Confidence,
			"reviewStatus":    a.ReviewStatus,
			"isCorrect":       a.IsCorrect,
			"errorType":       nullIfEmpty(a.ErrorType),
		})
	}
	var sourceImageURL interface{}
	if sub.SourceFileID != nil {
		var f models.File
		if err := h.db.First(&f, *sub.SourceFileID).Error; err == nil {
			sourceImageURL = f.FileURL
		}
	}
	response.OK(c, gin.H{
		"submissionId": sub.ID,
		"student": gin.H{
			"id":       student.ID,
			"realName": student.RealName,
		},
		"homework": gin.H{
			"id":    hw.ID,
			"title": hw.Title,
		},
		"totalScore":     sub.TotalScore,
		"status":         sub.Status,
		"sourceImageUrl": sourceImageURL,
		"answers":        answerItems,
	})
}

type reviewAnswerRequest struct {
	TeacherScore   *float64 `json:"teacherScore"`
	TeacherComment string   `json:"teacherComment"`
	ReviewStatus   string   `json:"reviewStatus" binding:"required"`
}

func (h *TeacherHandler) ReviewAnswer(c *gin.Context) {
	teacherID := c.GetUint("userId")
	answerID, err := parseUintParam(c, "id")
	if err != nil {
		response.BadRequest(c, "invalid answer id")
		return
	}
	var answer models.SubmissionAnswer
	if err := h.db.First(&answer, answerID).Error; err != nil {
		response.NotFound(c, "answer not found")
		return
	}
	var sub models.HomeworkSubmission
	if err := h.db.First(&sub, answer.SubmissionID).Error; err != nil {
		response.NotFound(c, "submission not found")
		return
	}
	if _, err := teacherOwnsHomework(h.db, teacherID, sub.HomeworkID); err != nil {
		response.Forbidden(c, "access denied")
		return
	}
	var req reviewAnswerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	if req.ReviewStatus != "teacher_confirmed" && req.ReviewStatus != "teacher_modified" {
		response.BadRequest(c, "reviewStatus must be teacher_confirmed or teacher_modified")
		return
	}
	finalScore := answer.AIScore
	ts := answer.AIScore
	if req.ReviewStatus == "teacher_modified" {
		if req.TeacherScore == nil {
			response.BadRequest(c, "teacherScore required when teacher_modified")
			return
		}
		ts = *req.TeacherScore
		finalScore = *req.TeacherScore
	} else if req.TeacherScore != nil {
		ts = *req.TeacherScore
		finalScore = *req.TeacherScore
	}
	finalComment := answer.AIComment
	if req.TeacherComment != "" {
		finalComment = req.TeacherComment
	}
	updates := map[string]interface{}{
		"teacher_score":   &ts,
		"final_score":     finalScore,
		"teacher_comment": req.TeacherComment,
		"final_comment":   finalComment,
		"review_status":   req.ReviewStatus,
	}
	if err := h.db.Model(&answer).Updates(updates).Error; err != nil {
		response.Internal(c, "update answer failed")
		return
	}
	if err := h.grading.RecalculateSubmission(sub.ID); err != nil {
		response.Internal(c, "recalculate submission failed")
		return
	}
	var needReview int64
	h.db.Model(&models.SubmissionAnswer{}).Where("submission_id = ? AND review_status = ?", sub.ID, "need_review").Count(&needReview)
	if needReview == 0 {
		now := time.Now()
		h.db.Model(&sub).Updates(map[string]interface{}{
			"teacher_reviewed": true,
			"reviewed_at":      now,
			"status":           "reviewed",
		})
	}
	response.OK(c, gin.H{
		"answerId":        answer.ID,
		"teacherScore":    ts,
		"finalScore":      finalScore,
		"teacherComment":  req.TeacherComment,
		"finalComment":    finalComment,
		"reviewStatus":    req.ReviewStatus,
	})
}

func (h *TeacherHandler) PublishResult(c *gin.Context) {
	teacherID := c.GetUint("userId")
	submissionID, err := parseUintParam(c, "id")
	if err != nil {
		response.BadRequest(c, "invalid submission id")
		return
	}
	var sub models.HomeworkSubmission
	if err := h.db.First(&sub, submissionID).Error; err != nil {
		response.NotFound(c, "submission not found")
		return
	}
	if _, err := teacherOwnsHomework(h.db, teacherID, sub.HomeworkID); err != nil {
		response.Forbidden(c, "access denied")
		return
	}
	if sub.NeedReviewCount > 0 && !sub.TeacherReviewed {
		response.BadRequest(c, "please review low-confidence answers before publishing")
		return
	}
	if err := h.db.Model(&sub).Update("status", "published").Error; err != nil {
		response.Internal(c, "publish result failed")
		return
	}
	response.OK(c, gin.H{"submissionId": sub.ID, "status": "published"})
}

func (h *TeacherHandler) HomeworkStats(c *gin.Context) {
	teacherID := c.GetUint("userId")
	homeworkID, err := parseUintParam(c, "id")
	if err != nil {
		response.BadRequest(c, "invalid homework id")
		return
	}
	hw, err := teacherOwnsHomework(h.db, teacherID, homeworkID)
	if err != nil {
		response.NotFound(c, "homework not found")
		return
	}
	studentCount := classStudentCount(h.db, hw.ClassID)
	var subs []models.HomeworkSubmission
	h.db.Where("homework_id = ? AND status IN ?", homeworkID, []string{"ai_graded", "need_review", "reviewed", "published"}).Find(&subs)
	submittedCount := len(subs)
	var sumScore float64
	maxScore := 0.0
	minScore := 0.0
	if submittedCount > 0 {
		minScore = subs[0].TotalScore
	}
	needReviewAnswers := int64(0)
	for _, s := range subs {
		sumScore += s.TotalScore
		if s.TotalScore > maxScore {
			maxScore = s.TotalScore
		}
		if s.TotalScore < minScore {
			minScore = s.TotalScore
		}
	}
	avg := 0.0
	if submittedCount > 0 {
		avg = sumScore / float64(submittedCount)
	}
	h.db.Model(&models.SubmissionAnswer{}).
		Joins("JOIN homework_submissions ON homework_submissions.id = submission_answers.submission_id").
		Where("homework_submissions.homework_id = ? AND submission_answers.review_status = ?", homeworkID, "need_review").
		Count(&needReviewAnswers)

	var questions []models.HomeworkQuestion
	h.db.Where("homework_id = ?", homeworkID).Order("question_no").Find(&questions)
	qStats := make([]gin.H, 0)
	for _, q := range questions {
		var answers []models.SubmissionAnswer
		h.db.Where("question_id = ?", q.ID).Find(&answers)
		if len(answers) == 0 {
			continue
		}
		correct := 0
		scoreSum := 0.0
		errTypeCount := map[string]int{}
		for _, a := range answers {
			scoreSum += a.FinalScore
			if a.IsCorrect != nil && *a.IsCorrect {
				correct++
			}
			if a.ErrorType != "" {
				errTypeCount[a.ErrorType]++
			}
		}
		mainErr := ""
		maxC := 0
		for et, cnt := range errTypeCount {
			if cnt > maxC {
				maxC = cnt
				mainErr = et
			}
		}
		qStats = append(qStats, gin.H{
			"questionId":      q.ID,
			"questionNo":      q.QuestionNo,
			"correctRate":     float64(correct) / float64(len(answers)),
			"averageScore":    scoreSum / float64(len(answers)),
			"mainErrorType":   nullIfEmpty(mainErr),
			"knowledgePoints": q.KnowledgePoints,
		})
	}

	wrongCount := int64(0)
	h.db.Model(&models.SubmissionAnswer{}).
		Joins("JOIN homework_submissions ON homework_submissions.id = submission_answers.submission_id").
		Where("homework_submissions.homework_id = ? AND submission_answers.is_correct = ?", homeworkID, false).
		Count(&wrongCount)
	var correctedDistinct int64
	h.db.Model(&models.CorrectionRecord{}).
		Joins("JOIN submission_answers ON submission_answers.id = correction_records.answer_id").
		Joins("JOIN homework_submissions ON homework_submissions.id = submission_answers.submission_id").
		Where("homework_submissions.homework_id = ?", homeworkID).
		Distinct("correction_records.answer_id").
		Count(&correctedDistinct)
	correctionRate := 0.0
	if wrongCount > 0 {
		correctionRate = float64(correctedDistinct) / float64(wrongCount)
	}

	response.OK(c, gin.H{
		"homeworkId":      homeworkID,
		"studentCount":    studentCount,
		"submittedCount":  submittedCount,
		"averageScore":    avg,
		"maxScore":        maxScore,
		"minScore":        minScore,
		"needReviewCount": needReviewAnswers,
		"correctionRate":  correctionRate,
		"questionStats":   qStats,
	})
}

func (h *TeacherHandler) ListHomeworkCorrections(c *gin.Context) {
	teacherID := c.GetUint("userId")
	homeworkID, err := parseUintParam(c, "id")
	if err != nil {
		response.BadRequest(c, "invalid homework id")
		return
	}
	hw, err := teacherOwnsHomework(h.db, teacherID, homeworkID)
	if err != nil {
		response.NotFound(c, "homework not found")
		return
	}
	var rels []models.ClassStudent
	h.db.Where("class_id = ?", hw.ClassID).Find(&rels)
	items := make([]gin.H, 0)
	for _, rel := range rels {
		var st models.User
		if err := h.db.First(&st, rel.StudentID).Error; err != nil {
			continue
		}
		var wrongCount int64
		h.db.Model(&models.SubmissionAnswer{}).
			Joins("JOIN homework_submissions ON homework_submissions.id = submission_answers.submission_id").
			Where("homework_submissions.homework_id = ? AND homework_submissions.student_id = ? AND submission_answers.is_correct = ?", homeworkID, rel.StudentID, false).
			Count(&wrongCount)
		var correctedCount int64
		h.db.Model(&models.CorrectionRecord{}).
			Joins("JOIN submission_answers ON submission_answers.id = correction_records.answer_id").
			Joins("JOIN homework_submissions ON homework_submissions.id = submission_answers.submission_id").
			Where("homework_submissions.homework_id = ? AND correction_records.student_id = ?", homeworkID, rel.StudentID).
			Distinct("correction_records.answer_id").
			Count(&correctedCount)
		stillWrong := wrongCount - correctedCount
		if stillWrong < 0 {
			stillWrong = 0
		}
		var last models.CorrectionRecord
		h.db.Where("student_id = ?", rel.StudentID).
			Joins("JOIN submission_answers ON submission_answers.id = correction_records.answer_id").
			Joins("JOIN homework_submissions ON homework_submissions.id = submission_answers.submission_id").
			Where("homework_submissions.homework_id = ?", homeworkID).
			Order("correction_records.created_at DESC").
			First(&last)
		items = append(items, gin.H{
			"studentId":        st.ID,
			"studentName":      st.RealName,
			"wrongAnswerCount": wrongCount,
			"correctedCount":   correctedCount,
			"stillWrongCount":  stillWrong,
			"lastCorrectedAt":  formatTime(last.CreatedAt),
		})
	}
	response.OK(c, gin.H{"items": items})
}