package service

import (
	"cshub/internal/model"
	"cshub/internal/utils"
	"errors"
	"strings"
	"time"

	"gorm.io/gorm"
)

type UserService struct {
	db *gorm.DB
}

type EmailVerificationAuditRecord struct {
	ID               uint      `json:"id"`
	UserID           uint      `json:"user_id"`
	Username         string    `json:"username"`
	EmailMasked      string    `json:"email_masked"`
	AuditState       string    `json:"audit_state"`
	CurrentUserState string    `json:"current_user_state"`
	CreatedAt        time.Time `json:"created_at"`
	ExpiresAt        time.Time `json:"expires_at"`
}

type EmailVerificationTarget struct {
	UserID       uint
	Username     string
	Email        string
	CurrentState string
}

func NewUserService(db *gorm.DB) *UserService {
	return &UserService{db: db}
}

func (s *UserService) Register(username, email, password, role string, emailVerified bool) (*model.User, error) {
	var existingUser model.User
	if err := s.db.Where("username = ?", username).First(&existingUser).Error; err == nil {
		return nil, errors.New("username already exists")
	}
	if err := s.db.Where("email = ?", email).First(&existingUser).Error; err == nil {
		return nil, errors.New("email already exists")
	}

	hashedPassword, err := utils.HashPassword(password)
	if err != nil {
		return nil, err
	}

	user := &model.User{
		Username:      username,
		Email:         email,
		Password:      hashedPassword,
		Nickname:      username,
		Role:          role,
		Status:        1,
		EmailVerified: emailVerified,
	}

	if err := s.db.Create(user).Error; err != nil {
		return nil, err
	}

	return user, nil
}

func (s *UserService) Login(usernameOrEmail, password string) (*model.User, error) {
	var user model.User
	err := s.db.Where("username = ? OR email = ?", usernameOrEmail, usernameOrEmail).First(&user).Error
	if err != nil {
		return nil, errors.New("invalid credentials")
	}

	if !utils.CheckPassword(password, user.Password) {
		return nil, errors.New("invalid credentials")
	}

	if user.Status != 1 {
		return nil, errors.New("account is disabled")
	}

	return &user, nil
}

func (s *UserService) GetUserByID(id uint) (*model.User, error) {
	var user model.User
	if err := s.db.First(&user, id).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

func (s *UserService) GetUserByEmail(email string) (*model.User, error) {
	var user model.User
	if err := s.db.Where("email = ?", email).First(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

func (s *UserService) UpdateUser(user *model.User) error {
	return s.db.Save(user).Error
}

func (s *UserService) CancelPendingEmailChange(userID uint, currentEmail string) (bool, error) {
	result := s.db.Model(&model.EmailVerification{}).
		Where("user_id = ? AND used = 0 AND email <> ?", userID, currentEmail).
		Update("used", 1)
	if result.Error != nil {
		return false, result.Error
	}

	return result.RowsAffected > 0, nil
}

func (s *UserService) CreatePasswordReset(email string) (*model.PasswordReset, error) {
	var user model.User
	if err := s.db.Where("email = ?", email).First(&user).Error; err != nil {
		return nil, errors.New("email not found")
	}

	token := utils.GenerateRandomString(32)
	reset := &model.PasswordReset{
		Email:     email,
		Token:     token,
		ExpiresAt: time.Now().Add(time.Hour),
		Used:      0,
	}

	if err := s.db.Create(reset).Error; err != nil {
		return nil, err
	}

	return reset, nil
}

func (s *UserService) CreateEmailVerification(userID uint, email string) (*model.EmailVerification, error) {
	if err := s.db.Model(&model.EmailVerification{}).
		Where("user_id = ? AND used = 0", userID).
		Update("used", 1).Error; err != nil {
		return nil, err
	}

	verification := &model.EmailVerification{
		UserID:    userID,
		Email:     email,
		Token:     utils.GenerateRandomString(32),
		ExpiresAt: time.Now().Add(24 * time.Hour),
		Used:      0,
	}

	if err := s.db.Create(verification).Error; err != nil {
		return nil, err
	}

	return verification, nil
}

func (s *UserService) GetPendingEmailVerification(userID uint) (*model.EmailVerification, error) {
	var verification model.EmailVerification
	if err := s.db.Where("user_id = ? AND used = 0", userID).
		Order("created_at DESC").
		First(&verification).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}

		return nil, err
	}

	return &verification, nil
}

func (s *UserService) GetPendingEmailVerificationByEmail(email string) (*model.EmailVerification, error) {
	var verification model.EmailVerification
	if err := s.db.Where("email = ? AND used = 0", email).
		Order("created_at DESC").
		First(&verification).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}

		return nil, err
	}

	return &verification, nil
}

func (s *UserService) VerifyPasswordReset(token string) (*model.PasswordReset, error) {
	var reset model.PasswordReset
	if err := s.db.Where("token = ? AND used = 0 AND expires_at > ?", token, time.Now()).First(&reset).Error; err != nil {
		return nil, errors.New("invalid or expired token")
	}
	return &reset, nil
}

func (s *UserService) VerifyEmailToken(token string) (*model.EmailVerification, error) {
	var verification model.EmailVerification
	if err := s.db.Where("token = ? AND used = 0 AND expires_at > ?", token, time.Now()).First(&verification).Error; err != nil {
		return nil, errors.New("invalid or expired token")
	}

	return &verification, nil
}

func (s *UserService) ResetPassword(email, newPassword string) error {
	var user model.User
	if err := s.db.Where("email = ?", email).First(&user).Error; err != nil {
		return err
	}

	hashedPassword, err := utils.HashPassword(newPassword)
	if err != nil {
		return err
	}

	user.Password = hashedPassword
	return s.db.Save(&user).Error
}

func (s *UserService) MarkTokenUsed(token string) error {
	return s.db.Model(&model.PasswordReset{}).Where("token = ?", token).Update("used", 1).Error
}

func (s *UserService) MarkEmailVerified(token string) error {
	return s.db.Transaction(func(tx *gorm.DB) error {
		var verification model.EmailVerification
		if err := tx.Where("token = ? AND used = 0 AND expires_at > ?", token, time.Now()).First(&verification).Error; err != nil {
			return errors.New("invalid or expired token")
		}

		if err := tx.Model(&model.User{}).
			Where("id = ?", verification.UserID).
			Updates(map[string]interface{}{
				"email_verified": true,
				"email":          verification.Email,
			}).Error; err != nil {
			return err
		}

		if err := tx.Model(&model.EmailVerification{}).
			Where("user_id = ?", verification.UserID).
			Update("used", 1).Error; err != nil {
			return err
		}

		return nil
	})
}

func (s *UserService) GetAllUsers(page, pageSize int, userID uint) ([]model.User, int64, error) {
	var users []model.User
	var total int64

	query := s.db.Model(&model.User{})
	if userID > 0 {
		query = query.Where("id = ?", userID)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	if err := query.Order("created_at DESC").Offset(offset).Limit(pageSize).Find(&users).Error; err != nil {
		return nil, 0, err
	}

	return users, total, nil
}

func (s *UserService) GetEmailVerificationAuditRecords(
	page,
	pageSize int,
	auditState string,
	userID uint,
) ([]EmailVerificationAuditRecord, int64, error) {
	var (
		records []model.EmailVerification
		total   int64
	)

	now := time.Now()
	query := applyEmailVerificationAuditFilters(s.db.Model(&model.EmailVerification{}), auditState, userID, now)
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	if err := applyEmailVerificationAuditFilters(s.db.Model(&model.EmailVerification{}), auditState, userID, now).
		Order("created_at DESC").
		Offset(offset).
		Limit(pageSize).
		Find(&records).Error; err != nil {
		return nil, 0, err
	}

	result := make([]EmailVerificationAuditRecord, 0, len(records))
	for _, record := range records {
		item, err := s.buildEmailVerificationAuditRecord(record, now)
		if err != nil {
			return nil, 0, err
		}
		result = append(result, item)
	}

	return result, total, nil
}

func (s *UserService) ResolveCurrentEmailVerificationTarget(userID uint) (*EmailVerificationTarget, error) {
	var user model.User
	if err := s.db.First(&user, userID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("用户不存在")
		}
		return nil, err
	}

	currentEmail := strings.TrimSpace(user.Email)
	if !user.EmailVerified {
		if currentEmail == "" {
			return nil, errors.New("当前没有可重发的邮箱验证")
		}

		return &EmailVerificationTarget{
			UserID:       user.ID,
			Username:     strings.TrimSpace(user.Username),
			Email:        currentEmail,
			CurrentState: "unverified",
		}, nil
	}

	pendingVerification, err := s.GetPendingEmailVerification(user.ID)
	if err != nil {
		return nil, err
	}
	if pendingVerification == nil {
		return nil, errors.New("当前没有待处理的邮箱验证")
	}

	pendingEmail := strings.TrimSpace(pendingVerification.Email)
	if pendingEmail == "" || pendingEmail == currentEmail {
		return nil, errors.New("当前没有待处理的邮箱验证")
	}

	return &EmailVerificationTarget{
		UserID:       user.ID,
		Username:     strings.TrimSpace(user.Username),
		Email:        pendingEmail,
		CurrentState: "pending",
	}, nil
}

func (s *UserService) CleanupEmailVerificationHistory(retentionDays int) (int64, error) {
	if retentionDays <= 0 {
		return 0, nil
	}

	now := time.Now()
	cutoff := now.AddDate(0, 0, -retentionDays)

	result := s.db.Unscoped().Where(
		"(used = 1 AND updated_at < ?) OR (used = 0 AND expires_at < ?)",
		cutoff,
		cutoff,
	).Delete(&model.EmailVerification{})

	return result.RowsAffected, result.Error
}

func (s *UserService) InvalidatePendingEmailChange(userID uint) (*EmailVerificationTarget, error) {
	target, err := s.ResolveCurrentEmailVerificationTarget(userID)
	if err != nil {
		return nil, err
	}
	if target.CurrentState != "pending" {
		return nil, errors.New("当前没有可作废的待验证邮箱变更")
	}

	result := &EmailVerificationTarget{}
	err = s.db.Transaction(func(tx *gorm.DB) error {
		var user model.User
		if err := tx.First(&user, userID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return errors.New("用户不存在")
			}
			return err
		}

		if !user.EmailVerified {
			return errors.New("首次注册邮箱验证不能作废，请改为重发验证")
		}

		currentEmail := strings.TrimSpace(user.Email)
		if err := tx.Model(&model.EmailVerification{}).
			Where("user_id = ? AND used = 0 AND email <> ?", userID, currentEmail).
			Update("used", 1).Error; err != nil {
			return err
		}

		*result = *target
		return nil
	})
	if err != nil {
		return nil, err
	}

	return result, nil
}

func (s *UserService) DeleteUser(id uint) error {
	return s.db.Delete(&model.User{}, id).Error
}

func applyEmailVerificationAuditFilters(
	query *gorm.DB,
	auditState string,
	userID uint,
	now time.Time,
) *gorm.DB {
	if userID > 0 {
		query = query.Where("user_id = ?", userID)
	}

	switch strings.TrimSpace(auditState) {
	case "used":
		query = query.Where("used = 1")
	case "pending":
		query = query.Where("used = 0 AND expires_at > ?", now)
	case "expired":
		query = query.Where("used = 0 AND expires_at <= ?", now)
	}

	return query
}

func (s *UserService) buildEmailVerificationAuditRecord(
	record model.EmailVerification,
	now time.Time,
) (EmailVerificationAuditRecord, error) {
	item := EmailVerificationAuditRecord{
		ID:          record.ID,
		UserID:      record.UserID,
		EmailMasked: maskEmail(record.Email),
		AuditState:  resolveEmailVerificationAuditState(record, now),
		CreatedAt:   record.CreatedAt,
		ExpiresAt:   record.ExpiresAt,
	}

	var user model.User
	if err := s.db.First(&user, record.UserID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			item.CurrentUserState = "deleted"
			return item, nil
		}
		return item, err
	}

	item.Username = strings.TrimSpace(user.Username)

	pendingVerification, err := s.GetPendingEmailVerification(record.UserID)
	if err != nil {
		return item, err
	}

	item.CurrentUserState = resolveEmailVerificationCurrentUserState(&user, record, pendingVerification)
	return item, nil
}

func resolveEmailVerificationAuditState(record model.EmailVerification, now time.Time) string {
	if record.Used == 1 {
		return "used"
	}
	if !record.ExpiresAt.After(now) {
		return "expired"
	}

	return "pending"
}

func resolveEmailVerificationCurrentUserState(
	user *model.User,
	record model.EmailVerification,
	pendingVerification *model.EmailVerification,
) string {
	recordEmail := strings.TrimSpace(record.Email)
	currentEmail := strings.TrimSpace(user.Email)

	if currentEmail == recordEmail && user.EmailVerified {
		return "verified"
	}
	if currentEmail == recordEmail && !user.EmailVerified {
		return "unverified"
	}

	pendingEmail := ""
	if pendingVerification != nil {
		pendingEmail = strings.TrimSpace(pendingVerification.Email)
	}
	if pendingEmail != "" && pendingEmail != currentEmail {
		if pendingEmail == recordEmail {
			return "pending"
		}
		return "superseded"
	}

	return "inactive"
}

func (s *UserService) InitAdmin(username, email, password string) error {
	var count int64
	s.db.Model(&model.User{}).Where("role = ?", "admin").Count(&count)
	if count > 0 {
		return nil
	}

	hashedPassword, _ := utils.HashPassword(password)
	admin := &model.User{
		Username:      username,
		Email:         email,
		Password:      hashedPassword,
		Nickname:      "Administrator",
		Role:          "admin",
		Status:        1,
		EmailVerified: true,
	}

	return s.db.Create(admin).Error
}

var userService *UserService

func GetUserService(db *gorm.DB) *UserService {
	if userService == nil {
		userService = NewUserService(db)
	}
	return userService
}
