package socket

import (
	"log"
	"math/rand"
	"time"

	socketio "github.com/googollee/go-socket.io"
)

func RegisterSocketEvents(server *socketio.Server) {

	// 📨 message:send
	server.OnEvent("/", "message:send", func(s socketio.Conn, payload map[string]interface{}) {
		log.Println("📨 Message received:", payload)

		server.BroadcastToNamespace("/", "message", map[string]interface{}{
			"text": payload["text"],
			"from": s.ID(),
		})
	})

	// ⌨️ user:typing
	server.OnEvent("/", "user:typing", func(s socketio.Conn, data interface{}) {
		log.Println("⌨️ User typing:", data)
	})

	// 🔔 notification:send
	server.OnEvent("/", "notification:send", func(s socketio.Conn, payload NotificationPayload) {
		alert := Alert{
			ID:      generateAlertID(),
			Message: payload.Message,
			Title:   payload.Title,
			Type:    payload.Type,
		}

		if payload.TargetUserID != "" {
			server.BroadcastToRoom("/", payload.TargetUserID, "notification:receive", alert)
		} else if payload.Room != "" {
			server.BroadcastToRoom("/", payload.Room, "notification:receive", alert)
		} else {
			server.BroadcastToNamespace("/", "notification:receive", alert)
		}
	})

	// 🚪 room:join
	server.OnEvent("/", "room:join", func(s socketio.Conn, room string) {
		s.Join(room)
		log.Println("🚪 Joined room:", room)
	})

	// 🚶 room:leave
	server.OnEvent("/", "room:leave", func(s socketio.Conn, room string) {
		s.Leave(room)
		log.Println("🚶 Left room:", room)
	})
}

// Helpers
func generateAlertID() string {
	return time.Now().Format("20060102150405") + "-" + randString(6)
}

func randString(n int) string {
	letters := []rune("abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789")
	rand.Seed(time.Now().UnixNano())

	b := make([]rune, n)
	for i := range b {
		b[i] = letters[rand.Intn(len(letters))]
	}
	return string(b)
}
