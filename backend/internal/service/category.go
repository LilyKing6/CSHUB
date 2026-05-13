package service

import (
	"cshub/internal/model"

	"gorm.io/gorm"
)

type CategoryService struct {
	db *gorm.DB
}

func NewCategoryService(db *gorm.DB) *CategoryService {
	return &CategoryService{db: db}
}

func (s *CategoryService) Create(category *model.Category) error {
	return s.db.Create(category).Error
}

func (s *CategoryService) GetByID(id uint) (*model.Category, error) {
	var category model.Category
	err := s.db.First(&category, id).Error
	if err != nil {
		return nil, err
	}
	return &category, nil
}

func (s *CategoryService) GetBySlug(slug string) (*model.Category, error) {
	var category model.Category
	err := s.db.Where("slug = ?", slug).First(&category).Error
	if err != nil {
		return nil, err
	}
	return &category, nil
}

func (s *CategoryService) Update(category *model.Category) error {
	return s.db.Save(category).Error
}

func (s *CategoryService) Delete(id uint) error {
	return s.db.Delete(&model.Category{}, id).Error
}

func (s *CategoryService) GetAll() ([]model.Category, error) {
	var categories []model.Category
	err := s.db.Where("status = 1").Order("sort ASC, id ASC").Find(&categories).Error
	return categories, err
}

func (s *CategoryService) GetAllForAdmin() ([]model.Category, error) {
	var categories []model.Category
	err := s.db.Order("sort ASC, id ASC").Find(&categories).Error
	return categories, err
}

var categoryService *CategoryService

func GetCategoryService(db *gorm.DB) *CategoryService {
	if categoryService == nil {
		categoryService = NewCategoryService(db)
	}
	return categoryService
}
