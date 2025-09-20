package main

import (
	"log"

	Server "chatroom/internal/server"
)

func main() {
	// Create a new Server listening on port 8080
	s := Server.New(":8080")

	// Print a message so we know the server is starting
	log.Println("Server starting on :8080")

	// Run the server. Run() blocks until the program exits or an error occurs
	if err := s.Run(); err != nil {
		log.Fatal(err) // If the server fails, print the error and stop
	}
}
