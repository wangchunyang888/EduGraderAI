package models

import (
	"time"

	"gorm.io/gorm"
)

type User struct {
	ID           uint      `json:"id" gorm:"primaryKey"`
	Username     string    `json:"username" gorm:"uniqueIndex;size:50;not null"`
	PasswordHash string    `json:"-" gorm:"size:255;not null"`
	RealName     string    `json:"realName" gorm:"size:50"`
	Role         string    `json:"role" gorm:"size:20;not null"`
	Avatar       string    `json:"avatar" gorm:"size:255"`
	CreatedAt    time.Time `json:"createdAt"`
	UpdatedAt    time.Time `json:"updatedAt"`
}

type Class struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	ClassName string    `json:"className" gorm:"size:100;not null"`
	Grade     string    `json:"grade" gorm:"size:20"`
	TeacherID uint      `json:"teacherId" gorm:"index;not null"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

// Subject 课程定义（小学常规科目）
type Subject struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	Code      string    `json:"code" gorm:"size:30"`
	Name      string    `json:"name" gorm:"size:50;uniqueIndex;not null"`
	SortOrder int       `json:"sortOrder" gorm:"column:sort_order;default:0"`
	IsActive  bool      `json:"isActive" gorm:"column:is_active;default:true"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

type ClassStudent struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	ClassID   uint      `json:"classId" gorm:"uniqueIndex:uk_class_student;index;not null"`
	StudentID uint      `json:"studentId" gorm:"uniqueIndex:uk_class_student;index;not null"`
	CreatedAt time.Time `json:"createdAt"`
}

type Homework struct {
	ID          uint      `json:"id" gorm:"primaryKey"`
	Title       string    `json:"title" gorm:"size:255;not null"`
	Subject     string    `json:"subject" gorm:"size:50"`
	Description string    `json:"description" gorm:"type:text"`
	TeacherID   uint      `json:"teacherId" gorm:"index;not null"`
	ClassID     uint      `json:"classId" gorm:"index;not null"`
	Status      string    `json:"status" gorm:"size:20;index;not null;default:draft"`
	Deadline    time.Time `json:"deadline"`
	PublishedAt *time.Time `json:"publishedAt"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
	Questions   []HomeworkQuestion `json:"questions,omitempty" gorm:"foreignKey:HomeworkID"`
}

type HomeworkQuestion struct {
	ID              uint      `json:"id" gorm:"primaryKey"`
	HomeworkID      uint      `json:"homeworkId" gorm:"uniqueIndex:uk_homework_question_no;index;not null"`
	QuestionNo      int       `json:"questionNo" gorm:"uniqueIndex:uk_homework_question_no;not null"`
	QuestionType    string    `json:"questionType" gorm:"size:30;index;not null"`
	QuestionContent string    `json:"questionContent" gorm:"type:text;not null"`
	OptionsJSON     *string   `json:"optionsJson" gorm:"type:json"`
	StandardAnswer  string    `json:"standardAnswer" gorm:"type:text"`
	AnswerAnalysis  string    `json:"answerAnalysis" gorm:"type:text"`
	GradingRubric   string    `json:"gradingRubric" gorm:"type:text"`
	Score           float64   `json:"score" gorm:"type:decimal(5,2);not null;default:0"`
	KnowledgePoints string    `json:"knowledgePoints" gorm:"size:255"`
	CreatedAt       time.Time `json:"createdAt"`
	UpdatedAt       time.Time `json:"updatedAt"`
}

type HomeworkSubmission struct {
	ID              uint      `json:"id" gorm:"primaryKey"`
	HomeworkID      uint      `json:"homeworkId" gorm:"uniqueIndex:uk_homework_student;index;not null"`
	StudentID       uint      `json:"studentId" gorm:"uniqueIndex:uk_homework_student;index;not null"`
	SubmitTime      time.Time `json:"submitTime"`
	Status          string    `json:"status" gorm:"size:30;index;not null;default:submitted"`
	TotalScore      float64   `json:"totalScore" gorm:"type:decimal(6,2)"`
	AvgConfidence   float64   `json:"avgConfidence" gorm:"type:decimal(5,2)"`
	NeedReviewCount int       `json:"needReviewCount" gorm:"default:0"`
	SourceFileID    *uint     `json:"sourceFileId" gorm:"column:source_file_id;index"`
	TeacherReviewed bool      `json:"teacherReviewed" gorm:"default:false"`
	ReviewedAt      *time.Time `json:"reviewedAt"`
	CreatedAt       time.Time `json:"createdAt"`
	UpdatedAt       time.Time `json:"updatedAt"`
}

type SubmissionAnswer struct {
	ID              uint      `json:"id" gorm:"primaryKey"`
	SubmissionID    uint      `json:"submissionId" gorm:"uniqueIndex:uk_submission_question;index;not null"`
	QuestionID      uint      `json:"questionId" gorm:"uniqueIndex:uk_submission_question;index;not null"`
	StudentAnswer   string    `json:"studentAnswer" gorm:"type:text"`
	AIScore         float64   `json:"aiScore" gorm:"type:decimal(5,2)"`
	TeacherScore    *float64  `json:"teacherScore" gorm:"type:decimal(5,2)"`
	FinalScore      float64   `json:"finalScore" gorm:"type:decimal(5,2)"`
	AIComment       string    `json:"aiComment" gorm:"type:text"`
	TeacherComment  string    `json:"teacherComment" gorm:"type:text"`
	FinalComment    string    `json:"finalComment" gorm:"type:text"`
	Confidence      float64   `json:"confidence" gorm:"type:decimal(5,2)"`
	IsCorrect       *bool     `json:"isCorrect"`
	ReviewStatus    string    `json:"reviewStatus" gorm:"size:30;index;not null;default:need_review"`
	ErrorType       string    `json:"errorType" gorm:"size:100"`
	KnowledgePoints string    `json:"knowledgePoints" gorm:"size:255"`
	CreatedAt       time.Time `json:"createdAt"`
	UpdatedAt       time.Time `json:"updatedAt"`
}

type CorrectionRecord struct {
	ID              uint      `json:"id" gorm:"primaryKey"`
	AnswerID        uint      `json:"answerId" gorm:"index;not null"`
	StudentID       uint      `json:"studentId" gorm:"index;not null"`
	AttemptNo       int       `json:"attemptNo" gorm:"not null;default:1"`
	OldAnswer       string    `json:"oldAnswer" gorm:"type:text"`
	CorrectedAnswer string    `json:"correctedAnswer" gorm:"type:text;not null"`
	CorrectedScore  float64   `json:"correctedScore" gorm:"type:decimal(5,2)"`
	IsCorrect       *bool     `json:"isCorrect"`
	AIFeedback      string    `json:"aiFeedback" gorm:"type:text"`
	TeacherFeedback string    `json:"teacherFeedback" gorm:"type:text"`
	Status          string    `json:"status" gorm:"size:30;index;not null;default:submitted"`
	CreatedAt       time.Time `json:"createdAt"`
	UpdatedAt       time.Time `json:"updatedAt"`
}

type File struct {
	ID              uint      `json:"id" gorm:"primaryKey"`
	OwnerID         uint      `json:"ownerId" gorm:"index;not null"`
	RelatedType     string    `json:"relatedType" gorm:"size:50"`
	RelatedID       uint      `json:"relatedId"`
	FileURL         string    `json:"fileUrl" gorm:"size:500;not null"`
	FileName        string    `json:"fileName" gorm:"size:255"`
	FileType        string    `json:"fileType" gorm:"size:50"`
	FileSize        int64     `json:"fileSize"`
	OCRText         string    `json:"ocrText" gorm:"type:longtext"`
	OCRStatus       string    `json:"ocrStatus" gorm:"size:20;default:pending"`
	OCRProvider     string    `json:"ocrProvider" gorm:"size:50;default:qwen"`
	OCRConfidence   float64   `json:"ocrConfidence" gorm:"type:decimal(5,2)"`
	OCRResultJSON   string    `json:"ocrResultJson" gorm:"type:longtext"`
	OCRErrorMessage string    `json:"ocrErrorMessage" gorm:"type:text"`
	CreatedAt       time.Time `json:"createdAt"`
}

type AIGradingLog struct {
	ID               uint      `json:"id" gorm:"primaryKey"`
	SubmissionID     uint      `json:"submissionId" gorm:"index"`
	AnswerID         uint      `json:"answerId" gorm:"index"`
	QuestionID       uint      `json:"questionId" gorm:"index"`
	ModelName        string    `json:"modelName" gorm:"size:100"`
	PromptText       string    `json:"promptText" gorm:"type:text"`
	AIResponse       string    `json:"aiResponse" gorm:"type:longtext"`
	Confidence       float64   `json:"confidence" gorm:"type:decimal(5,2)"`
	LatencyMS        int       `json:"latencyMs"`
	PromptTokens     int       `json:"promptTokens"`
	CompletionTokens int       `json:"completionTokens"`
	TotalTokens      int       `json:"totalTokens"`
	Success          bool      `json:"success" gorm:"default:true"`
	ErrorMessage     string    `json:"errorMessage" gorm:"type:text"`
	CreatedAt        time.Time `json:"createdAt" gorm:"index"`
}

func AutoMigrate(db *gorm.DB) error {
	return db.AutoMigrate(
		&User{},
		&Subject{},
		&Class{},
		&ClassStudent{},
		&Homework{},
		&HomeworkQuestion{},
		&HomeworkSubmission{},
		&SubmissionAnswer{},
		&CorrectionRecord{},
		&AIGradingLog{},
		&File{},
	)
}
