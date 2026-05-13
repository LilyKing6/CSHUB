package handler

import (
	"cshub/internal/config"
	"cshub/internal/model"
	"cshub/internal/service"
	"cshub/internal/utils"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type UserHandler struct {
	cfg *config.Config
	db  *gorm.DB
}

func getEmailVerificationRetentionDays(settingService *service.SettingService) int {
	retentionDays := settingService.GetInt("email_verification_retention_days", 30)
	if retentionDays < 0 {
		return 0
	}

	return retentionDays
}

func (h *UserHandler) sendEmailVerification(userID uint, email string) (string, error) {
	userService := service.GetUserService(h.db)
	verification, err := userService.CreateEmailVerification(userID, email)
	if err != nil {
		return "", err
	}

	verifyURL := strings.TrimRight(h.cfg.App.FrontendURL, "/") + "/email-verification/confirm?token=" + verification.Token
	settingService := service.GetSettingService(h.db)
	emailSettings, err := settingService.GetByCategory("email")
	if err != nil {
		return "", err
	}

	subject := "CSHub 邮箱验证"
	body := "欢迎注册 CSHub。\n\n请访问以下链接验证您的邮箱：\n" + verifyURL + "\n\n该链接 24 小时内有效。"

	if err := utils.SendEmail(emailSettings, []string{email}, subject, body); err != nil {
		if h.cfg.Server.Mode == "debug" {
			return verifyURL, nil
		}

		return "", err
	}

	return "", nil
}

func (h *UserHandler) buildProfileResponse(user *model.User) gin.H {
	resp := gin.H{
		"id":             user.ID,
		"username":       user.Username,
		"email":          user.Email,
		"nickname":       user.Nickname,
		"avatar":         user.Avatar,
		"role":           user.Role,
		"email_verified": user.EmailVerified,
	}

	pendingVerification, err := service.GetUserService(h.db).GetPendingEmailVerification(user.ID)
	if err == nil && pendingVerification != nil && pendingVerification.Email != "" && pendingVerification.Email != user.Email {
		resp["pending_email"] = pendingVerification.Email
	}

	return resp
}

func getRegistrationRole(settingService *service.SettingService) string {
	role, err := settingService.Get("default_user_role")
	if err != nil {
		return "user"
	}

	if role != "user" {
		return "user"
	}

	return role
}

func getPasswordMinLength(settingService *service.SettingService) int {
	minLength := settingService.GetInt("password_min_length", 6)
	if minLength < 6 {
		return 6
	}

	return minLength
}

func NewUserHandler(cfg *config.Config, db *gorm.DB) *UserHandler {
	return &UserHandler{cfg: cfg, db: db}
}

func (h *UserHandler) Register(c *gin.Context) {
	var req struct {
		Username string `json:"username" binding:"required,min=3,max=50"`
		Email    string `json:"email" binding:"required,email"`
		Password string `json:"password" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	settingService := service.GetSettingService(h.db)
	if !settingService.GetBool("registration_enabled", true) {
		c.JSON(http.StatusForbidden, gin.H{"error": "当前站点已关闭注册"})
		return
	}
	emailVerificationRequired := settingService.GetBool("email_verification_required", false)

	passwordMinLength := getPasswordMinLength(settingService)
	if len(req.Password) < passwordMinLength {
		c.JSON(http.StatusBadRequest, gin.H{"error": "密码长度不能少于 " + strconv.Itoa(passwordMinLength) + " 位"})
		return
	}

	userService := service.GetUserService(h.db)

	user, err := userService.Register(req.Username, req.Email, req.Password, getRegistrationRole(settingService), !emailVerificationRequired)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if emailVerificationRequired {
		verifyURL, err := h.sendEmailVerification(user.ID, user.Email)
		if err != nil {
			c.JSON(http.StatusCreated, gin.H{
				"message":                     "注册成功，但验证邮件发送失败，请稍后重试",
				"email_verification_required": true,
				"email":                       user.Email,
			})
			return
		}

		resp := gin.H{
			"message":                     "注册成功，请查收验证邮件后登录",
			"email_verification_required": true,
			"email":                       user.Email,
		}
		if verifyURL != "" {
			resp["message"] = "验证链接已生成（开发模式未发送邮件）"
			resp["verify_url"] = verifyURL
		}

		c.JSON(http.StatusCreated, resp)
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "注册成功", "user": user})
}

func (h *UserHandler) Login(c *gin.Context) {
	var req struct {
		UsernameOrEmail    string `json:"usernameOrEmail" binding:"-"`
		UsernameOrEmailAlt string `json:"username_or_email" binding:"-"`
		Password           string `json:"password" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	usernameOrEmail := req.UsernameOrEmail
	if usernameOrEmail == "" {
		usernameOrEmail = req.UsernameOrEmailAlt
	}
	if usernameOrEmail == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请输入用户名或邮箱"})
		return
	}

	userService := service.GetUserService(h.db)

	user, err := userService.Login(usernameOrEmail, req.Password)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}

	settingService := service.GetSettingService(h.db)
	if settingService.GetBool("email_verification_required", false) && !user.EmailVerified {
		c.JSON(http.StatusForbidden, gin.H{
			"error":                       "请先验证邮箱后再登录",
			"email_verification_required": true,
			"email":                       user.Email,
		})
		return
	}

	token, err := utils.GenerateToken(user.ID, user.Username, user.Role, h.cfg.JWT.Secret, h.cfg.JWT.ExpireHour)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "生成令牌失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "登录成功",
		"token":   token,
		"user": gin.H{
			"id":             user.ID,
			"username":       user.Username,
			"email":          user.Email,
			"nickname":       user.Nickname,
			"avatar":         user.Avatar,
			"role":           user.Role,
			"email_verified": user.EmailVerified,
		},
	})
}

func (h *UserHandler) GetProfile(c *gin.Context) {
	userID, _ := c.Get("user_id")

	userService := service.GetUserService(h.db)

	user, err := userService.GetUserByID(userID.(uint))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "用户不存在"})
		return
	}

	c.JSON(http.StatusOK, h.buildProfileResponse(user))
}

func (h *UserHandler) UpdateProfile(c *gin.Context) {
	userID, _ := c.Get("user_id")

	var req struct {
		Nickname string `json:"nickname"`
		Avatar   string `json:"avatar"`
		Email    string `json:"email" binding:"omitempty,email"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userService := service.GetUserService(h.db)

	user, err := userService.GetUserByID(userID.(uint))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "用户不存在"})
		return
	}

	if req.Nickname != "" {
		user.Nickname = req.Nickname
	}
	if req.Avatar != "" {
		user.Avatar = req.Avatar
	}

	newEmail := strings.TrimSpace(req.Email)
	if newEmail != "" && newEmail != user.Email {
		existingUser, err := userService.GetUserByEmail(newEmail)
		if err == nil && existingUser.ID != user.ID {
			c.JSON(http.StatusBadRequest, gin.H{"error": "邮箱已被使用"})
			return
		}
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "检查邮箱失败"})
			return
		}

		settingService := service.GetSettingService(h.db)
		if settingService.GetBool("email_verification_required", false) {
			if err := userService.UpdateUser(user); err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "更新失败"})
				return
			}

			verifyURL, err := h.sendEmailVerification(user.ID, newEmail)
			resp := gin.H{
				"message":                     "资料已更新，新邮箱验证通过后才会生效",
				"email_verification_required": true,
				"pending_email":               newEmail,
				"user":                        h.buildProfileResponse(user),
			}
			if err != nil {
				resp["message"] = "资料已更新，但新邮箱验证邮件发送失败，请稍后重试"
				c.JSON(http.StatusOK, resp)
				return
			}
			if verifyURL != "" {
				resp["message"] = "验证链接已生成（开发模式未发送邮件）"
				resp["verify_url"] = verifyURL
			}

			c.JSON(http.StatusOK, resp)
			return
		}

		user.Email = newEmail
	}

	if err := userService.UpdateUser(user); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "更新失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "更新成功",
		"user":    h.buildProfileResponse(user),
	})
}

func (h *UserHandler) CancelPendingEmailChange(c *gin.Context) {
	userID, _ := c.Get("user_id")

	userService := service.GetUserService(h.db)
	user, err := userService.GetUserByID(userID.(uint))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "用户不存在"})
		return
	}

	canceled, err := userService.CancelPendingEmailChange(user.ID, user.Email)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "取消待验证邮箱失败"})
		return
	}
	if !canceled {
		c.JSON(http.StatusBadRequest, gin.H{"error": "当前没有待取消的邮箱变更"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "已取消待验证邮箱变更",
		"user":    h.buildProfileResponse(user),
	})
}

func (h *UserHandler) ChangePassword(c *gin.Context) {
	userID, _ := c.Get("user_id")

	var req struct {
		OldPassword string `json:"old_password" binding:"required"`
		NewPassword string `json:"new_password" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userService := service.GetUserService(h.db)

	user, err := userService.GetUserByID(userID.(uint))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "用户不存在"})
		return
	}

	if !utils.CheckPassword(req.OldPassword, user.Password) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "原密码错误"})
		return
	}

	settingService := service.GetSettingService(h.db)
	passwordMinLength := getPasswordMinLength(settingService)
	if len(req.NewPassword) < passwordMinLength {
		c.JSON(http.StatusBadRequest, gin.H{"error": "密码长度不能少于 " + strconv.Itoa(passwordMinLength) + " 位"})
		return
	}

	hashedPassword, _ := utils.HashPassword(req.NewPassword)
	user.Password = hashedPassword

	if err := userService.UpdateUser(user); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "修改密码失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "密码修改成功"})
}

func (h *UserHandler) RequestPasswordReset(c *gin.Context) {
	var req struct {
		Email string `json:"email" binding:"required,email"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userService := service.GetUserService(h.db)

	reset, err := userService.CreatePasswordReset(req.Email)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	resetURL := strings.TrimRight(h.cfg.App.FrontendURL, "/") + "/password-reset/confirm?token=" + reset.Token
	settingService := service.GetSettingService(h.db)
	emailSettings, err := settingService.GetByCategory("email")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "读取邮件设置失败"})
		return
	}

	subject := "CSHub 密码重置"
	body := "您正在申请重置 CSHub 账户密码。\n\n请访问以下链接继续操作：\n" + resetURL + "\n\n该链接 1 小时内有效。"

	if err := utils.SendEmail(emailSettings, []string{req.Email}, subject, body); err != nil {
		if h.cfg.Server.Mode == "debug" {
			c.JSON(http.StatusOK, gin.H{
				"message":   "密码重置链接已生成（开发模式未发送邮件）",
				"reset_url": resetURL,
			})
			return
		}

		c.JSON(http.StatusInternalServerError, gin.H{"error": "发送密码重置邮件失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "密码重置邮件已发送"})
}

func (h *UserHandler) ResetPassword(c *gin.Context) {
	var req struct {
		Token       string `json:"token" binding:"required"`
		NewPassword string `json:"new_password" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userService := service.GetUserService(h.db)
	settingService := service.GetSettingService(h.db)
	passwordMinLength := getPasswordMinLength(settingService)
	if len(req.NewPassword) < passwordMinLength {
		c.JSON(http.StatusBadRequest, gin.H{"error": "密码长度不能少于 " + strconv.Itoa(passwordMinLength) + " 位"})
		return
	}

	reset, err := userService.VerifyPasswordReset(req.Token)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := userService.ResetPassword(reset.Email, req.NewPassword); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "重置密码失败"})
		return
	}

	userService.MarkTokenUsed(req.Token)

	c.JSON(http.StatusOK, gin.H{"message": "密码重置成功"})
}

func (h *UserHandler) ResendEmailVerification(c *gin.Context) {
	var req struct {
		Email string `json:"email" binding:"required,email"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	settingService := service.GetSettingService(h.db)
	if !settingService.GetBool("email_verification_required", false) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "当前站点未启用邮箱验证"})
		return
	}

	userService := service.GetUserService(h.db)
	user, err := userService.GetUserByEmail(req.Email)
	if err == nil {
		if user.EmailVerified {
			c.JSON(http.StatusOK, gin.H{"message": "邮箱已验证，无需重复发送"})
			return
		}

		verifyURL, err := h.sendEmailVerification(user.ID, user.Email)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "发送验证邮件失败"})
			return
		}

		resp := gin.H{"message": "验证邮件已发送"}
		if verifyURL != "" {
			resp["message"] = "验证链接已生成（开发模式未发送邮件）"
			resp["verify_url"] = verifyURL
		}

		c.JSON(http.StatusOK, resp)
		return
	}

	if !errors.Is(err, gorm.ErrRecordNotFound) {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "查询邮箱失败"})
		return
	}

	pendingVerification, err := userService.GetPendingEmailVerificationByEmail(req.Email)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "查询待验证邮箱失败"})
		return
	}
	if pendingVerification == nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "邮箱不存在"})
		return
	}

	verifyURL, err := h.sendEmailVerification(pendingVerification.UserID, req.Email)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "发送验证邮件失败"})
		return
	}

	resp := gin.H{"message": "验证邮件已发送"}
	if verifyURL != "" {
		resp["message"] = "验证链接已生成（开发模式未发送邮件）"
		resp["verify_url"] = verifyURL
	}

	c.JSON(http.StatusOK, resp)
}

func (h *UserHandler) ConfirmEmailVerification(c *gin.Context) {
	var req struct {
		Token string `json:"token" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userService := service.GetUserService(h.db)
	if err := userService.MarkEmailVerified(req.Token); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "邮箱验证成功"})
}

func (h *UserHandler) GetAllUsers(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "10"))
	userID, _ := strconv.ParseUint(c.DefaultQuery("user_id", "0"), 10, 32)

	userService := service.GetUserService(h.db)

	users, total, err := userService.GetAllUsers(page, pageSize, uint(userID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取用户列表失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"list":  users,
		"total": total,
		"page":  page,
		"size":  pageSize,
	})
}

func (h *UserHandler) ListEmailVerifications(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "10"))
	auditState := c.DefaultQuery("audit_state", "")
	userID, _ := strconv.ParseUint(c.DefaultQuery("user_id", "0"), 10, 32)

	settingService := service.GetSettingService(h.db)
	if _, err := service.GetUserService(h.db).
		CleanupEmailVerificationHistory(getEmailVerificationRetentionDays(settingService)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "清理邮箱验证记录失败"})
		return
	}

	records, total, err := service.GetUserService(h.db).
		GetEmailVerificationAuditRecords(page, pageSize, auditState, uint(userID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取邮箱验证记录失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"list":  records,
		"total": total,
		"page":  page,
		"size":  pageSize,
	})
}

func (h *UserHandler) AdminResendEmailVerification(c *gin.Context) {
	var req struct {
		UserID uint `json:"user_id" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	target, err := service.GetUserService(h.db).ResolveCurrentEmailVerificationTarget(req.UserID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	verifyURL, err := h.sendEmailVerification(target.UserID, target.Email)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "发送验证邮件失败"})
		return
	}

	resp := gin.H{
		"message":    "验证邮件已发送",
		"user_id":    target.UserID,
		"username":   target.Username,
		"email":      target.Email,
		"user_state": target.CurrentState,
	}
	if verifyURL != "" {
		resp["message"] = "验证链接已生成（开发模式未发送邮件）"
		resp["verify_url"] = verifyURL
	}

	c.JSON(http.StatusOK, resp)
}

func (h *UserHandler) AdminInvalidatePendingEmailChange(c *gin.Context) {
	var req struct {
		UserID uint `json:"user_id" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	target, err := service.GetUserService(h.db).InvalidatePendingEmailChange(req.UserID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":    "待验证邮箱变更已作废",
		"user_id":    target.UserID,
		"username":   target.Username,
		"email":      target.Email,
		"user_state": target.CurrentState,
	})
}

func (h *UserHandler) CleanupEmailVerifications(c *gin.Context) {
	settingService := service.GetSettingService(h.db)
	deleted, err := service.GetUserService(h.db).
		CleanupEmailVerificationHistory(getEmailVerificationRetentionDays(settingService))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "清理邮箱验证记录失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":       "邮箱验证记录清理完成",
		"deleted_count": deleted,
	})
}

func (h *UserHandler) DeleteUser(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的用户ID"})
		return
	}

	userService := service.GetUserService(h.db)

	if err := userService.DeleteUser(uint(id)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "删除用户失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "用户删除成功"})
}

var _ = model.User{}
