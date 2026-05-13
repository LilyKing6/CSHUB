package service

import (
	"cshub/internal/model"
	"fmt"
	"strconv"
	"strings"

	"gorm.io/gorm"
)

const (
	AdminCommentAuthorFilterAll           = "all"
	AdminCommentAuthorFilterRegistered    = "registered"
	AdminCommentAuthorFilterGuestAll      = "guest_all"
	AdminCommentAuthorFilterGuestPending  = "guest_pending"
	AdminCommentAuthorFilterGuestVerified = "guest_verified"
)

type CommentService struct {
	db *gorm.DB
}

func NewCommentService(db *gorm.DB) *CommentService {
	return &CommentService{db: db}
}

func (s *CommentService) Create(comment *model.Comment) error {
	return s.db.Create(comment).Error
}

func (s *CommentService) GetByID(id uint) (*model.Comment, error) {
	var comment model.Comment
	err := s.db.Preload("User").First(&comment, id).Error
	if err != nil {
		return nil, err
	}
	return &comment, nil
}

func (s *CommentService) GetByArticleID(articleID uint) ([]model.Comment, error) {
	var comments []model.Comment
	err := s.db.Preload("User").
		Where("article_id = ? AND parent_id = 0 AND status = 1 AND (user_id IS NOT NULL OR IFNULL(guest_email, '') = '' OR guest_email_verified = 1)", articleID).
		Order("created_at DESC").
		Find(&comments).Error
	if err != nil {
		return nil, err
	}

	for i := range comments {
		var replies []model.Comment
		s.db.Preload("User").
			Where("parent_id = ? AND status = 1 AND (user_id IS NOT NULL OR IFNULL(guest_email, '') = '' OR guest_email_verified = 1)", comments[i].ID).
			Order("created_at ASC").
			Find(&replies)
		comments[i].Replies = replies
	}

	return comments, nil
}

func (s *CommentService) GetByArticleIDForAdmin(articleID uint) ([]model.Comment, error) {
	var comments []model.Comment
	err := s.db.Preload("User").Where("article_id = ? AND parent_id = 0", articleID).Order("created_at DESC").Find(&comments).Error
	if err != nil {
		return nil, err
	}

	for i := range comments {
		var replies []model.Comment
		s.db.Preload("User").Where("parent_id = ?", comments[i].ID).Order("created_at ASC").Find(&replies)
		comments[i].Replies = replies
	}
	hydrateAdminCommentMetadata(comments)

	return comments, nil
}

func (s *CommentService) Update(comment *model.Comment) error {
	return s.db.Save(comment).Error
}

func (s *CommentService) Delete(id uint) error {
	return s.db.Delete(&model.Comment{}, id).Error
}

func applyAdminCommentAuthorFilter(query *gorm.DB, filter string) *gorm.DB {
	switch strings.TrimSpace(filter) {
	case AdminCommentAuthorFilterRegistered:
		return query.Where("user_id IS NOT NULL")
	case AdminCommentAuthorFilterGuestAll:
		return query.Where("user_id IS NULL")
	case AdminCommentAuthorFilterGuestPending:
		return query.Where("user_id IS NULL AND IFNULL(guest_email, '') <> '' AND guest_email_verified = 0")
	case AdminCommentAuthorFilterGuestVerified:
		return query.Where("user_id IS NULL AND IFNULL(guest_email, '') <> '' AND guest_email_verified = 1")
	default:
		return query
	}
}

func applyAdminCommentScopeFilter(query *gorm.DB, tableName, articleSlug string, commentID uint) *gorm.DB {
	if trimmedSlug := strings.TrimSpace(articleSlug); trimmedSlug != "" {
		query = query.Joins("JOIN articles ON articles.id = "+tableName+".article_id").
			Where("articles.slug = ?", trimmedSlug)
	}
	if commentID > 0 {
		query = query.Where(tableName+".id = ?", commentID)
	}

	return query
}

func (s *CommentService) GetAll(page, pageSize int, authorFilter, articleSlug string, commentID uint) ([]model.Comment, int64, error) {
	var comments []model.Comment
	var total int64

	query := applyAdminCommentAuthorFilter(s.db.Model(&model.Comment{}), authorFilter)
	query = applyAdminCommentScopeFilter(query, "comments", articleSlug, commentID)
	query.Count(&total)

	offset := (page - 1) * pageSize
	err := applyAdminCommentScopeFilter(
		applyAdminCommentAuthorFilter(s.db.Model(&model.Comment{}), authorFilter),
		"comments",
		articleSlug,
		commentID,
	).
		Preload("User").
		Preload("Article").
		Offset(offset).
		Limit(pageSize).
		Order("created_at DESC").
		Find(&comments).Error
	hydrateAdminCommentMetadata(comments)

	return comments, total, err
}

type HighlightCommentService struct {
	db *gorm.DB
}

func NewHighlightCommentService(db *gorm.DB) *HighlightCommentService {
	return &HighlightCommentService{db: db}
}

func (s *HighlightCommentService) Create(comment *model.HighlightComment) error {
	return s.db.Create(comment).Error
}

func ParseHighlightRange(highlightID string) (int, int, bool) {
	var start, end int
	n, err := fmt.Sscanf(highlightID, "range:%d:%d", &start, &end)
	if err != nil || n != 2 || end <= start {
		return 0, 0, false
	}

	return start, end, true
}

func normalizeHighlightOffsets(comment *model.HighlightComment) {
	if comment == nil || comment.EndOffset > comment.StartOffset {
		return
	}

	start, end, ok := ParseHighlightRange(comment.HighlightID)
	if !ok {
		return
	}

	comment.StartOffset = start
	comment.EndOffset = end
}

func (s *HighlightCommentService) GetByArticleID(articleID uint) ([]model.HighlightComment, error) {
	var comments []model.HighlightComment
	err := s.db.Preload("User").
		Where("article_id = ? AND parent_id = 0 AND status = 1 AND (user_id IS NOT NULL OR IFNULL(guest_email, '') = '' OR guest_email_verified = 1)", articleID).
		Order("created_at DESC").
		Find(&comments).Error
	if err != nil {
		return nil, err
	}

	for i := range comments {
		normalizeHighlightOffsets(&comments[i])

		var replies []model.HighlightComment
		s.db.Preload("User").
			Where("parent_id = ? AND status = 1 AND (user_id IS NOT NULL OR IFNULL(guest_email, '') = '' OR guest_email_verified = 1)", comments[i].ID).
			Order("created_at ASC").
			Find(&replies)
		for j := range replies {
			normalizeHighlightOffsets(&replies[j])
		}
		comments[i].Replies = replies
	}

	return comments, nil
}

func (s *HighlightCommentService) GetByArticleIDForAdmin(articleID uint) ([]model.HighlightComment, error) {
	var comments []model.HighlightComment
	err := s.db.Preload("User").Where("article_id = ? AND parent_id = 0", articleID).Order("created_at DESC").Find(&comments).Error
	if err != nil {
		return nil, err
	}

	for i := range comments {
		normalizeHighlightOffsets(&comments[i])

		var replies []model.HighlightComment
		s.db.Preload("User").Where("parent_id = ?", comments[i].ID).Order("created_at ASC").Find(&replies)
		for j := range replies {
			normalizeHighlightOffsets(&replies[j])
		}
		comments[i].Replies = replies
	}
	hydrateAdminHighlightCommentMetadata(comments)

	return comments, nil
}

func (s *HighlightCommentService) Update(comment *model.HighlightComment) error {
	return s.db.Save(comment).Error
}

func (s *HighlightCommentService) Delete(id uint) error {
	return s.db.Delete(&model.HighlightComment{}, id).Error
}

func (s *HighlightCommentService) GetAll(page, pageSize int, authorFilter, articleSlug string, commentID uint) ([]model.HighlightComment, int64, error) {
	var comments []model.HighlightComment
	var total int64

	query := applyAdminCommentAuthorFilter(s.db.Model(&model.HighlightComment{}), authorFilter)
	query = applyAdminCommentScopeFilter(query, "highlight_comments", articleSlug, commentID)
	query.Count(&total)

	offset := (page - 1) * pageSize
	err := applyAdminCommentScopeFilter(
		applyAdminCommentAuthorFilter(s.db.Model(&model.HighlightComment{}), authorFilter),
		"highlight_comments",
		articleSlug,
		commentID,
	).
		Preload("User").
		Preload("Article").
		Offset(offset).
		Limit(pageSize).
		Order("created_at DESC").
		Find(&comments).Error
	for i := range comments {
		normalizeHighlightOffsets(&comments[i])
	}
	hydrateAdminHighlightCommentMetadata(comments)

	return comments, total, err
}

func hydrateAdminCommentMetadata(comments []model.Comment) {
	for i := range comments {
		comments[i].GuestEmailRequired = strings.TrimSpace(comments[i].GuestEmail) != ""
		for j := range comments[i].Replies {
			comments[i].Replies[j].GuestEmailRequired = strings.TrimSpace(comments[i].Replies[j].GuestEmail) != ""
		}
	}
}

func hydrateAdminHighlightCommentMetadata(comments []model.HighlightComment) {
	for i := range comments {
		comments[i].GuestEmailRequired = strings.TrimSpace(comments[i].GuestEmail) != ""
		for j := range comments[i].Replies {
			comments[i].Replies[j].GuestEmailRequired = strings.TrimSpace(comments[i].Replies[j].GuestEmail) != ""
		}
	}
}

func generateHighlightID(articleID uint, userID uint) string {
	return "hl_" + strconv.Itoa(int(articleID)) + "_" + strconv.Itoa(int(userID))
}

var commentService *CommentService
var highlightCommentService *HighlightCommentService

func GetCommentService(db *gorm.DB) *CommentService {
	if commentService == nil {
		commentService = NewCommentService(db)
	}
	return commentService
}

func GetHighlightCommentService(db *gorm.DB) *HighlightCommentService {
	if highlightCommentService == nil {
		highlightCommentService = NewHighlightCommentService(db)
	}
	return highlightCommentService
}
