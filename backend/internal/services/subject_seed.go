package services

import (
	"edugraderai/backend/internal/models"

	"gorm.io/gorm"
)

var defaultSubjects = []models.Subject{
	{Code: "chinese", Name: "语文", SortOrder: 1, IsActive: true},
	{Code: "math", Name: "数学", SortOrder: 2, IsActive: true},
	{Code: "english", Name: "英语", SortOrder: 3, IsActive: true},
	{Code: "morality", Name: "道德与法治", SortOrder: 4, IsActive: true},
	{Code: "science", Name: "科学", SortOrder: 5, IsActive: true},
	{Code: "pe", Name: "体育", SortOrder: 6, IsActive: true},
	{Code: "music", Name: "音乐", SortOrder: 7, IsActive: true},
	{Code: "art", Name: "美术", SortOrder: 8, IsActive: true},
	{Code: "it", Name: "信息技术", SortOrder: 9, IsActive: true},
	{Code: "labor", Name: "劳动", SortOrder: 10, IsActive: true},
	{Code: "comprehensive", Name: "综合实践", SortOrder: 11, IsActive: true},
}

// SeedSubjectsIfEmpty 表为空时写入小学常规课程
func SeedSubjectsIfEmpty(db *gorm.DB) error {
	var n int64
	if err := db.Model(&models.Subject{}).Count(&n).Error; err != nil {
		return err
	}
	if n > 0 {
		return nil
	}
	for _, s := range defaultSubjects {
		if err := db.Create(&s).Error; err != nil {
			return err
		}
	}
	return nil
}