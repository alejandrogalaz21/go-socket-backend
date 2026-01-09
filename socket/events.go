// ./socket/events.go
// Event routing
package socket

import (
	"encoding/json"
	"log"

	"go-socket-backend/pkg/message"
)

func HandleEvent(c *Client, raw []byte) {
	var msg message.Message

	if err := json.Unmarshal(raw, &msg); err != nil {
		log.Println("invalid message:", err)
		return
	}

	switch msg.Event {
	case "ping":
		response, _ := json.Marshal(message.Message{
			Event:   "pong",
			Payload: "ok",
		})
		c.send <- response

	case "broadcast":
		c.hub.broadcast <- raw

	default:
		log.Println("unknown event:", msg.Event)
	}
}
