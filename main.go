package main

import (
	"log"
	"net/http"

	"go-socket-backend/socket"
)

func main() {
	// Inicializar Socket.IO
	server := socket.InitSocket()

	// Endpoint requerido para Socket.IO
	http.Handle("/socket.io/", server)

	// Health check
	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"status":"ok"}`))
	})

	log.Println("🚀 Server running on port 3330")
	log.Fatal(http.ListenAndServe(":3330", nil))
}
