package main

import (
	"log"
	"url-shortener/internal/server"
)

func main() {
	srv := server.New(":8080")

	log.Println("Starting server on :8080")
	if err := srv.Start(); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}
