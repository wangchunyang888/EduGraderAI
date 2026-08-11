package handlers

import (
	"strconv"
	"strings"

	"edugraderai/backend/internal/models"
	"edugraderai/backend/internal/response"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type AdminHandler struct {
	db *gorm.DB
}

func NewAdminHandler(db *gorm.DB) *AdminHandler {
	return &AdminHandler{db: db}
}

// ListTeachers 教师列表（姓名、账号模糊查询）
func (h *AdminHandler) ListTeachers(c *gin.Context) {
	keyword := strings.TrimSpace(c.Query("keyword"))
	q := h.db.Model(&models.User{}).Where("role IN ?", []string{"teacher", "admin"})
	if keyword != "" {
		kw := "%" + keyword + "%"
		q = q.Where("real_name LIKE ? OR username LIKE ?", kw, kw)
	}
	var users []models.User
	if err := q.Order("id ASC").Find(&users).Error; err != nil {
		response.Internal(c, "query teachers failed")
		return
	}
	items := make([]gin.H, 0, len(users))
	for _, u := range users {
		var classCount int64
		h.db.Model(&models.Class{}).Where("teacher_id = ?", u.ID).Count(&classCount)
		items = append(items, gin.H{
			"id":         u.ID,
			"username":   u.Username,
			"realName":   u.RealName,
			"role":       u.Role,
			"classCount": classCount,
			"createdAt":  formatTime(u.CreatedAt),
		})
	}
	response.OK(c, gin.H{"items": items, "total": len(items)})
}

type createTeacherRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required,min=6"`
	RealName string `json:"realName" binding:"required"`
	Role     string `json:"role"`
}

// CreateTeacher 新建教师账号
func (h *AdminHandler) CreateTeacher(c *gin.Context) {
	var req createTeacherRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	role := req.Role
	if role == "" {
		role = "teacher"
	}
	if role != "teacher" && role != "admin" {
		response.BadRequest(c, "role must be teacher or admin")
		return
	}
	var exists models.User
	if err := h.db.Where("username = ?", req.Username).First(&exists).Error; err == nil {
		response.BadRequest(c, "username already exists")
		return
	}
	user := models.User{
		Username:     req.Username,
		PasswordHash: req.Password,
		RealName:     req.RealName,
		Role:         role,
	}
	if err := h.db.Create(&user).Error; err != nil {
		response.Internal(c, "create teacher failed")
		return
	}
	response.Created(c, gin.H{
		"id":       user.ID,
		"username": user.Username,
		"realName": user.RealName,
		"role":     user.Role,
	})
}

// GetTeacher 教师详情（含任教班级）
func (h *AdminHandler) GetTeacher(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "invalid id")
		return
	}
	var user models.User
	if err := h.db.First(&user, id).Error; err != nil {
		response.NotFound(c, "teacher not found")
		return
	}
	if user.Role != "teacher" && user.Role != "admin" {
		response.NotFound(c, "teacher not found")
		return
	}
	var classes []models.Class
	h.db.Where("teacher_id = ?", user.ID).Find(&classes)
	classItems := make([]gin.H, 0, len(classes))
	for _, cl := range classes {
		classItems = append(classItems, gin.H{
			"id":           cl.ID,
			"className":    cl.ClassName,
			"grade":        cl.Grade,
			"studentCount": classStudentCount(h.db, cl.ID),
		})
	}
	response.OK(c, gin.H{
		"id":       user.ID,
		"username": user.Username,
		"realName": user.RealName,
		"role":     user.Role,
		"classes":  classItems,
	})
}