package middleware

import (
	"net/http"

	"backend-project/internal/service"

	"github.com/gin-gonic/gin"
)

func AdminMiddleware(authService *service.AuthService) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, exists := c.Get("user_id")
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "не авторизован",
			})
			c.Abort()
			return
		}

		user, err := authService.GetUserByID(c.Request.Context(), userID.(int))
		if err != nil || user == nil {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "пользователь не найден",
			})
			c.Abort()
			return
		}

		if user.Role != "admin" {
			c.JSON(http.StatusForbidden, gin.H{
				"error": "доступ запрещен. Требуются права администратора",
			})
			c.Abort()
			return
		}

		c.Next()
	}
}
