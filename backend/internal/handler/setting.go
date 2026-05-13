package handler

import (
	"cshub/internal/service"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type SettingHandler struct {
	db *gorm.DB
}

func NewSettingHandler(db *gorm.DB) *SettingHandler {
	return &SettingHandler{db: db}
}

func (h *SettingHandler) Get(c *gin.Context) {
	key := c.Param("key")

	settingService := service.GetSettingService(h.db)

	value, err := settingService.Get(key)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "设置不存在"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"key": key, "value": value})
}

func (h *SettingHandler) GetByCategory(c *gin.Context) {
	category := c.Param("category")

	settingService := service.GetSettingService(h.db)

	settings, err := settingService.GetByCategory(category)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取设置失败"})
		return
	}

	c.JSON(http.StatusOK, settings)
}

func (h *SettingHandler) GetAll(c *gin.Context) {
	settingService := service.GetSettingService(h.db)

	settings, err := settingService.GetAll()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取设置失败"})
		return
	}

	c.JSON(http.StatusOK, settings)
}

func (h *SettingHandler) GetAllList(c *gin.Context) {
	settingService := service.GetSettingService(h.db)

	settings, err := settingService.GetAllList()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取设置列表失败"})
		return
	}

	c.JSON(http.StatusOK, settings)
}

func (h *SettingHandler) Set(c *gin.Context) {
	var req struct {
		Key      string `json:"key" binding:"required"`
		Value    string `json:"value"`
		Category string `json:"category"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	settingService := service.GetSettingService(h.db)

	if err := settingService.Set(req.Key, req.Value, req.Category); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "设置保存失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "设置保存成功"})
}

func (h *SettingHandler) SetMultiple(c *gin.Context) {
	var req struct {
		Settings map[string]string `json:"settings" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	settingService := service.GetSettingService(h.db)

	for key, value := range req.Settings {
		settingService.Set(key, value, "")
	}

	c.JSON(http.StatusOK, gin.H{"message": "设置保存成功"})
}

func (h *SettingHandler) Delete(c *gin.Context) {
	key := c.Param("key")

	settingService := service.GetSettingService(h.db)

	if err := settingService.Delete(key); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "删除设置失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "删除成功"})
}

func (h *SettingHandler) GetSiteInfo(c *gin.Context) {
	settingService := service.GetSettingService(h.db)

	settings, _ := settingService.GetByCategory("general")

	siteName := "CSHub文档教程网"
	if val, ok := settings["site_name"]; ok {
		siteName = val
	}

	siteDescription := ""
	if val, ok := settings["site_description"]; ok {
		siteDescription = val
	}

	siteKeywords := ""
	if val, ok := settings["site_keywords"]; ok {
		siteKeywords = val
	}

	siteLogo := ""
	if val, ok := settings["site_logo"]; ok {
		siteLogo = val
	}

	siteFavicon := ""
	if val, ok := settings["site_favicon"]; ok {
		siteFavicon = val
	}

	siteCopyright := ""
	if val, ok := settings["site_copyright"]; ok {
		siteCopyright = val
	}

	c.JSON(http.StatusOK, gin.H{
		"site_name":        siteName,
		"site_description": siteDescription,
		"site_keywords":    siteKeywords,
		"site_logo":        siteLogo,
		"site_favicon":     siteFavicon,
		"site_copyright":   siteCopyright,
	})
}

func (h *SettingHandler) GetUserSettings(c *gin.Context) {
	settingService := service.GetSettingService(h.db)

	userSettings, _ := settingService.GetByCategory("user")

	registrationEnabled := true
	if val, ok := userSettings["registration_enabled"]; ok && val == "false" {
		registrationEnabled = false
	}

	emailVerificationRequired := false
	if val, ok := userSettings["email_verification_required"]; ok && val == "true" {
		emailVerificationRequired = true
	}

	defaultUserRole := "user"
	if val, ok := userSettings["default_user_role"]; ok && val == "user" {
		defaultUserRole = val
	}

	passwordMinLength := 6
	if val, ok := userSettings["password_min_length"]; ok {
		if num, err := strconv.Atoi(val); err == nil && num >= 6 {
			passwordMinLength = num
		}
	}

	emailVerificationRetentionDays := 30
	if val, ok := userSettings["email_verification_retention_days"]; ok {
		if num, err := strconv.Atoi(val); err == nil && num >= 0 {
			emailVerificationRetentionDays = num
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"registration_enabled":              registrationEnabled,
		"email_verification_required":       emailVerificationRequired,
		"email_verification_retention_days": emailVerificationRetentionDays,
		"default_user_role":                 defaultUserRole,
		"password_min_length":               passwordMinLength,
	})
}

func (h *SettingHandler) GetContentSettings(c *gin.Context) {
	settingService := service.GetSettingService(h.db)

	settings, _ := settingService.GetByCategory("content")

	articlePerPage := 10
	if val, ok := settings["article_per_page"]; ok {
		if num, err := strconv.Atoi(val); err == nil {
			articlePerPage = num
		}
	}

	guestCommentCooldownSeconds := 30
	if val, ok := settings["guest_comment_cooldown_seconds"]; ok {
		if num, err := strconv.Atoi(val); err == nil && num >= 0 {
			guestCommentCooldownSeconds = num
		}
	}

	guestCommentEmailResendCooldownSeconds := 60
	if val, ok := settings["guest_comment_email_resend_cooldown_seconds"]; ok {
		if num, err := strconv.Atoi(val); err == nil && num >= 0 {
			guestCommentEmailResendCooldownSeconds = num
		}
	}

	guestCommentEmailVerificationRetentionDays := 30
	if val, ok := settings["guest_comment_email_verification_retention_days"]; ok {
		if num, err := strconv.Atoi(val); err == nil && num >= 0 {
			guestCommentEmailVerificationRetentionDays = num
		}
	}

	guestCommentDuplicateWindowMinutes := 10
	if val, ok := settings["guest_comment_duplicate_window_minutes"]; ok {
		if num, err := strconv.Atoi(val); err == nil && num >= 0 {
			guestCommentDuplicateWindowMinutes = num
		}
	}

	guestCommentCaptchaEnabled := "true"
	if val, ok := settings["guest_comment_captcha_enabled"]; ok && val == "false" {
		guestCommentCaptchaEnabled = "false"
	}

	guestCommentEmailVerificationEnabled := "false"
	if val, ok := settings["guest_comment_email_verification_enabled"]; ok && val == "true" {
		guestCommentEmailVerificationEnabled = "true"
	}

	commentSensitiveAction := "pending"
	if val, ok := settings["comment_sensitive_action"]; ok {
		switch val {
		case "reject", "pending":
			commentSensitiveAction = val
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"guest_comment_captcha_enabled":                   guestCommentCaptchaEnabled,
		"guest_comment_email_verification_enabled":        guestCommentEmailVerificationEnabled,
		"guest_comment_email_resend_cooldown_seconds":     guestCommentEmailResendCooldownSeconds,
		"guest_comment_email_verification_retention_days": guestCommentEmailVerificationRetentionDays,
		"comment_enabled":                                 settings["comment_enabled"],
		"comment_moderation":                              settings["comment_moderation"],
		"comment_need_login":                              settings["comment_need_login"],
		"guest_comment_cooldown_seconds":                  guestCommentCooldownSeconds,
		"guest_comment_duplicate_window_minutes":          guestCommentDuplicateWindowMinutes,
		"comment_sensitive_action":                        commentSensitiveAction,
		"highlight_comment_enabled":                       settings["highlight_comment_enabled"],
		"article_per_page":                                articlePerPage,
		"default_cover_image":                             settings["default_cover_image"],
	})
}

func (h *SettingHandler) GetSearchSettings(c *gin.Context) {
	settingService := service.GetSettingService(h.db)

	settings, _ := settingService.GetByCategory("search")

	searchEnabled := true
	if val, ok := settings["search_enabled"]; ok && val == "false" {
		searchEnabled = false
	}

	searchSuggestionEnabled := true
	if val, ok := settings["search_suggestion_enabled"]; ok && val == "false" {
		searchSuggestionEnabled = false
	}

	c.JSON(http.StatusOK, gin.H{
		"search_enabled":            searchEnabled,
		"search_suggestion_enabled": searchSuggestionEnabled,
	})
}

func (h *SettingHandler) GetEmailSettings(c *gin.Context) {
	settingService := service.GetSettingService(h.db)

	settings, _ := settingService.GetByCategory("email")

	c.JSON(http.StatusOK, gin.H{
		"smtp_host":       settings["smtp_host"],
		"smtp_port":       settings["smtp_port"],
		"smtp_username":   settings["smtp_username"],
		"smtp_password":   settings["smtp_password"],
		"smtp_from_email": settings["smtp_from_email"],
		"smtp_from_name":  settings["smtp_from_name"],
	})
}

func (h *SettingHandler) InitSettings(c *gin.Context) {
	settingService := service.GetSettingService(h.db)

	if err := settingService.InitDefaults(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "初始化设置失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "设置初始化成功"})
}
