package main

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"os"
)

func main() {
	// Connect to the server at localhost:8080
	conn, err := net.Dial("tcp", "localhost:8080")
	if err != nil {
		log.Fatal("Unable to connect to server:", err)
	}
	defer conn.Close() // ensures the connection closes when main exits

	fmt.Println("Connected to chat server. Type messages and press Enter.")

	// Goroutine to read messages from the server
	go func() {
		reader := bufio.NewReader(conn)
		for {
			msg, err := reader.ReadString('\n')
			if err != nil {
				fmt.Println("Server disconnected.")
				os.Exit(0)
			}
			fmt.Print(msg) // print messages from server
		}
	}()

	// Main loop: read user input and send to server
	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		text := scanner.Text() + "\n"      // add newline for server to read
		_, err := conn.Write([]byte(text)) // send message to server
		if err != nil {
			fmt.Println("Error sending message:", err)
			break
		}
	}
}
