package routes

import (
	"koru_backend/lib/core/auth"
	"koru_backend/lib/core/config"
	"koru_backend/lib/handlers"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func Register(r *gin.Engine, gdb *gorm.DB, cfg config.Config) {
	uh := handlers.UserHandler{DB: gdb, Cfg: cfg}

	api := r.Group("/api/v1")
	api.POST("/auth/signup", uh.Signup)
	api.POST("/auth/login", uh.Login)

	authd := api.Group("")
	authd.Use(auth.RequireJWT(cfg.JWTSecret))
	authd.GET("/me", uh.Me)
}
