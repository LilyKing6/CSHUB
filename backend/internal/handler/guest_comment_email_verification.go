package handler

import (
	"cshub/internal/config"
	"cshub/internal/service"
	"cshub/internal/utils"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type GuestCommentEmailVerificationHandler struct {
	cfg *config.Config
	db  *gorm.DB
}

func NewGuestCommentEmailVerificationHandler(cfg *config.Config, db *gorm.DB) *GuestCommentEmailVerificationHandler {
	return &GuestCommentEmailVerificationHandler{cfg: cfg, db: db}
}

func getGuestCommentEmailVerificationRetentionDays(settingService *service.SettingService) int {
	retentionDays := settingService.GetInt("guest_comment_email_verification_retention_days", 30)
	if retentionDays < 0 {
		return 0
	}

	return retentionDays
}

func buildGuestCommentVerificationResendKey(c *gin.Context, commentType string, commentID uint) string {
	return fmt.Sprintf(
		"resend:guest-comment-email:%s:%s:%d",
		buildGuestRequestSourceKey(c),
		strings.TrimSpace(commentType),
		commentID,
	)
}

func enforceGuestCommentVerificationResendCooldown(
	c *gin.Context,
	db *gorm.DB,
	settingService *service.SettingService,
	commentType string,
	commentID uint,
) bool {
	cooldownSeconds := settingService.GetInt("guest_comment_email_resend_cooldown_seconds", 60)
	if cooldownSeconds <= 0 {
		return true
	}

	allowed, remaining, err := service.GetGuestCommentRateLimitService(db).Allow(
		buildGuestCommentVerificationResendKey(c, commentType, commentID),
		cooldownSeconds,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "检查重发频率失败"})
		return false
	}
	if allowed {
		return true
	}

	c.JSON(http.StatusTooManyRequests, gin.H{
		"error": "验证邮件发送过于频繁，请 " + strconv.Itoa(remaining) + " 秒后再试",
	})
	return false
}

func (h *GuestCommentEmailVerificationHandler) sendVerificationEmail(commentType string, commentID uint, email string) (string, error) {
	verification, err := service.GetGuestCommentEmailVerificationService(h.db).Create(commentType, commentID, email)
	if err != nil {
		return "", err
	}

	verifyURL := strings.TrimRight(h.cfg.App.FrontendURL, "/") +
		"/guest-comment/email-verification/confirm?token=" + verification.Token

	settingService := service.GetSettingService(h.db)
	emailSettings, err := settingService.GetByCategory("email")
	if err != nil {
		return "", err
	}

	subject := "CSHub 游客评论邮箱验证"
	body := "你在 CSHub 提交了一条游客评论。\n\n请访问以下链接验证邮箱后显示评论：\n" + verifyURL + "\n\n该链接 24 小时内有效。"

	if err := utils.SendEmail(emailSettings, []string{email}, subject, body); err != nil {
		if h.cfg.Server.Mode == "debug" {
			return verifyURL, nil
		}

		_ = service.GetGuestCommentEmailVerificationService(h.db).DeleteByTarget(commentType, commentID)
		return "", err
	}

	return "", nil
}

func (h *GuestCommentEmailVerificationHandler) Confirm(c *gin.Context) {
	var req struct {
		Token string `json:"token" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	result, err := service.GetGuestCommentEmailVerificationService(h.db).Confirm(req.Token)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":      "邮箱验证成功",
		"article_slug": result.ArticleSlug,
		"comment_type": result.CommentType,
		"comment_id":   result.CommentID,
	})
}

func (h *GuestCommentEmailVerificationHandler) Resend(c *gin.Context) {
	var req struct {
		Token       string `json:"token"`
		CommentType string `json:"comment_type"`
		CommentID   uint   `json:"comment_id"`
		Email       string `json:"email" binding:"omitempty,email"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	verificationService := service.GetGuestCommentEmailVerificationService(h.db)

	var (
		target *service.GuestCommentEmailVerificationTarget
		err    error
	)

	if strings.TrimSpace(req.Token) != "" {
		target, err = verificationService.ResolveTargetByToken(req.Token)
	} else {
		if strings.TrimSpace(req.CommentType) == "" || req.CommentID == 0 || strings.TrimSpace(req.Email) == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "缺少待验证评论信息"})
			return
		}
		target, err = verificationService.ResolveTarget(req.CommentType, req.CommentID, req.Email)
	}
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if target.Verified {
		c.JSON(http.StatusOK, gin.H{
			"message":      "邮箱已验证，无需重复发送",
			"article_slug": target.ArticleSlug,
			"comment_type": target.CommentType,
			"comment_id":   target.CommentID,
			"email":        target.Email,
		})
		return
	}

	settingService := service.GetSettingService(h.db)
	if !enforceGuestCommentVerificationResendCooldown(c, h.db, settingService, target.CommentType, target.CommentID) {
		return
	}

	verifyURL, err := h.sendVerificationEmail(target.CommentType, target.CommentID, target.Email)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "发送验证邮件失败"})
		return
	}

	resp := gin.H{
		"message":      "验证邮件已发送",
		"article_slug": target.ArticleSlug,
		"comment_type": target.CommentType,
		"comment_id":   target.CommentID,
		"email":        target.Email,
	}
	if verifyURL != "" {
		resp["message"] = "验证链接已生成（开发模式未发送邮件）"
		resp["verify_url"] = verifyURL
	}

	c.JSON(http.StatusOK, resp)
}

func (h *GuestCommentEmailVerificationHandler) AdminResend(c *gin.Context) {
	var req struct {
		CommentType string `json:"comment_type" binding:"required"`
		CommentID   uint   `json:"comment_id" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	target, err := service.GetGuestCommentEmailVerificationService(h.db).ResolveTargetByID(req.CommentType, req.CommentID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if target.Verified {
		c.JSON(http.StatusOK, gin.H{
			"message":      "邮箱已验证，无需重复发送",
			"article_slug": target.ArticleSlug,
			"comment_type": target.CommentType,
			"comment_id":   target.CommentID,
		})
		return
	}

	verifyURL, err := h.sendVerificationEmail(target.CommentType, target.CommentID, target.Email)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "发送验证邮件失败"})
		return
	}

	resp := gin.H{
		"message":      "验证邮件已发送",
		"article_slug": target.ArticleSlug,
		"comment_type": target.CommentType,
		"comment_id":   target.CommentID,
	}
	if verifyURL != "" {
		resp["message"] = "验证链接已生成（开发模式未发送邮件）"
		resp["verify_url"] = verifyURL
	}

	c.JSON(http.StatusOK, resp)
}

func (h *GuestCommentEmailVerificationHandler) AdminInvalidate(c *gin.Context) {
	var req struct {
		CommentType string `json:"comment_type" binding:"required"`
		CommentID   uint   `json:"comment_id" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	target, err := service.GetGuestCommentEmailVerificationService(h.db).Invalidate(req.CommentType, req.CommentID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":      "待验证状态已作废",
		"article_slug": target.ArticleSlug,
		"comment_type": target.CommentType,
		"comment_id":   target.CommentID,
	})
}

func (h *GuestCommentEmailVerificationHandler) List(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "10"))
	commentType := c.DefaultQuery("comment_type", "")
	auditState := c.DefaultQuery("audit_state", "")

	settingService := service.GetSettingService(h.db)
	if _, err := service.GetGuestCommentEmailVerificationService(h.db).
		CleanupHistory(getGuestCommentEmailVerificationRetentionDays(settingService)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "清理验证记录失败"})
		return
	}

	records, total, err := service.GetGuestCommentEmailVerificationService(h.db).
		GetAuditRecords(page, pageSize, commentType, auditState)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取验证记录失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"list":  records,
		"total": total,
		"page":  page,
		"size":  pageSize,
	})
}

func (h *GuestCommentEmailVerificationHandler) AdminCleanup(c *gin.Context) {
	settingService := service.GetSettingService(h.db)
	deleted, err := service.GetGuestCommentEmailVerificationService(h.db).
		CleanupHistory(getGuestCommentEmailVerificationRetentionDays(settingService))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "清理验证记录失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":       "验证记录清理完成",
		"deleted_count": deleted,
	})
}
