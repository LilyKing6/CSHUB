package service

import (
	"cshub/internal/model"
	"strconv"

	"gorm.io/gorm"
)

type SettingService struct {
	db *gorm.DB
}

func NewSettingService(db *gorm.DB) *SettingService {
	return &SettingService{db: db}
}

func (s *SettingService) Get(key string) (string, error) {
	var setting model.Setting
	err := s.db.Where("`key` = ?", key).First(&setting).Error
	if err != nil {
		return "", err
	}
	return setting.Value, nil
}

func (s *SettingService) GetBool(key string, defaultValue bool) bool {
	value, err := s.Get(key)
	if err != nil {
		return defaultValue
	}

	parsed, err := strconv.ParseBool(value)
	if err != nil {
		return defaultValue
	}

	return parsed
}

func (s *SettingService) GetInt(key string, defaultValue int) int {
	value, err := s.Get(key)
	if err != nil {
		return defaultValue
	}

	parsed, err := strconv.Atoi(value)
	if err != nil {
		return defaultValue
	}

	return parsed
}

func (s *SettingService) Set(key, value, category string) error {
	var setting model.Setting
	result := s.db.Where("`key` = ?", key).First(&setting)

	if result.Error == gorm.ErrRecordNotFound {
		setting = model.Setting{
			Key:      key,
			Value:    value,
			Category: category,
		}
		return s.db.Create(&setting).Error
	}

	setting.Value = value
	return s.db.Save(&setting).Error
}

func (s *SettingService) GetByCategory(category string) (map[string]string, error) {
	var settings []model.Setting
	err := s.db.Where("category = ?", category).Find(&settings).Error
	if err != nil {
		return nil, err
	}

	result := make(map[string]string)
	for _, setting := range settings {
		result[setting.Key] = setting.Value
	}
	return result, nil
}

func (s *SettingService) GetAll() (map[string]string, error) {
	var settings []model.Setting
	err := s.db.Find(&settings).Error
	if err != nil {
		return nil, err
	}

	result := make(map[string]string)
	for _, setting := range settings {
		result[setting.Key] = setting.Value
	}
	return result, nil
}

func (s *SettingService) GetAllList() ([]model.Setting, error) {
	var settings []model.Setting
	err := s.db.Order("category ASC, key ASC").Find(&settings).Error
	return settings, err
}

func (s *SettingService) Delete(key string) error {
	return s.db.Where("`key` = ?", key).Delete(&model.Setting{}).Error
}

func (s *SettingService) InitDefaults() error {
	defaults := []struct {
		key      string
		value    string
		category string
	}{
		{"site_name", "CSHub文档教程网", "general"},
		{"site_description", "这是一个文档教程分享网站", "general"},
		{"site_keywords", "文档,教程,技术", "general"},
		{"site_logo", "", "general"},
		{"site_favicon", "", "general"},
		{"site_copyright", "© 2024 CSHub. All rights reserved.", "general"},

		{"registration_enabled", "true", "user"},
		{"email_verification_required", "false", "user"},
		{"email_verification_retention_days", "30", "user"},
		{"default_user_role", "user", "user"},
		{"password_min_length", "6", "user"},

		{"comment_enabled", "true", "content"},
		{"comment_moderation", "false", "content"},
		{"comment_need_login", "false", "content"},
		{"guest_comment_captcha_enabled", "true", "content"},
		{"guest_comment_email_verification_enabled", "false", "content"},
		{"guest_comment_email_resend_cooldown_seconds", "60", "content"},
		{"guest_comment_email_verification_retention_days", "30", "content"},
		{"guest_comment_cooldown_seconds", "30", "content"},
		{"guest_comment_duplicate_window_minutes", "10", "content"},
		{"comment_sensitive_words", "", "content"},
		{"comment_sensitive_action", "pending", "content"},
		{"highlight_comment_enabled", "true", "content"},
		{"article_per_page", "10", "content"},
		{"default_cover_image", "", "content"},

		{"search_enabled", "true", "search"},
		{"search_suggestion_enabled", "true", "search"},

		{"smtp_host", "", "email"},
		{"smtp_port", "587", "email"},
		{"smtp_username", "", "email"},
		{"smtp_password", "", "email"},
		{"smtp_from_email", "", "email"},
		{"smtp_from_name", "CSHub", "email"},
	}

	for _, def := range defaults {
		var setting model.Setting
		result := s.db.Where("`key` = ?", def.key).First(&setting)
		if result.Error == gorm.ErrRecordNotFound {
			setting = model.Setting{
				Key:      def.key,
				Value:    def.value,
				Category: def.category,
			}
			s.db.Create(&setting)
		}
	}

	return nil
}

var settingService *SettingService

func GetSettingService(db *gorm.DB) *SettingService {
	if settingService == nil {
		settingService = NewSettingService(db)
	}
	return settingService
}
