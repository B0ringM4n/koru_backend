package handlers

import (
	"koru_backend/lib/core/auth"
	"koru_backend/lib/core/config"
	"koru_backend/lib/domain/models"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type UserHandler struct {
	DB  *gorm.DB
	Cfg config.Config
}

type signupReq struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=8"`
	Name     string `json:"name"`
}

func (h UserHandler) Signup(c *gin.Context) {
	var req signupReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	hash, _ := auth.HashPassword(req.Password)
	u := models.User{Email: req.Email, Password: hash, UserName: req.Name}
	if err := h.DB.Create(&u).Error; err != nil {
		c.JSON(http.StatusConflict, gin.H{"error": "email already in use"})
		return
	}
	tok, _ := auth.SignJWT(h.Cfg.JWTSecret, u.ID.String(), h.Cfg.JWTTTLMin)
	c.JSON(http.StatusCreated, gin.H{"token": tok, "user": gin.H{"id": u.ID, "email": u.Email, "name": u.UserName}})
}

type loginReq struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

func (h UserHandler) Login(c *gin.Context) {
	var req loginReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	var u models.User
	if err := h.DB.Where("email = ?", req.Email).First(&u).Error; err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
		return
	}
	if err := auth.CheckPassword(u.Password, req.Password); err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
		return
	}
	tok, _ := auth.SignJWT(h.Cfg.JWTSecret, u.ID.String(), h.Cfg.JWTTTLMin)
	c.JSON(http.StatusOK, gin.H{"token": tok, "user": gin.H{"id": u.ID, "email": u.Email, "name": u.UserName}})
}

func (h UserHandler) Me(c *gin.Context) {
	uid := c.GetString("uid")
	var u models.User
	if err := h.DB.First(&u, "id = ?", uuid.MustParse(uid)).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"id": u.ID, "email": u.Email, "name": u.UserName})
}
