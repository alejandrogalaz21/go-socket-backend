package main

import (
	"log"
	"net/http"

	"go-socket-backend/socket"
)

func main() {
	hub := socket.NewHub()
	go hub.Run()

	http.HandleFunc("/ws", func(w http.ResponseWriter, r *http.Request) {
		socket.ServeWS(hub, w, r)
	})

	log.Println("🟢 WebSocket server running on :3330")
	log.Fatal(http.ListenAndServe(":3330", nil))
}
