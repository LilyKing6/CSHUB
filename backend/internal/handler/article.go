package handler

import (
	"cshub/internal/model"
	"cshub/internal/service"
	"cshub/internal/utils"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type ArticleHandler struct {
	db *gorm.DB
}

func NewArticleHandler(db *gorm.DB) *ArticleHandler {
	return &ArticleHandler{db: db}
}

func (h *ArticleHandler) Create(c *gin.Context) {
	if !requireAdmin(c, "仅管理员可创建文章") {
		return
	}

	userID, _ := c.Get("user_id")

	var req struct {
		Title      string `json:"title" binding:"required"`
		Slug       string `json:"slug"`
		Content    string `json:"content" binding:"required"`
		Summary    string `json:"summary"`
		CoverImage string `json:"cover_image"`
		CategoryID uint   `json:"category_id"`
		TagIDs     []uint `json:"tag_ids"`
		IsDraft    int    `json:"is_draft"`
		IsFeatured int    `json:"is_featured"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	articleService := service.GetArticleService(h.db)

	article := &model.Article{
		Title:      req.Title,
		Slug:       req.Slug,
		Content:    req.Content,
		Summary:    req.Summary,
		CoverImage: req.CoverImage,
		CategoryID: req.CategoryID,
		AuthorID:   userID.(uint),
		IsDraft:    req.IsDraft,
		IsFeatured: req.IsFeatured,
		Status:     1,
	}

	if article.Slug == "" {
		article.Slug = utils.GenerateSlug(article.Title)
	}

	if err := articleService.Create(article); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "创建文章失败"})
		return
	}

	if len(req.TagIDs) > 0 {
		var tags []model.Tag
		h.db.Find(&tags, req.TagIDs)
		article.Tags = tags
		h.db.Save(article)
	}

	c.JSON(http.StatusCreated, gin.H{"message": "文章创建成功", "article": article})
}

func (h *ArticleHandler) Get(c *gin.Context) {
	slug := c.Param("slug")
	if slug == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "slug is required"})
		return
	}

	articleService := service.GetArticleService(h.db)

	article, err := articleService.GetPublishedBySlug(slug)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "文章不存在"})
		return
	}

	articleService.IncrementViewCount(article.ID)

	c.JSON(http.StatusOK, article)
}

func (h *ArticleHandler) GetByID(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的文章ID"})
		return
	}

	articleService := service.GetArticleService(h.db)

	article, err := articleService.GetByID(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "文章不存在"})
		return
	}

	c.JSON(http.StatusOK, article)
}

func (h *ArticleHandler) Update(c *gin.Context) {
	if !requireAdmin(c, "仅管理员可修改文章") {
		return
	}

	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的文章ID"})
		return
	}

	var req struct {
		Title      string `json:"title"`
		Slug       string `json:"slug"`
		Content    string `json:"content"`
		Summary    string `json:"summary"`
		CoverImage string `json:"cover_image"`
		CategoryID uint   `json:"category_id"`
		TagIDs     []uint `json:"tag_ids"`
		IsDraft    int    `json:"is_draft"`
		IsFeatured int    `json:"is_featured"`
		Status     int    `json:"status"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	articleService := service.GetArticleService(h.db)

	article, err := articleService.GetByID(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "文章不存在"})
		return
	}

	if req.Title != "" {
		article.Title = req.Title
	}
	if req.Slug != "" {
		article.Slug = req.Slug
	}
	if req.Content != "" {
		article.Content = req.Content
	}
	if req.Summary != "" {
		article.Summary = req.Summary
	}
	if req.CoverImage != "" {
		article.CoverImage = req.CoverImage
	}
	if req.CategoryID > 0 {
		article.CategoryID = req.CategoryID
	}
	if req.IsDraft > -1 {
		article.IsDraft = req.IsDraft
	}
	if req.IsFeatured > -1 {
		article.IsFeatured = req.IsFeatured
	}
	if req.Status > 0 {
		article.Status = req.Status
	}

	if err := articleService.Update(article); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "更新文章失败"})
		return
	}

	if len(req.TagIDs) > 0 {
		var tags []model.Tag
		h.db.Find(&tags, req.TagIDs)
		article.Tags = tags
		h.db.Save(article)
	}

	c.JSON(http.StatusOK, gin.H{"message": "文章更新成功", "article": article})
}

func (h *ArticleHandler) Delete(c *gin.Context) {
	if !requireAdmin(c, "仅管理员可删除文章") {
		return
	}

	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的文章ID"})
		return
	}

	articleService := service.GetArticleService(h.db)

	if err := articleService.Delete(uint(id)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "删除文章失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "文章删除成功"})
}

func (h *ArticleHandler) List(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "10"))
	categoryID, _ := strconv.ParseUint(c.Query("category_id"), 10, 32)
	tagID, _ := strconv.ParseUint(c.Query("tag_id"), 10, 32)
	isDraftStr := c.Query("is_draft")

	articleService := service.GetArticleService(h.db)

	var isDraft *int
	if isDraftStr != "" {
		draft := 0
		if isDraftStr == "1" {
			draft = 1
		}
		isDraft = &draft
	}

	articles, total, err := articleService.GetList(page, pageSize, uint(categoryID), uint(tagID), isDraft)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取文章列表失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"list":  articles,
		"total": total,
		"page":  page,
		"size":  pageSize,
	})
}

func (h *ArticleHandler) Featured(c *gin.Context) {
	articleService := service.GetArticleService(h.db)

	articles, err := articleService.GetFeatured()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取推荐文章失败"})
		return
	}

	c.JSON(http.StatusOK, articles)
}
