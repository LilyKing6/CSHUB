package service

import (
	"cshub/internal/model"

	"gorm.io/gorm"
)

type ArticleService struct {
	db *gorm.DB
}

func NewArticleService(db *gorm.DB) *ArticleService {
	return &ArticleService{db: db}
}

func (s *ArticleService) Create(article *model.Article) error {
	return s.db.Create(article).Error
}

func (s *ArticleService) GetByID(id uint) (*model.Article, error) {
	var article model.Article
	err := s.db.Preload("Author").Preload("Category").Preload("Tags").First(&article, id).Error
	if err != nil {
		return nil, err
	}
	return &article, nil
}

func (s *ArticleService) GetBySlug(slug string) (*model.Article, error) {
	var article model.Article
	err := s.db.Preload("Author").Preload("Category").Preload("Tags").Where("slug = ?", slug).First(&article).Error
	if err != nil {
		return nil, err
	}
	return &article, nil
}

func (s *ArticleService) GetPublishedBySlug(slug string) (*model.Article, error) {
	var article model.Article
	err := s.db.
		Preload("Author").
		Preload("Category").
		Preload("Tags").
		Where("slug = ? AND is_draft = 0 AND status = 1", slug).
		First(&article).Error
	if err != nil {
		return nil, err
	}
	return &article, nil
}

func (s *ArticleService) Update(article *model.Article) error {
	return s.db.Save(article).Error
}

func (s *ArticleService) Delete(id uint) error {
	return s.db.Delete(&model.Article{}, id).Error
}

func (s *ArticleService) GetList(page, pageSize int, categoryID uint, tagID uint, isDraft *int) ([]model.Article, int64, error) {
	var articles []model.Article
	var total int64

	query := s.db.Model(&model.Article{}).Preload("Author").Preload("Category").Preload("Tags")

	if categoryID > 0 {
		query = query.Where("category_id = ?", categoryID)
	}
	if tagID > 0 {
		query = query.Joins("JOIN article_tags ON article_tags.article_id = articles.id").Where("article_tags.tag_id = ?", tagID)
	}
	if isDraft != nil {
		query = query.Where("is_draft = ?", *isDraft)
	} else {
		query = query.Where("is_draft = 0 AND status = 1")
	}

	query.Count(&total)

	offset := (page - 1) * pageSize
	if err := query.Offset(offset).Limit(pageSize).Order("created_at DESC").Find(&articles).Error; err != nil {
		return nil, 0, err
	}

	return articles, total, nil
}

func (s *ArticleService) IncrementViewCount(id uint) error {
	return s.db.Model(&model.Article{}).Where("id = ?", id).UpdateColumn("view_count", gorm.Expr("view_count + ?", 1)).Error
}

func (s *ArticleService) GetFeatured() ([]model.Article, error) {
	var articles []model.Article
	err := s.db.Preload("Author").Preload("Category").Where("is_featured = 1 AND is_draft = 0 AND status = 1").Order("created_at DESC").Limit(5).Find(&articles).Error
	return articles, err
}

func (s *ArticleService) GetAllSlugs() ([]string, error) {
	var slugs []string
	err := s.db.Model(&model.Article{}).Where("is_draft = 0 AND status = 1").Pluck("slug", &slugs).Error
	return slugs, err
}

var articleService *ArticleService

func GetArticleService(db *gorm.DB) *ArticleService {
	if articleService == nil {
		articleService = NewArticleService(db)
	}
	return articleService
}
