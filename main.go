package main

import (
	"log"

	"groupie-tracker/internal/server"
)

func main() {
	log.Println("Server started at http://localhost:8080")
	if err := server.Start(); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
