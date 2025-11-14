package handler

import (
	"linkmefu/internal/model"
	"linkmefu/internal/service"
	"net/http"

	"github.com/gin-gonic/gin"
)

type ProfileHandler struct {
	profileService *service.ProfileService
}

func NewProfileHandler(profileService *service.ProfileService) *ProfileHandler {
	return &ProfileHandler{
		profileService: profileService,
	}
}

func (h *ProfileHandler) GetProfile(c *gin.Context) {
	userID := c.GetInt("userID")

	profile, err := h.profileService.GetProfile(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.Response{
			Success: false,
			Error:   "Failed to fetch profile",
		})
		return
	}

	c.JSON(http.StatusOK, model.Response{
		Success: true,
		Data:    profile,
	})
}

func (h *ProfileHandler) UpdateProfile(c *gin.Context) {
	userID := c.GetInt("userID")

	var updates model.User
	if err := c.ShouldBindJSON(&updates); err != nil {
		c.JSON(http.StatusBadRequest, model.Response{
			Success: false,
			Error:   "Invalid request data",
		})
		return
	}

	if err := h.profileService.UpdateProfile(userID, &updates); err != nil {
		c.JSON(http.StatusBadRequest, model.Response{
			Success: false,
			Error:   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, model.Response{
		Success: true,
		Message: "Profile updated successfully",
	})
}

func (h *ProfileHandler) GetUserPosts(c *gin.Context) {
	userID := c.GetInt("userID")

	posts, err := h.profileService.GetUserPosts(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.Response{
			Success: false,
			Error:   "Failed to fetch user posts",
		})
		return
	}

	c.JSON(http.StatusOK, model.Response{
		Success: true,
		Data:    posts,
	})
}

func (h *ProfileHandler) SyncWithGitHub(c *gin.Context) {
	userID := c.GetInt("userID")

	var request struct {
		GitHubUsername string `json:"github_username" binding:"required"`
	}

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, model.Response{
			Success: false,
			Error:   "Invalid request data",
		})
		return
	}

	if err := h.profileService.SyncWithGitHub(userID, request.GitHubUsername); err != nil {
		c.JSON(http.StatusBadRequest, model.Response{
			Success: false,
			Error:   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, model.Response{
		Success: true,
		Message: "GitHub profile synced successfully",
	})
}

func (h *ProfileHandler) GetProfilePage(c *gin.Context) {
	// Рендерим HTML страницу профиля
	c.HTML(http.StatusOK, "profile.html", gin.H{
		"Title": "LinkMeFu - Profile",
	})
}
