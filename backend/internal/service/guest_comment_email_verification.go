package service

import (
	"cshub/internal/model"
	"cshub/internal/utils"
	"errors"
	"strings"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const (
	GuestCommentTypeComment   = "comment"
	GuestCommentTypeHighlight = "highlight_comment"
)

var ErrGuestCommentEmailVerificationInvalid = errors.New("验证链接无效或已过期")
var ErrGuestCommentEmailVerificationNotRequired = errors.New("该评论没有待验证邮箱")
var ErrGuestCommentEmailAlreadyVerified = errors.New("该评论邮箱已验证")

type GuestCommentEmailVerificationService struct {
	db *gorm.DB
}

type GuestCommentEmailVerificationResult struct {
	ArticleSlug string
	CommentType string
	CommentID   uint
}

type GuestCommentEmailVerificationTarget struct {
	ArticleSlug string
	CommentType string
	CommentID   uint
	Email       string
	Verified    bool
}

type GuestCommentEmailVerificationAuditRecord struct {
	ID                 uint      `json:"id"`
	CommentType        string    `json:"comment_type"`
	CommentID          uint      `json:"comment_id"`
	EmailMasked        string    `json:"email_masked"`
	AuditState         string    `json:"audit_state"`
	CurrentTargetState string    `json:"current_target_state"`
	ArticleTitle       string    `json:"article_title,omitempty"`
	ArticleSlug        string    `json:"article_slug,omitempty"`
	GuestName          string    `json:"guest_name,omitempty"`
	CommentPreview     string    `json:"comment_preview,omitempty"`
	ContextText        string    `json:"context_text,omitempty"`
	CreatedAt          time.Time `json:"created_at"`
	ExpiresAt          time.Time `json:"expires_at"`
}

func NewGuestCommentEmailVerificationService(db *gorm.DB) *GuestCommentEmailVerificationService {
	return &GuestCommentEmailVerificationService{db: db}
}

func (s *GuestCommentEmailVerificationService) Create(commentType string, commentID uint, email string) (*model.GuestCommentEmailVerification, error) {
	if err := s.db.Model(&model.GuestCommentEmailVerification{}).
		Where("comment_type = ? AND comment_id = ? AND used = 0", commentType, commentID).
		Update("used", 1).Error; err != nil {
		return nil, err
	}

	record := &model.GuestCommentEmailVerification{
		CommentType: commentType,
		CommentID:   commentID,
		Email:       email,
		Token:       utils.GenerateRandomString(32),
		ExpiresAt:   time.Now().Add(24 * time.Hour),
		Used:        0,
	}
	if err := s.db.Create(record).Error; err != nil {
		return nil, err
	}

	return record, nil
}

func (s *GuestCommentEmailVerificationService) CleanupHistory(retentionDays int) (int64, error) {
	if retentionDays <= 0 {
		return 0, nil
	}

	now := time.Now()
	cutoff := now.AddDate(0, 0, -retentionDays)

	result := s.db.Where(
		"(used = 1 AND updated_at < ?) OR (used = 0 AND expires_at < ?)",
		cutoff,
		cutoff,
	).Delete(&model.GuestCommentEmailVerification{})

	return result.RowsAffected, result.Error
}

func (s *GuestCommentEmailVerificationService) GetAuditRecords(page, pageSize int, commentType, auditState string) ([]GuestCommentEmailVerificationAuditRecord, int64, error) {
	var (
		records []model.GuestCommentEmailVerification
		total   int64
	)

	now := time.Now()
	query := applyGuestCommentEmailVerificationAuditFilters(s.db.Model(&model.GuestCommentEmailVerification{}), commentType, auditState, now)
	query.Count(&total)

	offset := (page - 1) * pageSize
	if err := applyGuestCommentEmailVerificationAuditFilters(s.db, commentType, auditState, now).
		Order("created_at DESC").
		Offset(offset).
		Limit(pageSize).
		Find(&records).Error; err != nil {
		return nil, 0, err
	}

	result := make([]GuestCommentEmailVerificationAuditRecord, 0, len(records))
	for _, record := range records {
		item, err := s.buildAuditRecord(record, now)
		if err != nil {
			return nil, 0, err
		}
		result = append(result, item)
	}

	return result, total, nil
}

func (s *GuestCommentEmailVerificationService) DeleteByTarget(commentType string, commentID uint) error {
	return s.db.Where("comment_type = ? AND comment_id = ?", commentType, commentID).
		Delete(&model.GuestCommentEmailVerification{}).Error
}

func (s *GuestCommentEmailVerificationService) ResolveTargetByID(commentType string, commentID uint) (*GuestCommentEmailVerificationTarget, error) {
	return s.resolveTargetWithDB(s.db, commentType, commentID)
}

func (s *GuestCommentEmailVerificationService) ResolveTargetByToken(token string) (*GuestCommentEmailVerificationTarget, error) {
	var verification model.GuestCommentEmailVerification
	if err := s.db.Where("token = ?", strings.TrimSpace(token)).First(&verification).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrGuestCommentEmailVerificationInvalid
		}
		return nil, err
	}

	return s.ResolveTarget(verification.CommentType, verification.CommentID, verification.Email)
}

func (s *GuestCommentEmailVerificationService) ResolveTarget(commentType string, commentID uint, email string) (*GuestCommentEmailVerificationTarget, error) {
	target, err := s.resolveTargetWithDB(s.db, commentType, commentID)
	if err != nil {
		return nil, err
	}
	if !strings.EqualFold(strings.TrimSpace(target.Email), strings.TrimSpace(email)) {
		return nil, ErrGuestCommentEmailVerificationInvalid
	}

	return target, nil
}

func (s *GuestCommentEmailVerificationService) resolveTargetWithDB(db *gorm.DB, commentType string, commentID uint) (*GuestCommentEmailVerificationTarget, error) {
	switch commentType {
	case GuestCommentTypeComment:
		var comment model.Comment
		if err := db.Preload("Article").First(&comment, commentID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, ErrGuestCommentEmailVerificationInvalid
			}
			return nil, err
		}

		email := strings.TrimSpace(comment.GuestEmail)
		if email == "" {
			return nil, ErrGuestCommentEmailVerificationNotRequired
		}

		return &GuestCommentEmailVerificationTarget{
			ArticleSlug: comment.Article.Slug,
			CommentType: GuestCommentTypeComment,
			CommentID:   comment.ID,
			Email:       email,
			Verified:    comment.GuestEmailVerified,
		}, nil
	case GuestCommentTypeHighlight:
		var comment model.HighlightComment
		if err := db.Preload("Article").First(&comment, commentID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, ErrGuestCommentEmailVerificationInvalid
			}
			return nil, err
		}

		email := strings.TrimSpace(comment.GuestEmail)
		if email == "" {
			return nil, ErrGuestCommentEmailVerificationNotRequired
		}

		return &GuestCommentEmailVerificationTarget{
			ArticleSlug: comment.Article.Slug,
			CommentType: GuestCommentTypeHighlight,
			CommentID:   comment.ID,
			Email:       email,
			Verified:    comment.GuestEmailVerified,
		}, nil
	default:
		return nil, ErrGuestCommentEmailVerificationInvalid
	}
}

func (s *GuestCommentEmailVerificationService) Invalidate(commentType string, commentID uint) (*GuestCommentEmailVerificationTarget, error) {
	result := &GuestCommentEmailVerificationTarget{}

	err := s.db.Transaction(func(tx *gorm.DB) error {
		target, err := s.resolveTargetWithDB(tx, commentType, commentID)
		if err != nil {
			return err
		}
		if target.Verified {
			return ErrGuestCommentEmailAlreadyVerified
		}

		if err := tx.Model(&model.GuestCommentEmailVerification{}).
			Where("comment_type = ? AND comment_id = ?", commentType, commentID).
			Update("used", 1).Error; err != nil {
			return err
		}

		switch commentType {
		case GuestCommentTypeComment:
			var comment model.Comment
			if err := tx.First(&comment, commentID).Error; err != nil {
				if errors.Is(err, gorm.ErrRecordNotFound) {
					return ErrGuestCommentEmailVerificationInvalid
				}
				return err
			}

			updates := map[string]interface{}{
				"guest_email":          "",
				"guest_email_verified": false,
			}
			if comment.Status == 1 {
				updates["status"] = 0
				updates["review_state"] = "hidden"
				if strings.TrimSpace(comment.ReviewReason) == "" {
					updates["review_reason"] = "管理员已作废游客邮箱验证"
				}
			}
			if err := tx.Model(&comment).Updates(updates).Error; err != nil {
				return err
			}
		case GuestCommentTypeHighlight:
			var comment model.HighlightComment
			if err := tx.First(&comment, commentID).Error; err != nil {
				if errors.Is(err, gorm.ErrRecordNotFound) {
					return ErrGuestCommentEmailVerificationInvalid
				}
				return err
			}

			updates := map[string]interface{}{
				"guest_email":          "",
				"guest_email_verified": false,
			}
			if comment.Status == 1 {
				updates["status"] = 0
				updates["review_state"] = "hidden"
				if strings.TrimSpace(comment.ReviewReason) == "" {
					updates["review_reason"] = "管理员已作废游客邮箱验证"
				}
			}
			if err := tx.Model(&comment).Updates(updates).Error; err != nil {
				return err
			}
		default:
			return ErrGuestCommentEmailVerificationInvalid
		}

		*result = *target
		return nil
	})
	if err != nil {
		return nil, err
	}

	return result, nil
}

func applyGuestCommentEmailVerificationAuditFilters(
	query *gorm.DB,
	commentType,
	auditState string,
	now time.Time,
) *gorm.DB {
	switch strings.TrimSpace(commentType) {
	case GuestCommentTypeComment, GuestCommentTypeHighlight:
		query = query.Where("comment_type = ?", strings.TrimSpace(commentType))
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

func (s *GuestCommentEmailVerificationService) buildAuditRecord(
	record model.GuestCommentEmailVerification,
	now time.Time,
) (GuestCommentEmailVerificationAuditRecord, error) {
	item := GuestCommentEmailVerificationAuditRecord{
		ID:          record.ID,
		CommentType: record.CommentType,
		CommentID:   record.CommentID,
		EmailMasked: maskEmail(record.Email),
		AuditState:  resolveGuestCommentEmailAuditState(record, now),
		CreatedAt:   record.CreatedAt,
		ExpiresAt:   record.ExpiresAt,
	}

	switch record.CommentType {
	case GuestCommentTypeComment:
		var comment model.Comment
		if err := s.db.Preload("Article").First(&comment, record.CommentID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				item.CurrentTargetState = "deleted"
				return item, nil
			}
			return item, err
		}

		item.ArticleTitle = comment.Article.Title
		item.ArticleSlug = comment.Article.Slug
		item.GuestName = strings.TrimSpace(comment.GuestName)
		item.CommentPreview = strings.TrimSpace(comment.Content)
		item.CurrentTargetState = resolveGuestCommentCurrentTargetState(strings.TrimSpace(comment.GuestEmail), comment.GuestEmailVerified)
		return item, nil
	case GuestCommentTypeHighlight:
		var comment model.HighlightComment
		if err := s.db.Preload("Article").First(&comment, record.CommentID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				item.CurrentTargetState = "deleted"
				return item, nil
			}
			return item, err
		}

		item.ArticleTitle = comment.Article.Title
		item.ArticleSlug = comment.Article.Slug
		item.GuestName = strings.TrimSpace(comment.GuestName)
		item.CommentPreview = strings.TrimSpace(comment.Content)
		item.ContextText = strings.TrimSpace(comment.SelectedText)
		item.CurrentTargetState = resolveGuestCommentCurrentTargetState(strings.TrimSpace(comment.GuestEmail), comment.GuestEmailVerified)
		return item, nil
	default:
		item.CurrentTargetState = "deleted"
		return item, nil
	}
}

func resolveGuestCommentEmailAuditState(record model.GuestCommentEmailVerification, now time.Time) string {
	if record.Used == 1 {
		return "used"
	}
	if !record.ExpiresAt.After(now) {
		return "expired"
	}

	return "pending"
}

func resolveGuestCommentCurrentTargetState(email string, verified bool) string {
	if strings.TrimSpace(email) == "" {
		return "invalidated"
	}
	if verified {
		return "verified"
	}

	return "pending"
}

func maskEmail(email string) string {
	email = strings.TrimSpace(email)
	parts := strings.Split(email, "@")
	if len(parts) != 2 {
		return email
	}

	local := parts[0]
	domain := parts[1]
	if len(local) <= 2 {
		return local[:1] + "***@" + domain
	}

	return local[:1] + strings.Repeat("*", len(local)-2) + local[len(local)-1:] + "@" + domain
}

func (s *GuestCommentEmailVerificationService) Confirm(token string) (*GuestCommentEmailVerificationResult, error) {
	result := &GuestCommentEmailVerificationResult{}

	err := s.db.Transaction(func(tx *gorm.DB) error {
		var verification model.GuestCommentEmailVerification
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("token = ? AND used = 0 AND expires_at > ?", token, time.Now()).
			First(&verification).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrGuestCommentEmailVerificationInvalid
			}
			return err
		}

		switch verification.CommentType {
		case GuestCommentTypeComment:
			var comment model.Comment
			if err := tx.Preload("Article").First(&comment, verification.CommentID).Error; err != nil {
				return ErrGuestCommentEmailVerificationInvalid
			}
			if err := tx.Model(&comment).Updates(map[string]interface{}{
				"guest_email_verified": true,
			}).Error; err != nil {
				return err
			}
			result.ArticleSlug = comment.Article.Slug
		case GuestCommentTypeHighlight:
			var comment model.HighlightComment
			if err := tx.Preload("Article").First(&comment, verification.CommentID).Error; err != nil {
				return ErrGuestCommentEmailVerificationInvalid
			}
			if err := tx.Model(&comment).Updates(map[string]interface{}{
				"guest_email_verified": true,
			}).Error; err != nil {
				return err
			}
			result.ArticleSlug = comment.Article.Slug
		default:
			return ErrGuestCommentEmailVerificationInvalid
		}

		if err := tx.Model(&model.GuestCommentEmailVerification{}).
			Where("comment_type = ? AND comment_id = ?", verification.CommentType, verification.CommentID).
			Update("used", 1).Error; err != nil {
			return err
		}

		result.CommentType = verification.CommentType
		result.CommentID = verification.CommentID
		return nil
	})
	if err != nil {
		return nil, err
	}

	return result, nil
}

var guestCommentEmailVerificationService *GuestCommentEmailVerificationService

func GetGuestCommentEmailVerificationService(db *gorm.DB) *GuestCommentEmailVerificationService {
	if guestCommentEmailVerificationService == nil {
		guestCommentEmailVerificationService = NewGuestCommentEmailVerificationService(db)
	}
	return guestCommentEmailVerificationService
}
