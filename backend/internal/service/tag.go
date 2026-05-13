package service

import (
	"cshub/internal/model"

	"gorm.io/gorm"
)

type TagService struct {
	db *gorm.DB
}

func NewTagService(db *gorm.DB) *TagService {
	return &TagService{db: db}
}

func (s *TagService) Create(tag *model.Tag) error {
	return s.db.Create(tag).Error
}

func (s *TagService) GetByID(id uint) (*model.Tag, error) {
	var tag model.Tag
	err := s.db.First(&tag, id).Error
	if err != nil {
		return nil, err
	}
	return &tag, nil
}

func (s *TagService) GetBySlug(slug string) (*model.Tag, error) {
	var tag model.Tag
	err := s.db.Where("slug = ?", slug).First(&tag).Error
	if err != nil {
		return nil, err
	}
	return &tag, nil
}

func (s *TagService) Update(tag *model.Tag) error {
	return s.db.Save(tag).Error
}

func (s *TagService) Delete(id uint) error {
	return s.db.Delete(&model.Tag{}, id).Error
}

func (s *TagService) GetAll() ([]model.Tag, error) {
	var tags []model.Tag
	err := s.db.Where("status = 1").Order("id DESC").Find(&tags).Error
	return tags, err
}

func (s *TagService) GetAllForAdmin() ([]model.Tag, error) {
	var tags []model.Tag
	err := s.db.Order("id DESC").Find(&tags).Error
	return tags, err
}

var tagService *TagService

func GetTagService(db *gorm.DB) *TagService {
	if tagService == nil {
		tagService = NewTagService(db)
	}
	return tagService
}
