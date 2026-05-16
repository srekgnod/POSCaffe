package websocket

import (
	"log"

	"github.com/gofiber/fiber/v2"
	ws "github.com/gofiber/websocket/v2"
)

func WebSocketUpgrade(c *fiber.Ctx) error {
	if ws.IsWebSocketUpgrade(c) {
		c.Locals("allowed", true)
		return c.Next()
	}
	return fiber.ErrUpgradeRequired
}

func WebSocketHandler(hub *Hub) fiber.Handler {
	return ws.New(func(c *ws.Conn) {
		channel := c.Query("channel", "all")
		userID := c.Query("user_id", "anonymous")
		role := c.Query("role", "")

		client := &Client{
			Conn:    c,
			Channel: channel,
			UserID:  userID,
			Role:    role,
		}

		hub.Register(client)
		defer hub.Unregister(client)

		for {
			_, msg, err := c.ReadMessage()
			if err != nil {
				log.Printf("WebSocket read error: %v", err)
				break
			}
			log.Printf("WebSocket message from %s: %s", userID, string(msg))
		}
	})
}
