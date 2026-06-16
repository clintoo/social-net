package handlers

import (
	"log"
	"net/http"
	"sync"
	"time"

	"fakebook/backend/pkg/db/sqlite"
	"fakebook/backend/pkg/models"

	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool {
		// Allow all origins for dev simplicity
		return true
	},
}

// Client represents a connected websocket client
type Client struct {
	UserID string
	Conn   *websocket.Conn
	Send   chan interface{}
}

// Hub manages all active websocket connections
type Hub struct {
	clients    map[string]map[*Client]bool // UserID -> Set of Clients
	broadcast  chan interface{}
	register   chan *Client
	unregister chan *Client
	mu         sync.RWMutex
}

var ActiveHub = Hub{
	clients:    make(map[string]map[*Client]bool),
	broadcast:  make(chan interface{}),
	register:   make(chan *Client),
	unregister: make(chan *Client),
}

func (h *Hub) Run() {
	for {
		select {
		case client := <-h.register:
			h.mu.Lock()
			if _, exists := h.clients[client.UserID]; !exists {
				h.clients[client.UserID] = make(map[*Client]bool)
			}
			h.clients[client.UserID][client] = true
			h.mu.Unlock()
			log.Printf("WS Client registered: %s", client.UserID)

		case client := <-h.unregister:
			h.mu.Lock()
			if connections, exists := h.clients[client.UserID]; exists {
				if _, ok := connections[client]; ok {
					delete(connections, client)
					close(client.Send)
					log.Printf("WS Client unregistered: %s", client.UserID)
				}
				if len(connections) == 0 {
					delete(h.clients, client.UserID)
				}
			}
			h.mu.Unlock()
		}
	}
}

// SendToUser sends a payload to all active WS connections of a user
func (h *Hub) SendToUser(userID string, payload interface{}) {
	h.mu.RLock()
	defer h.mu.RUnlock()
	connections, exists := h.clients[userID]
	if !exists {
		return
	}
	for client := range connections {
		select {
		case client.Send <- payload:
		default:
			// If buffer full, unregister client
			go func(c *Client) {
				h.unregister <- c
			}(client)
		}
	}
}

// WritePump pumps messages from the client's Send channel to the websocket connection
func (c *Client) WritePump() {
	ticker := time.NewTicker(54 * time.Second)
	defer func() {
		ticker.Stop()
		c.Conn.Close()
	}()
	for {
		select {
		case message, ok := <-c.Send:
			c.Conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if !ok {
				c.Conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}
			if err := c.Conn.WriteJSON(message); err != nil {
				return
			}
		case <-ticker.C:
			c.Conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if err := c.Conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}

// ReadPump handles reading incoming messages (optional, mainly for incoming client messages)
func (c *Client) ReadPump() {
	defer func() {
		ActiveHub.unregister <- c
		c.Conn.Close()
	}()
	c.Conn.SetReadLimit(512)
	c.Conn.SetReadDeadline(time.Now().Add(60 * time.Second))
	c.Conn.SetPongHandler(func(string) error {
		c.Conn.SetReadDeadline(time.Now().Add(60 * time.Second))
		return nil
	})
	for {
		_, _, err := c.Conn.ReadMessage()
		if err != nil {
			break
		}
	}
}

// ServeWs handles websocket requests from peer clients
func ServeWs(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("session_token")
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	var userID string
	err = sqlite.DB.QueryRow("SELECT user_id FROM sessions WHERE id = ? AND expires_at > ?", cookie.Value, time.Now()).Scan(&userID)
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("WS Upgrade error: %v", err)
		return
	}

	client := &Client{
		UserID: userID,
		Conn:   conn,
		Send:   make(chan interface{}, 256),
	}
	ActiveHub.register <- client

	go client.WritePump()
	go client.ReadPump()
}

// BroadcastMessageToConversation delivers message in real-time to participants of conversation
func BroadcastMessageToConversation(convID string, msg models.Message) {
	rows, err := sqlite.DB.Query("SELECT user_id FROM conversation_participants WHERE conversation_id = ? AND user_id != ?", convID, msg.AuthorID)
	if err != nil {
		return
	}
	defer rows.Close()

	payload := map[string]interface{}{
		"type": "message",
		"data": msg,
	}

	for rows.Next() {
		var uID string
		if rows.Scan(&uID) == nil {
			ActiveHub.SendToUser(uID, payload)
		}
	}
}

// BroadcastNotification delivers notifications in real-time
func BroadcastNotification(userID string, notification models.Notification) {
	payload := map[string]interface{}{
		"type": "notification",
		"data": notification,
	}
	ActiveHub.SendToUser(userID, payload)
}
