package main

import (
	"log"

	"edugraderai/backend/internal/config"
	"edugraderai/backend/internal/handlers"
	"edugraderai/backend/internal/middleware"
	"edugraderai/backend/internal/models"
	"edugraderai/backend/internal/services"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("load config failed: %v", err)
	}
	log.Printf("config loaded (qwen mock=%v)", cfg.Qwen.APIKey == "" && cfg.Qwen.UseMockWhenNoKey)

	middleware.InitJWT(cfg.JWT.Secret)

	db, err := gorm.Open(mysql.Open(cfg.MySQL.ConnectionString()), &gorm.Config{})
	if err != nil {
		log.Fatalf("connect database failed: %v", err)
	}

	if err := models.AutoMigrate(db); err != nil {
		log.Fatalf("migrate database failed: %v", err)
	}
	if err := services.SeedSubjectsIfEmpty(db); err != nil {
		log.Fatalf("seed subjects failed: %v", err)
	}

	uploadRoot := cfg.Upload.Dir
	gradingService := services.NewGradingService(db)
	authHandler := handlers.NewAuthHandler(db)
	teacherHandler := handlers.NewTeacherHandler(db, gradingService)
	studentHandler := handlers.NewStudentHandler(db, gradingService)
	fileHandler := handlers.NewFileHandler(db, uploadRoot)
	aiHandler := handlers.NewAIHandler(db, uploadRoot)
	adminHandler := handlers.NewAdminHandler(db)

	r := gin.Default()
	r.Use(cors.Default())

	r.GET("/health", handlers.Health)
	r.Static("/uploads", uploadRoot)

	r.POST("/api/auth/login", authHandler.Login)
	auth := r.Group("/api")
	auth.Use(middleware.Auth())
	{
		auth.GET("/auth/me", authHandler.Me)

		auth.POST("/files/upload", fileHandler.Upload)
		auth.POST("/ai/qwen/recognize-homework-image", aiHandler.RecognizeHomeworkImage)

		teacher := auth.Group("/teacher")
		teacher.Use(middleware.RequireRole("teacher", "admin"))
		{
			teacher.GET("/dashboard", teacherHandler.Dashboard)
			teacher.GET("/subjects", teacherHandler.ListSubjects)
			teacher.GET("/classes", teacherHandler.ListClasses)
			teacher.POST("/classes", teacherHandler.CreateClass)
			teacher.GET("/classes/:classId/students", teacherHandler.ListClassStudents)
			teacher.GET("/students", teacherHandler.ListStudents)

			teacher.POST("/homeworks", teacherHandler.CreateHomework)
			teacher.GET("/homeworks", teacherHandler.ListHomeworks)
			teacher.GET("/homeworks/:id", teacherHandler.GetHomework)
			teacher.POST("/homeworks/:id/publish", teacherHandler.PublishHomework)
			teacher.GET("/homeworks/:id/submissions", teacherHandler.ListSubmissions)
			teacher.GET("/homeworks/:id/stats", teacherHandler.HomeworkStats)
			teacher.GET("/homeworks/:id/corrections", teacherHandler.ListHomeworkCorrections)

			teacher.GET("/submissions/:id", teacherHandler.GetSubmission)
			teacher.POST("/submissions/:id/publish-result", teacherHandler.PublishResult)
			teacher.POST("/answers/:id/review", teacherHandler.ReviewAnswer)
		}

		admin := auth.Group("/admin")
		admin.Use(middleware.RequireRole("admin"))
		{
			admin.GET("/teachers", adminHandler.ListTeachers)
			admin.POST("/teachers", adminHandler.CreateTeacher)
			admin.GET("/teachers/:id", adminHandler.GetTeacher)
		}

		student := auth.Group("/student")
		student.Use(middleware.RequireRole("student"))
		{
			student.GET("/homeworks", studentHandler.ListHomeworks)
			student.GET("/homeworks/:id", studentHandler.GetHomework)
			student.POST("/homeworks/:id/submit", studentHandler.SubmitHomework)
			student.POST("/homeworks/:id/submit-by-recognition", studentHandler.SubmitByRecognition)
			student.GET("/submissions/:id/result", studentHandler.GetResult)
			student.POST("/answers/:id/corrections", studentHandler.SubmitCorrection)
			student.GET("/corrections", studentHandler.ListCorrections)
		}
	}

	addr := cfg.Server.Addr
	log.Printf("server listening on %s", addr)
	if err := r.Run(addr); err != nil {
		log.Fatal(err)
	}
}