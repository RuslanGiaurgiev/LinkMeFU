package handler

import (
	"linkmefu/internal/model"
	"linkmefu/internal/service"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type FeedHandler struct {
	feedService *service.FeedService
	postService *service.PostService
}

func NewFeedHandler(feedService *service.FeedService, postService *service.PostService) *FeedHandler {
	return &FeedHandler{
		feedService: feedService,
		postService: postService,
	}
}

func (h *FeedHandler) GetGlobalFeed(c *gin.Context) {
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))

	if limit > 50 {
		limit = 50
	}

	feed, err := h.feedService.GetGlobalFeed(offset, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.Response{
			Success: false,
			Error:   "Failed to fetch feed",
		})
		return
	}

	c.JSON(http.StatusOK, model.Response{
		Success: true,
		Data:    feed,
	})
}

func (h *FeedHandler) GetTeachersFeed(c *gin.Context) {
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))

	if limit > 50 {
		limit = 50
	}

	feed, err := h.feedService.GetTeachersFeed(offset, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.Response{
			Success: false,
			Error:   "Failed to fetch teachers feed",
		})
		return
	}

	c.JSON(http.StatusOK, model.Response{
		Success: true,
		Data:    feed,
	})
}

func (h *FeedHandler) GetFeedPage(c *gin.Context) {
	// Рендерим HTML страницу ленты
	c.HTML(http.StatusOK, "feed.html", gin.H{
		"Title": "LinkMeFu - Feed",
	})
}
