package main

import (
	"koru_backend/lib/core/config"
	"koru_backend/lib/core/db"
	"koru_backend/lib/core/routes"
	"net/http"

	"github.com/gin-gonic/gin"
)

func main() {
	config := config.Load()
	dbConnection, err := db.Open(config.DBDSN)
	db.Migrate(dbConnection)

	if err != nil {
		panic(err)
	}

	api := gin.New()
	api.Use(gin.Recovery())

	api.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"ok": true})
	})

	routes.Register(api, dbConnection, config)

	if err := api.Run(":" + config.HTTPPort); err != nil {
		panic(err)
	}
}
