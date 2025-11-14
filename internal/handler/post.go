package handler

import (
	"bytes"
	"io"
	"linkmefu/internal/model"
	"linkmefu/internal/service"
	"log"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type PostHandler struct {
	postService *service.PostService
}

func NewPostHandler(postService *service.PostService) *PostHandler {
	return &PostHandler{
		postService: postService,
	}
}

func (h *PostHandler) CreatePost(c *gin.Context) {
	userID := c.GetInt("userID")
	log.Printf("=== CreatePost called ===")
	log.Printf("UserID: %d", userID)

	var request struct {
		Content     string `json:"content" binding:"required"`
		IsAnonymous bool   `json:"is_anonymous"`
	}

	// Логируем raw body для отладки
	body, _ := c.GetRawData()
	log.Printf("Raw request body: %s", string(body))

	// Восстанавливаем body для ShouldBindJSON
	c.Request.Body = io.NopCloser(bytes.NewBuffer(body))

	if err := c.ShouldBindJSON(&request); err != nil {
		log.Printf("❌ Bind error: %v", err)
		c.JSON(http.StatusBadRequest, model.Response{
			Success: false,
			Error:   "Invalid request data: " + err.Error(),
		})
		return
	}

	log.Printf("✅ Request parsed - Content: %s, Anonymous: %t", request.Content, request.IsAnonymous)

	post := &model.Post{
		Content:     request.Content,
		IsAnonymous: request.IsAnonymous,
		AuthorID:    userID,
	}

	if err := h.postService.CreatePost(post); err != nil {
		log.Printf("❌ Service error: %v", err)
		c.JSON(http.StatusBadRequest, model.Response{
			Success: false,
			Error:   err.Error(),
		})
		return
	}

	log.Printf("✅ Post created successfully - ID: %d", post.ID)
	c.JSON(http.StatusCreated, model.Response{
		Success: true,
		Message: "Post created successfully",
		Data:    post,
	})
}

func (h *PostHandler) CreateReply(c *gin.Context) {
	userID := c.GetInt("userID")
	parentID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, model.Response{
			Success: false,
			Error:   "Invalid post ID",
		})
		return
	}

	var request struct {
		Content string `json:"content" binding:"required"`
	}

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, model.Response{
			Success: false,
			Error:   "Invalid request data",
		})
		return
	}

	reply := &model.Post{
		Content:  request.Content,
		AuthorID: userID,
	}

	if err := h.postService.CreateReply(parentID, reply); err != nil {
		c.JSON(http.StatusBadRequest, model.Response{
			Success: false,
			Error:   err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, model.Response{
		Success: true,
		Message: "Reply created successfully",
		Data:    reply,
	})
}

func (h *PostHandler) ToggleLike(c *gin.Context) {
	userID := c.GetInt("userID")
	postID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, model.Response{
			Success: false,
			Error:   "Invalid post ID",
		})
		return
	}

	if err := h.postService.ToggleLike(postID, userID); err != nil {
		c.JSON(http.StatusBadRequest, model.Response{
			Success: false,
			Error:   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, model.Response{
		Success: true,
		Message: "Like toggled successfully",
	})
}

func (h *PostHandler) GetPost(c *gin.Context) {
	postID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, model.Response{
			Success: false,
			Error:   "Invalid post ID",
		})
		return
	}

	post, err := h.postService.GetPostByID(postID)
	if err != nil {
		c.JSON(http.StatusNotFound, model.Response{
			Success: false,
			Error:   "Post not found",
		})
		return
	}

	c.JSON(http.StatusOK, model.Response{
		Success: true,
		Data:    post,
	})
}
