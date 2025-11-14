package middleware

import (
	"linkmefu/internal/service"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

func AuthMiddleware(authService *service.AuthService) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Пропускаем публичные маршруты
		if c.Request.URL.Path == "/" ||
			strings.HasPrefix(c.Request.URL.Path, "/auth") ||
			strings.HasPrefix(c.Request.URL.Path, "/static") {
			c.Next()
			return
		}

		// Получаем токен из cookie
		token, err := c.Cookie("auth_token")
		if err != nil {
			c.Redirect(http.StatusFound, "/")
			c.Abort()
			return
		}

		// Валидируем токен
		userID, err := authService.ValidateJWT(token)
		if err != nil {
			c.SetCookie("auth_token", "", -1, "/", "", false, true)
			c.Redirect(http.StatusFound, "/")
			c.Abort()
			return
		}

		// Сохраняем userID в контексте
		c.Set("userID", userID)
		c.Next()
	}
}
