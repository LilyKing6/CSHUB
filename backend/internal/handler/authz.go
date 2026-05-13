package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func isAdmin(c *gin.Context) bool {
	role, exists := c.Get("role")
	return exists && role == "admin"
}

func requireAdmin(c *gin.Context, message string) bool {
	if isAdmin(c) {
		return true
	}

	c.JSON(http.StatusForbidden, gin.H{"error": message})
	c.Abort()
	return false
}

func requireOwnerOrAdmin(c *gin.Context, ownerID uint, message string) bool {
	if isAdmin(c) {
		return true
	}

	userID, exists := c.Get("user_id")
	if !exists || userID.(uint) != ownerID {
		c.JSON(http.StatusForbidden, gin.H{"error": message})
		c.Abort()
		return false
	}

	return true
}

func requireOptionalOwnerOrAdmin(c *gin.Context, ownerID *uint, message string) bool {
	if isAdmin(c) {
		return true
	}

	if ownerID == nil {
		c.JSON(http.StatusForbidden, gin.H{"error": message})
		c.Abort()
		return false
	}

	userID, exists := c.Get("user_id")
	if !exists || userID.(uint) != *ownerID {
		c.JSON(http.StatusForbidden, gin.H{"error": message})
		c.Abort()
		return false
	}

	return true
}
