package service

import (
	"cshub/internal/model"
	"strings"

	"gorm.io/gorm"
)

type SearchService struct {
	db *gorm.DB
}

func NewSearchService(db *gorm.DB) *SearchService {
	return &SearchService{db: db}
}

func (s *SearchService) Search(keyword string, page, pageSize int) ([]model.Article, int64, error) {
	var articles []model.Article
	var total int64

	keyword = strings.TrimSpace(keyword)
	if keyword == "" {
		return articles, total, nil
	}

	searchPattern := "%" + keyword + "%"

	query := s.db.Model(&model.Article{}).
		Preload("Author").
		Preload("Category").
		Preload("Tags").
		Where("is_draft = 0 AND status = 1").
		Where("title LIKE ? OR content LIKE ? OR summary LIKE ?", searchPattern, searchPattern, searchPattern)

	query.Count(&total)

	offset := (page - 1) * pageSize
	if err := query.Offset(offset).Limit(pageSize).Order("view_count DESC, created_at DESC").Find(&articles).Error; err != nil {
		return nil, 0, err
	}

	return articles, total, nil
}

func (s *SearchService) SearchSuggestions(keyword string, limit int) ([]string, error) {
	var titles []string

	keyword = strings.TrimSpace(keyword)
	if keyword == "" {
		return titles, nil
	}

	searchPattern := keyword + "%"

	err := s.db.Model(&model.Article{}).
		Where("is_draft = 0 AND status = 1").
		Where("title LIKE ?", searchPattern).
		Limit(limit).
		Pluck("title", &titles).Error

	return titles, err
}

var searchService *SearchService

func GetSearchService(db *gorm.DB) *SearchService {
	if searchService == nil {
		searchService = NewSearchService(db)
	}
	return searchService
}
