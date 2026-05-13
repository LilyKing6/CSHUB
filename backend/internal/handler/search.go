package handler

import (
	"cshub/internal/service"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type SearchHandler struct {
	db *gorm.DB
}

func NewSearchHandler(db *gorm.DB) *SearchHandler {
	return &SearchHandler{db: db}
}

func (h *SearchHandler) Search(c *gin.Context) {
	settingService := service.GetSettingService(h.db)
	if !settingService.GetBool("search_enabled", true) {
		c.JSON(http.StatusForbidden, gin.H{"error": "搜索功能已关闭"})
		return
	}

	keyword := c.Query("keyword")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "10"))

	searchService := service.GetSearchService(h.db)

	articles, total, err := searchService.Search(keyword, page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "搜索失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"list":    articles,
		"total":   total,
		"page":    page,
		"size":    pageSize,
		"keyword": keyword,
	})
}

func (h *SearchHandler) Suggestions(c *gin.Context) {
	settingService := service.GetSettingService(h.db)
	if !settingService.GetBool("search_enabled", true) || !settingService.GetBool("search_suggestion_enabled", true) {
		c.JSON(http.StatusOK, []string{})
		return
	}

	keyword := c.Query("keyword")
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "5"))

	searchService := service.GetSearchService(h.db)

	titles, err := searchService.SearchSuggestions(keyword, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取建议失败"})
		return
	}

	c.JSON(http.StatusOK, titles)
}
