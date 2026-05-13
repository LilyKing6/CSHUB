package handler

import (
	"crypto/sha256"
	"cshub/internal/config"
	"cshub/internal/model"
	"cshub/internal/service"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"net/mail"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type CommentHandler struct {
	cfg *config.Config
	db  *gorm.DB
}

const (
	reviewStateApproved = "approved"
	reviewStatePending  = "pending"
	reviewStateHidden   = "hidden"
	reviewStateRejected = "rejected"
)

func NewCommentHandler(cfg *config.Config, db *gorm.DB) *CommentHandler {
	return &CommentHandler{cfg: cfg, db: db}
}

func resolveCommentAuthor(c *gin.Context, requireLogin bool, guestName string) (*uint, string, bool) {
	if userID, exists := c.Get("user_id"); exists {
		id := userID.(uint)
		return &id, "", true
	}

	if requireLogin {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "请登录后评论"})
		return nil, "", false
	}

	name := strings.TrimSpace(guestName)
	if name == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请输入你的称呼"})
		return nil, "", false
	}
	if len([]rune(name)) > 50 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "称呼长度不能超过 50 个字符"})
		return nil, "", false
	}

	return nil, name, true
}

func resolveGuestCommentEmail(settingService *service.SettingService, userID *uint, guestEmail string, c *gin.Context) (string, bool) {
	if userID != nil || !settingService.GetBool("guest_comment_email_verification_enabled", false) {
		return "", true
	}

	trimmed := strings.TrimSpace(guestEmail)
	if trimmed == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请输入邮箱"})
		return "", false
	}

	address, err := mail.ParseAddress(trimmed)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请输入有效邮箱"})
		return "", false
	}

	return strings.TrimSpace(address.Address), true
}

func (h *CommentHandler) sendGuestCommentVerificationEmail(commentType string, commentID uint, email string) (string, error) {
	return NewGuestCommentEmailVerificationHandler(h.cfg, h.db).sendVerificationEmail(commentType, commentID, email)
}

func enforceGuestCommentCooldown(c *gin.Context, db *gorm.DB, settingService *service.SettingService, userID *uint) bool {
	if userID != nil {
		return true
	}

	cooldownSeconds := settingService.GetInt("guest_comment_cooldown_seconds", 30)
	if cooldownSeconds <= 0 {
		return true
	}

	allowed, remaining, err := service.GetGuestCommentRateLimitService(db).Allow(buildGuestRequestSourceKey(c), cooldownSeconds)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "检查评论频率失败"})
		return false
	}
	if allowed {
		return true
	}

	c.JSON(http.StatusTooManyRequests, gin.H{
		"error": "操作过于频繁，请 " + strconv.Itoa(remaining) + " 秒后再试",
	})
	return false
}

func enforceGuestDuplicateComment(
	c *gin.Context,
	db *gorm.DB,
	settingService *service.SettingService,
	userID *uint,
	duplicateKey string,
) bool {
	if userID != nil || duplicateKey == "" {
		return true
	}

	windowMinutes := settingService.GetInt("guest_comment_duplicate_window_minutes", 10)
	if windowMinutes <= 0 {
		return true
	}

	allowed, remaining, err := service.GetGuestCommentRateLimitService(db).Allow(duplicateKey, windowMinutes*60)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "检查重复评论失败"})
		return false
	}
	if allowed {
		return true
	}

	c.JSON(http.StatusTooManyRequests, gin.H{
		"error": "相同内容已提交过，请 " + strconv.Itoa(remaining) + " 秒后再试",
	})
	return false
}

func buildGuestRequestSourceKey(c *gin.Context) string {
	raw := c.ClientIP() + "\n" + strings.TrimSpace(c.Request.UserAgent())
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

func normalizeGuestCommentContent(content string) string {
	normalized := strings.Join(strings.Fields(strings.TrimSpace(content)), " ")
	return strings.ToLower(normalized)
}

func hashGuestCommentValue(value string) string {
	sum := sha256.Sum256([]byte(value))
	return hex.EncodeToString(sum[:])
}

func buildCommentDuplicateKey(c *gin.Context, articleID, parentID uint, content string) string {
	normalized := normalizeGuestCommentContent(content)
	if normalized == "" {
		return ""
	}

	return fmt.Sprintf(
		"dup:comment:%s:%d:%d:%s",
		buildGuestRequestSourceKey(c),
		articleID,
		parentID,
		hashGuestCommentValue(normalized),
	)
}

func buildHighlightDuplicateKey(c *gin.Context, articleID, parentID uint, highlightID, content string) string {
	normalizedContent := normalizeGuestCommentContent(content)
	normalizedHighlightID := strings.TrimSpace(highlightID)
	if normalizedContent == "" || normalizedHighlightID == "" {
		return ""
	}

	return fmt.Sprintf(
		"dup:highlight:%s:%d:%d:%s:%s",
		buildGuestRequestSourceKey(c),
		articleID,
		parentID,
		hashGuestCommentValue(normalizedHighlightID),
		hashGuestCommentValue(normalizedContent),
	)
}

func enforceGuestCommentCaptcha(
	c *gin.Context,
	db *gorm.DB,
	settingService *service.SettingService,
	userID *uint,
	captchaToken,
	captchaAnswer string,
) bool {
	if userID != nil || !settingService.GetBool("guest_comment_captcha_enabled", true) {
		return true
	}

	if strings.TrimSpace(captchaToken) == "" || strings.TrimSpace(captchaAnswer) == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请输入验证码"})
		return false
	}

	err := service.GetGuestCommentCaptchaService(db).Verify(captchaToken, captchaAnswer)
	if err == nil {
		return true
	}
	if errors.Is(err, service.ErrGuestCommentCaptchaInvalid) ||
		errors.Is(err, service.ErrGuestCommentCaptchaExpired) ||
		errors.Is(err, service.ErrGuestCommentCaptchaIncorrect) {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return false
	}

	c.JSON(http.StatusInternalServerError, gin.H{"error": "验证验证码失败"})
	return false
}

func normalizeReviewMetadata(status int, reviewState, reviewReason string) (int, string, string) {
	state := strings.ToLower(strings.TrimSpace(reviewState))
	reason := strings.TrimSpace(reviewReason)

	switch state {
	case reviewStateApproved, reviewStatePending, reviewStateHidden, reviewStateRejected:
	default:
		if status == 1 {
			state = reviewStateApproved
		} else {
			state = reviewStateHidden
		}
	}

	switch state {
	case reviewStateApproved:
		return 1, reviewStateApproved, ""
	case reviewStatePending:
		if reason == "" {
			reason = "需人工审核"
		}
		return 0, reviewStatePending, reason
	case reviewStateRejected:
		if reason == "" {
			reason = "审核未通过"
		}
		return 0, reviewStateRejected, reason
	default:
		return 0, reviewStateHidden, reason
	}
}

func applySensitiveContentPolicy(
	c *gin.Context,
	settingService *service.SettingService,
	content string,
	status *int,
	reviewState *string,
	reviewReason *string,
) bool {
	if status == nil || reviewState == nil || reviewReason == nil {
		return true
	}

	rawWords, _ := settingService.Get("comment_sensitive_words")
	words := service.ParseSensitiveWords(rawWords)
	if len(words) == 0 {
		return true
	}

	matchedWord := service.FindSensitiveWord(content, words)
	if matchedWord == "" {
		return true
	}

	action := "pending"
	if value, err := settingService.Get("comment_sensitive_action"); err == nil {
		switch strings.TrimSpace(value) {
		case "reject", "pending":
			action = strings.TrimSpace(value)
		}
	}
	if action == "reject" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "评论包含敏感内容，请修改后再提交"})
		return false
	}

	*status = 0
	*reviewState = reviewStatePending
	*reviewReason = "命中敏感词: " + matchedWord
	return true
}

func (h *CommentHandler) Create(c *gin.Context) {
	settingService := service.GetSettingService(h.db)

	if !settingService.GetBool("comment_enabled", true) {
		c.JSON(http.StatusForbidden, gin.H{"error": "评论功能已关闭"})
		return
	}

	var req struct {
		ArticleID     uint   `json:"article_id" binding:"required"`
		ParentID      uint   `json:"parent_id"`
		GuestName     string `json:"guest_name"`
		GuestEmail    string `json:"guest_email"`
		CaptchaToken  string `json:"captcha_token"`
		CaptchaAnswer string `json:"captcha_answer"`
		Content       string `json:"content" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID, guestName, ok := resolveCommentAuthor(c, settingService.GetBool("comment_need_login", false), req.GuestName)
	if !ok {
		return
	}
	guestEmail, ok := resolveGuestCommentEmail(settingService, userID, req.GuestEmail, c)
	if !ok {
		return
	}

	var article model.Article
	if err := h.db.Where("id = ? AND is_draft = 0 AND status = 1", req.ArticleID).First(&article).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "文章不存在或不可评论"})
		return
	}

	commentService := service.GetCommentService(h.db)
	status := 1
	reviewState := reviewStateApproved
	reviewReason := ""
	if settingService.GetBool("comment_moderation", false) {
		status = 0
		reviewState = reviewStatePending
		reviewReason = "需人工审核"
	}
	if !applySensitiveContentPolicy(c, settingService, req.Content, &status, &reviewState, &reviewReason) {
		return
	}
	if !enforceGuestDuplicateComment(c, h.db, settingService, userID, buildCommentDuplicateKey(c, req.ArticleID, req.ParentID, req.Content)) {
		return
	}
	if !enforceGuestCommentCooldown(c, h.db, settingService, userID) {
		return
	}
	if !enforceGuestCommentCaptcha(c, h.db, settingService, userID, req.CaptchaToken, req.CaptchaAnswer) {
		return
	}
	status, reviewState, reviewReason = normalizeReviewMetadata(status, reviewState, reviewReason)

	comment := &model.Comment{
		ArticleID:          req.ArticleID,
		UserID:             userID,
		GuestName:          guestName,
		GuestEmail:         guestEmail,
		GuestEmailVerified: guestEmail == "",
		ParentID:           req.ParentID,
		Content:            req.Content,
		Status:             status,
		ReviewState:        reviewState,
		ReviewReason:       reviewReason,
	}

	if err := commentService.Create(comment); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "创建评论失败"})
		return
	}

	response := gin.H{
		"message":        "评论创建成功",
		"comment":        comment,
		"pending_review": reviewState == reviewStatePending,
	}
	if guestEmail != "" {
		verifyURL, err := h.sendGuestCommentVerificationEmail(service.GuestCommentTypeComment, comment.ID, guestEmail)
		if err != nil {
			_ = commentService.Delete(comment.ID)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "发送邮箱验证邮件失败"})
			return
		}

		response["message"] = "评论已提交，请先验证邮箱"
		response["guest_email_verification_required"] = true
		response["email"] = guestEmail
		if verifyURL != "" {
			response["verify_url"] = verifyURL
		}
	}

	c.JSON(http.StatusCreated, response)
}

func (h *CommentHandler) GetByArticle(c *gin.Context) {
	settingService := service.GetSettingService(h.db)
	if !settingService.GetBool("comment_enabled", true) {
		c.JSON(http.StatusOK, []model.Comment{})
		return
	}

	slug := c.Param("slug")

	articleService := service.GetArticleService(h.db)
	article, err := articleService.GetPublishedBySlug(slug)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "文章不存在"})
		return
	}

	commentService := service.GetCommentService(h.db)

	comments, err := commentService.GetByArticleID(article.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取评论失败"})
		return
	}

	c.JSON(http.StatusOK, comments)
}

func (h *CommentHandler) GetByArticleForAdmin(c *gin.Context) {
	slug := c.Param("slug")

	articleService := service.GetArticleService(h.db)
	article, err := articleService.GetBySlug(slug)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "文章不存在"})
		return
	}

	commentService := service.GetCommentService(h.db)

	comments, err := commentService.GetByArticleIDForAdmin(article.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取评论失败"})
		return
	}

	c.JSON(http.StatusOK, comments)
}

func (h *CommentHandler) Update(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的评论ID"})
		return
	}

	var req struct {
		Content      string  `json:"content"`
		Status       *int    `json:"status"`
		ReviewState  *string `json:"review_state"`
		ReviewReason *string `json:"review_reason"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	commentService := service.GetCommentService(h.db)

	comment, err := commentService.GetByID(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "评论不存在"})
		return
	}
	if !requireOptionalOwnerOrAdmin(c, comment.UserID, "无权限修改该评论") {
		return
	}

	if req.Content != "" {
		comment.Content = req.Content
	}
	if req.Status != nil || req.ReviewState != nil || req.ReviewReason != nil {
		if !requireAdmin(c, "仅管理员可更新评论审核状态") {
			return
		}

		status := comment.Status
		reviewState := comment.ReviewState
		reviewReason := comment.ReviewReason
		if req.Status != nil {
			status = *req.Status
		}
		if req.ReviewState != nil {
			reviewState = *req.ReviewState
		}
		if req.ReviewReason != nil {
			reviewReason = *req.ReviewReason
		}

		comment.Status, comment.ReviewState, comment.ReviewReason = normalizeReviewMetadata(status, reviewState, reviewReason)
	}

	if err := commentService.Update(comment); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "更新评论失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "评论更新成功"})
}

func (h *CommentHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的评论ID"})
		return
	}

	commentService := service.GetCommentService(h.db)
	comment, err := commentService.GetByID(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "评论不存在"})
		return
	}
	if !requireOptionalOwnerOrAdmin(c, comment.UserID, "无权限删除该评论") {
		return
	}

	if err := commentService.Delete(uint(id)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "删除评论失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "评论删除成功"})
}

func (h *CommentHandler) List(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "10"))
	authorFilter := c.DefaultQuery("author_filter", service.AdminCommentAuthorFilterAll)
	articleSlug := strings.TrimSpace(c.Query("article_slug"))
	commentID, _ := strconv.ParseUint(c.Query("comment_id"), 10, 32)

	commentService := service.GetCommentService(h.db)

	comments, total, err := commentService.GetAll(page, pageSize, authorFilter, articleSlug, uint(commentID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取评论列表失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"list":  comments,
		"total": total,
		"page":  page,
		"size":  pageSize,
	})
}

type HighlightCommentHandler struct {
	cfg *config.Config
	db  *gorm.DB
}

func NewHighlightCommentHandler(cfg *config.Config, db *gorm.DB) *HighlightCommentHandler {
	return &HighlightCommentHandler{cfg: cfg, db: db}
}

func (h *HighlightCommentHandler) Create(c *gin.Context) {
	settingService := service.GetSettingService(h.db)

	if !settingService.GetBool("highlight_comment_enabled", true) {
		c.JSON(http.StatusForbidden, gin.H{"error": "划线评论功能已关闭"})
		return
	}

	var req struct {
		ArticleID     uint   `json:"article_id" binding:"required"`
		HighlightID   string `json:"highlight_id"`
		SelectedText  string `json:"selected_text"`
		StartOffset   int    `json:"start_offset"`
		EndOffset     int    `json:"end_offset"`
		GuestName     string `json:"guest_name"`
		GuestEmail    string `json:"guest_email"`
		CaptchaToken  string `json:"captcha_token"`
		CaptchaAnswer string `json:"captcha_answer"`
		Content       string `json:"content" binding:"required"`
		ParentID      uint   `json:"parent_id"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID, guestName, ok := resolveCommentAuthor(c, settingService.GetBool("comment_need_login", false), req.GuestName)
	if !ok {
		return
	}
	guestEmail, ok := resolveGuestCommentEmail(settingService, userID, req.GuestEmail, c)
	if !ok {
		return
	}

	highlightService := service.GetHighlightCommentService(h.db)
	status := 1
	reviewState := reviewStateApproved
	reviewReason := ""
	if settingService.GetBool("comment_moderation", false) {
		status = 0
		reviewState = reviewStatePending
		reviewReason = "需人工审核"
	}

	if req.ParentID > 0 {
		var parent model.HighlightComment
		if err := h.db.First(&parent, req.ParentID).Error; err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "父划线评论不存在"})
			return
		}

		req.ArticleID = parent.ArticleID
		if req.HighlightID == "" {
			req.HighlightID = parent.HighlightID
		}
		if req.SelectedText == "" {
			req.SelectedText = parent.SelectedText
		}
		if req.StartOffset == 0 && req.EndOffset == 0 {
			req.StartOffset = parent.StartOffset
			req.EndOffset = parent.EndOffset
			if req.EndOffset <= req.StartOffset {
				start, end, ok := service.ParseHighlightRange(parent.HighlightID)
				if ok {
					req.StartOffset = start
					req.EndOffset = end
				}
			}
		}
	}

	if req.StartOffset == 0 && req.EndOffset == 0 {
		start, end, ok := service.ParseHighlightRange(req.HighlightID)
		if ok {
			req.StartOffset = start
			req.EndOffset = end
		}
	}

	if req.HighlightID == "" && req.EndOffset > req.StartOffset {
		req.HighlightID = fmt.Sprintf("range:%d:%d", req.StartOffset, req.EndOffset)
	}
	if req.HighlightID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "缺少划线锚点"})
		return
	}
	if req.SelectedText == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "缺少选中文本"})
		return
	}

	var article model.Article
	if err := h.db.Where("id = ? AND is_draft = 0 AND status = 1", req.ArticleID).First(&article).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "文章不存在或不可评论"})
		return
	}
	if !applySensitiveContentPolicy(c, settingService, req.Content, &status, &reviewState, &reviewReason) {
		return
	}
	if !enforceGuestDuplicateComment(c, h.db, settingService, userID, buildHighlightDuplicateKey(c, req.ArticleID, req.ParentID, req.HighlightID, req.Content)) {
		return
	}
	if !enforceGuestCommentCooldown(c, h.db, settingService, userID) {
		return
	}
	if !enforceGuestCommentCaptcha(c, h.db, settingService, userID, req.CaptchaToken, req.CaptchaAnswer) {
		return
	}
	status, reviewState, reviewReason = normalizeReviewMetadata(status, reviewState, reviewReason)

	comment := &model.HighlightComment{
		ArticleID:          req.ArticleID,
		UserID:             userID,
		GuestName:          guestName,
		GuestEmail:         guestEmail,
		GuestEmailVerified: guestEmail == "",
		HighlightID:        req.HighlightID,
		SelectedText:       req.SelectedText,
		StartOffset:        req.StartOffset,
		EndOffset:          req.EndOffset,
		Content:            req.Content,
		ParentID:           req.ParentID,
		Status:             status,
		ReviewState:        reviewState,
		ReviewReason:       reviewReason,
	}

	if err := highlightService.Create(comment); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "创建划线评论失败"})
		return
	}

	response := gin.H{
		"message":        "划线评论创建成功",
		"comment":        comment,
		"pending_review": reviewState == reviewStatePending,
	}
	if guestEmail != "" {
		verifyURL, err := NewGuestCommentEmailVerificationHandler(h.cfg, h.db).sendVerificationEmail(service.GuestCommentTypeHighlight, comment.ID, guestEmail)
		if err != nil {
			_ = highlightService.Delete(comment.ID)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "发送邮箱验证邮件失败"})
			return
		}

		response["message"] = "划线评论已提交，请先验证邮箱"
		response["guest_email_verification_required"] = true
		response["email"] = guestEmail
		if verifyURL != "" {
			response["verify_url"] = verifyURL
		}
	}

	c.JSON(http.StatusCreated, response)
}

func (h *HighlightCommentHandler) GetByArticle(c *gin.Context) {
	settingService := service.GetSettingService(h.db)
	if !settingService.GetBool("highlight_comment_enabled", true) {
		c.JSON(http.StatusOK, []model.HighlightComment{})
		return
	}

	slug := c.Param("slug")

	articleService := service.GetArticleService(h.db)
	article, err := articleService.GetPublishedBySlug(slug)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "文章不存在"})
		return
	}

	highlightService := service.GetHighlightCommentService(h.db)

	comments, err := highlightService.GetByArticleID(article.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取划线评论失败"})
		return
	}

	c.JSON(http.StatusOK, comments)
}

func (h *HighlightCommentHandler) GetByArticleForAdmin(c *gin.Context) {
	slug := c.Param("slug")

	articleService := service.GetArticleService(h.db)
	article, err := articleService.GetBySlug(slug)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "文章不存在"})
		return
	}

	highlightService := service.GetHighlightCommentService(h.db)

	comments, err := highlightService.GetByArticleIDForAdmin(article.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取划线评论失败"})
		return
	}

	c.JSON(http.StatusOK, comments)
}

func (h *HighlightCommentHandler) Update(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的评论ID"})
		return
	}

	var req struct {
		Content      string  `json:"content"`
		Status       *int    `json:"status"`
		ReviewState  *string `json:"review_state"`
		ReviewReason *string `json:"review_reason"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	highlightService := service.GetHighlightCommentService(h.db)

	var comment model.HighlightComment
	if err := h.db.First(&comment, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "评论不存在"})
		return
	}
	if !requireOptionalOwnerOrAdmin(c, comment.UserID, "无权限修改该划线评论") {
		return
	}

	if req.Content != "" {
		comment.Content = req.Content
	}
	if req.Status != nil || req.ReviewState != nil || req.ReviewReason != nil {
		if !requireAdmin(c, "仅管理员可更新划线评论审核状态") {
			return
		}

		status := comment.Status
		reviewState := comment.ReviewState
		reviewReason := comment.ReviewReason
		if req.Status != nil {
			status = *req.Status
		}
		if req.ReviewState != nil {
			reviewState = *req.ReviewState
		}
		if req.ReviewReason != nil {
			reviewReason = *req.ReviewReason
		}

		comment.Status, comment.ReviewState, comment.ReviewReason = normalizeReviewMetadata(status, reviewState, reviewReason)
	}

	if err := highlightService.Update(&comment); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "更新划线评论失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "划线评论更新成功"})
}

func (h *HighlightCommentHandler) List(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "10"))
	authorFilter := c.DefaultQuery("author_filter", service.AdminCommentAuthorFilterAll)
	articleSlug := strings.TrimSpace(c.Query("article_slug"))
	commentID, _ := strconv.ParseUint(c.Query("comment_id"), 10, 32)

	highlightService := service.GetHighlightCommentService(h.db)

	comments, total, err := highlightService.GetAll(page, pageSize, authorFilter, articleSlug, uint(commentID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取划线评论列表失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"list":  comments,
		"total": total,
		"page":  page,
		"size":  pageSize,
	})
}

func (h *HighlightCommentHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的评论ID"})
		return
	}

	highlightService := service.GetHighlightCommentService(h.db)
	var comment model.HighlightComment
	if err := h.db.First(&comment, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "评论不存在"})
		return
	}
	if !requireOptionalOwnerOrAdmin(c, comment.UserID, "无权限删除该划线评论") {
		return
	}

	if err := highlightService.Delete(uint(id)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "删除划线评论失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "划线评论删除成功"})
}
