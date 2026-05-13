package handler

import (
	"cshub/internal/service"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type GuestCommentCaptchaHandler struct {
	db *gorm.DB
}

func NewGuestCommentCaptchaHandler(db *gorm.DB) *GuestCommentCaptchaHandler {
	return &GuestCommentCaptchaHandler{db: db}
}

func (h *GuestCommentCaptchaHandler) Get(c *gin.Context) {
	settingService := service.GetSettingService(h.db)
	if !settingService.GetBool("guest_comment_captcha_enabled", true) {
		c.JSON(http.StatusOK, gin.H{"enabled": false})
		return
	}

	challenge, err := service.GetGuestCommentCaptchaService(h.db).Create()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "生成验证码失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"enabled":    true,
		"token":      challenge.Token,
		"question":   challenge.Question,
		"expires_at": challenge.ExpiresAt,
	})
}
