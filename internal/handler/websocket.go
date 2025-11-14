package handler

import (
	"linkmefu/internal/service"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true // В продакшене нужно ограничить домены
	},
}

type WebSocketHandler struct {
	hub *service.WebSocketHub
}

func NewWebSocketHandler(hub *service.WebSocketHub) *WebSocketHandler {
	return &WebSocketHandler{
		hub: hub,
	}
}

func (h *WebSocketHandler) HandleWebSocket(c *gin.Context) {
	userIDInterface, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	userID, ok := userIDInterface.(int)
	if !ok {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Invalid user ID"})
		return
	}

	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		log.Printf("WebSocket upgrade error: %v", err)
		return
	}

	client := &service.WebSocketClient{
		Hub:    h.hub,
		Conn:   conn,
		Send:   make(chan []byte, 256),
		UserID: userID, // Теперь userID используется
	}

	client.Hub.Register <- client

	// Запускаем горутины для чтения и записи
	go client.WritePump()
	go client.ReadPump()
}

func (h *WebSocketHandler) BroadcastPost(c *gin.Context) {
	userIDInterface, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	userID, ok := userIDInterface.(int)
	if !ok {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Invalid user ID"})
		return
	}

	var post struct {
		ID        int    `json:"id"`
		Content   string `json:"content"`
		AuthorID  int    `json:"author_id"`
		CreatedAt string `json:"created_at"`
	}

	if err := c.ShouldBindJSON(&post); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid post data"})
		return
	}

	// Проверяем, что пользователь может отправлять сообщения
	// (например, не забанен и т.д.)
	if userID != post.AuthorID {
		c.JSON(http.StatusForbidden, gin.H{"error": "Not authorized to broadcast this post"})
		return
	}

	// Отправляем пост всем подключенным клиентам
	message := map[string]interface{}{
		"type":    "new_post",
		"post":    post,
		"user_id": userID, // Теперь userID используется
	}

	h.hub.Broadcast <- message
	c.JSON(http.StatusOK, gin.H{"status": "broadcasted"})
}
