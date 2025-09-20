package message

import (
	"time"
)

// Message represents a single chat message in the system.
type Message struct {
	Sender    string    // Who sent the message
	Content   string    // The actual text of the chat
	Timestamp time.Time // When the message was created
}

// New creates a new Message with the current timestamp.
func New(sender, content string) Message {
	return Message{
		Sender:    sender,
		Content:   content,
		Timestamp: time.Now(),
	}
}
