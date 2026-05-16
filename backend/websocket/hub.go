package websocket

import (
	"encoding/json"
	"log"
	"sync"

	"github.com/gofiber/websocket/v2"
)

type Client struct {
	Conn     *websocket.Conn
	Channel  string
	UserID   string
	Role     string
}

type Message struct {
	Type    string      `json:"type"`
	Channel string      `json:"channel"`
	Data    interface{} `json:"data"`
}

type Hub struct {
	clients    map[*Client]bool
	broadcast  chan Message
	register   chan *Client
	unregister chan *Client
	mu         sync.RWMutex
}

var GlobalHub *Hub

func NewHub() *Hub {
	return &Hub{
		clients:    make(map[*Client]bool),
		broadcast:  make(chan Message, 256),
		register:   make(chan *Client),
		unregister: make(chan *Client),
	}
}

func (h *Hub) Run() {
	for {
		select {
		case client := <-h.register:
			h.mu.Lock()
			h.clients[client] = true
			h.mu.Unlock()
			log.Printf("WebSocket client connected: %s (channel: %s)", client.UserID, client.Channel)

		case client := <-h.unregister:
			h.mu.Lock()
			if _, ok := h.clients[client]; ok {
				delete(h.clients, client)
				client.Conn.Close()
			}
			h.mu.Unlock()
			log.Printf("WebSocket client disconnected: %s", client.UserID)

		case message := <-h.broadcast:
			h.mu.RLock()
			for client := range h.clients {
				if message.Channel == "" || client.Channel == message.Channel || client.Channel == "all" {
					data, err := json.Marshal(message)
					if err != nil {
						continue
					}
					if err := client.Conn.WriteMessage(websocket.TextMessage, data); err != nil {
						log.Printf("WebSocket write error: %v", err)
						client.Conn.Close()
						delete(h.clients, client)
					}
				}
			}
			h.mu.RUnlock()
		}
	}
}

func (h *Hub) Register(client *Client) {
	h.register <- client
}

func (h *Hub) Unregister(client *Client) {
	h.unregister <- client
}

func (h *Hub) BroadcastMessage(msgType, channel string, data interface{}) {
	h.broadcast <- Message{
		Type:    msgType,
		Channel: channel,
		Data:    data,
	}
}

func (h *Hub) BroadcastToAll(msgType string, data interface{}) {
	h.BroadcastMessage(msgType, "", data)
}
