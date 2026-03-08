package ws

import (
	"encoding/json"
	"log"
	"sync"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"github.com/redis/go-redis/v9"
)

type Message struct {
	Type    string                 `json:"type"`
	Data    json.RawMessage        `json:"data"`
	LedgerID string                `json:"ledger_id,omitempty"`
}

type Client struct {
	ID        string
	UserID    string
	LedgerIDs []string
	Conn      *websocket.Conn
	Send      chan *Message
	Hub       *Hub
}

type Hub struct {
	clients    map[string]*Client
	broadcast  chan *Message
	register   chan *Client
	unregister chan *Client
	mutex      sync.RWMutex
	redis      *redis.Client
}

func NewHub(redisClient *redis.Client) *Hub {
	return &Hub{
		clients:    make(map[string]*Client),
		broadcast:  make(chan *Message, 256),
		register:   make(chan *Client),
		unregister: make(chan *Client),
		redis:      redisClient,
	}
}

func (h *Hub) Run() {
	for {
		select {
		case client := <-h.register:
			h.mutex.Lock()
			h.clients[client.ID] = client
			h.mutex.Unlock()
			log.Printf("Client %s registered", client.ID)

		case client := <-h.unregister:
			h.mutex.Lock()
			if _, ok := h.clients[client.ID]; ok {
				delete(h.clients, client.ID)
				close(client.Send)
				log.Printf("Client %s unregistered", client.ID)
			}
			h.mutex.Unlock()

		case message := <-h.broadcast:
			h.mutex.RLock()
			for _, client := range h.clients {
				if h.shouldSendToClient(client, message) {
					select {
					case client.Send <- message:
					default:
						log.Printf("Client %s send channel full, skipping", client.ID)
					}
				}
			}
			h.mutex.RUnlock()
		}
	}
}

func (h *Hub) shouldSendToClient(client *Client, message *Message) bool {
	if message.LedgerID == "" {
		return true
	}

	for _, ledgerID := range client.LedgerIDs {
		if ledgerID == message.LedgerID {
			return true
		}
	}

	return false
}

func (h *Hub) BroadcastToLedger(ledgerID string, messageType string, data interface{}) {
	messageData, _ := json.Marshal(data)
	message := &Message{
		Type:     messageType,
		Data:     messageData,
		LedgerID: ledgerID,
	}

	h.broadcast <- message
}

func (h *Hub) RegisterClient(c *gin.Context, conn *websocket.Conn, userID string) {
	client := &Client{
		ID:        generateClientID(),
		UserID:    userID,
		Conn:      conn,
		Send:      make(chan *Message, 256),
		Hub:       h,
		LedgerIDs: []string{},
	}

	h.register <- client

	go client.readPump()
	go client.writePump()
}

func (h *Hub) AddLedgerToClient(clientID, ledgerID string) {
	h.mutex.Lock()
	defer h.mutex.Unlock()

	if client, ok := h.clients[clientID]; ok {
		client.LedgerIDs = append(client.LedgerIDs, ledgerID)
	}
}

func (c *Client) readPump() {
	defer func() {
		c.Hub.unregister <- c
		c.Conn.Close()
	}()

	for {
		_, message, err := c.Conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Printf("WebSocket error: %v", err)
			}
			break
		}

		var msg Message
		if err := json.Unmarshal(message, &msg); err != nil {
			log.Printf("Invalid message: %v", err)
			continue
		}

		// Handle client messages (e.g., subscribe to ledger)
		c.handleClientMessage(&msg)
	}
}

func (c *Client) writePump() {
	defer c.Conn.Close()

	for {
		select {
		case message, ok := <-c.Send:
			if !ok {
				c.Conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}

			data, err := json.Marshal(message)
			if err != nil {
				log.Printf("Failed to marshal message: %v", err)
				continue
			}

			if err := c.Conn.WriteMessage(websocket.TextMessage, data); err != nil {
				log.Printf("Failed to write message: %v", err)
				return
			}
		}
	}
}

func (c *Client) handleClientMessage(msg *Message) {
	switch msg.Type {
	case "subscribe_ledger":
		var data struct {
			LedgerID string `json:"ledger_id"`
		}
		if err := json.Unmarshal(msg.Data, &data); err == nil {
			c.Hub.AddLedgerToClient(c.ID, data.LedgerID)
		}
	}
}

func generateClientID() string {
	return "client_" + randomString(16)
}

func randomString(n int) string {
	const letters = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	b := make([]byte, n)
	for i := range b {
		b[i] = letters[i%len(letters)]
	}
	return string(b)
}
