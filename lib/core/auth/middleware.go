package auth

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

func RequireJWT(secret string) gin.HandlerFunc {
	return func(c *gin.Context) {
		h := c.GetHeader("Authorization")
		if !strings.HasPrefix(h, "Bearer ") {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "missing token"})
			return
		}
		t := strings.TrimPrefix(h, "Bearer ")
		cl, err := ParseJWT(secret, t)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid token"})
			return
		}
		c.Set("uid", cl.UserID)
		c.Next()
	}
}
