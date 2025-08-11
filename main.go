package main

import (
	"koru_backend/core/config"
	"net/http"

	"github.com/gin-gonic/gin"
)

func main() {
	config := config.Load()

	api := gin.New()
	api.Use(gin.Recovery())

	api.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"ok": true})
	})
}
