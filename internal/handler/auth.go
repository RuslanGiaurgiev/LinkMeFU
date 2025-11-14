package handler

import (
	"linkmefu/internal/model"
	"linkmefu/internal/service"
	"net/http"

	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	authService *service.AuthService
}

func NewAuthHandler(authService *service.AuthService) *AuthHandler {
	return &AuthHandler{
		authService: authService,
	}
}

func (h *AuthHandler) RequestMagicLink(c *gin.Context) {
	var request struct {
		Email string `json:"email" binding:"required,email"`
	}

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, model.Response{
			Success: false,
			Error:   "Invalid email format",
		})
		return
	}

	if err := h.authService.RequestMagicLink(request.Email); err != nil {
		c.JSON(http.StatusBadRequest, model.Response{
			Success: false,
			Error:   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, model.Response{
		Success: true,
		Message: "Magic link sent to your email",
	})
}

func (h *AuthHandler) MagicLinkCallback(c *gin.Context) {
	token := c.Query("token")
	if token == "" {
		c.Redirect(http.StatusFound, "/?error=invalid_token")
		return
	}

	jwtToken, err := h.authService.ValidateMagicLink(token)
	if err != nil {
		c.Redirect(http.StatusFound, "/?error="+err.Error())
		return
	}

	// Устанавливаем JWT в cookie
	c.SetCookie("auth_token", jwtToken, 7*24*3600, "/", "", false, true)
	c.Redirect(http.StatusFound, "/feed")
}

func (h *AuthHandler) Logout(c *gin.Context) {
	c.SetCookie("auth_token", "", -1, "/", "", false, true)
	c.Redirect(http.StatusFound, "/")
}
