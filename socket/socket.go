package socket

import (
	"log"

	socketio "github.com/googollee/go-socket.io"
)

var IO *socketio.Server

func InitSocket() *socketio.Server {
	server := socketio.NewServer(nil)
	IO = server

	// CONNECT
	server.OnConnect("/", func(s socketio.Conn) error {
		log.Println("🟢 Client connected:", s.ID())
		s.SetContext(nil)
		return nil
	})

	// DISCONNECT
	server.OnDisconnect("/", func(s socketio.Conn, reason string) {
		log.Println("🔴 Client disconnected:", s.ID(), reason)
	})

	// REGISTER EVENTS 👇
	RegisterSocketEvents(server)

	go func() {
		if err := server.Serve(); err != nil {
			log.Fatalf("Socket.IO error: %v\n", err)
		}
	}()

	return server
}
