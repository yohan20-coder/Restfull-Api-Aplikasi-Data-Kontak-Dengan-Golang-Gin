package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"go-restful-api/internal/service"
)

// AuthMiddleware memvalidasi token dari header Authorization.
// Token yang valid akan menyimpan username ke context gin untuk digunakan handler.
func AuthMiddleware(userService *service.UserService) gin.HandlerFunc {
	return func(c *gin.Context) {
		token := c.GetHeader("Authorization")
		if token == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"errors": "Unauthorized"})
			c.Abort()
			return
		}

		user, err := userService.FindByToken(token)
		if err != nil || user == nil {
			c.JSON(http.StatusUnauthorized, gin.H{"errors": "Unauthorized"})
			c.Abort()
			return
		}

		// Simpan username ke context agar dapat diakses handler
		c.Set("username", user.Username)
		c.Next()
	}
}
