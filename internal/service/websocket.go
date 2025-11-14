package service

import (
	"encoding/json"
	"log"
	"sync"

	"github.com/gorilla/websocket"
)

type WebSocketHub struct {
	Clients    map[*WebSocketClient]bool
	Broadcast  chan interface{}
	Register   chan *WebSocketClient
	Unregister chan *WebSocketClient
	Mutex      sync.RWMutex
}

type WebSocketClient struct {
	Hub    *WebSocketHub
	Conn   *websocket.Conn
	Send   chan []byte
	UserID int // ДОБАВЛЕНО ПОЛЕ UserID
}

func NewWebSocketHub() *WebSocketHub {
	return &WebSocketHub{
		Broadcast:  make(chan interface{}),
		Register:   make(chan *WebSocketClient),
		Unregister: make(chan *WebSocketClient),
		Clients:    make(map[*WebSocketClient]bool),
	}
}

func (h *WebSocketHub) Run() {
	for {
		select {
		case client := <-h.Register:
			h.Mutex.Lock()
			h.Clients[client] = true
			h.Mutex.Unlock()
			log.Printf("Client registered. User ID: %d, Total clients: %d", client.UserID, len(h.Clients))

		case client := <-h.Unregister:
			h.Mutex.Lock()
			if _, ok := h.Clients[client]; ok {
				delete(h.Clients, client)
				close(client.Send)
			}
			h.Mutex.Unlock()
			log.Printf("Client unregistered. User ID: %d, Total clients: %d", client.UserID, len(h.Clients))

		case message := <-h.Broadcast:
			h.Mutex.RLock()
			for client := range h.Clients {
				select {
				case client.Send <- h.serializeMessage(message):
				default:
					close(client.Send)
					delete(h.Clients, client)
				}
			}
			h.Mutex.RUnlock()
		}
	}
}

func (h *WebSocketHub) serializeMessage(message interface{}) []byte {
	data, err := json.Marshal(message)
	if err != nil {
		log.Printf("Error serializing message: %v", err)
		return []byte("{}")
	}
	return data
}

func (c *WebSocketClient) ReadPump() {
	defer func() {
		c.Hub.Unregister <- c
		c.Conn.Close()
	}()

	for {
		_, message, err := c.Conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Printf("WebSocket error from user %d: %v", c.UserID, err)
			}
			break
		}

		// Обрабатываем входящие сообщения (лайки, ответы и т.д.)
		var msg map[string]interface{}
		if err := json.Unmarshal(message, &msg); err == nil {
			log.Printf("Received message from user %d: %v", c.UserID, msg)

			// Можно добавить обработку разных типов сообщений
			if msgType, ok := msg["type"].(string); ok {
				switch msgType {
				case "like":
					// Обработка лайков
				case "reply":
					// Обработка ответов
				}
			}
		}
	}
}

func (c *WebSocketClient) WritePump() {
	defer func() {
		c.Conn.Close()
	}()

	for {
		select {
		case message, ok := <-c.Send:
			if !ok {
				c.Conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}

			w, err := c.Conn.NextWriter(websocket.TextMessage)
			if err != nil {
				return
			}
			w.Write(message)

			// Добавляем дополнительные сообщения в буфер
			n := len(c.Send)
			for i := 0; i < n; i++ {
				w.Write(<-c.Send)
			}

			if err := w.Close(); err != nil {
				return
			}
		}
	}
}
