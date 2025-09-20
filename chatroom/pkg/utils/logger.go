package utils

import (
	"fmt"
	"log"
	"os"
	"time"
)

// Logger wraps the standard library logger and adds levels + timestamps.
type Logger struct {
	logger *log.Logger
}

// New creates a new Logger that writes to standard output.
func New() *Logger {
	return &Logger{
		logger: log.New(os.Stdout, "", 0), // no prefix, we’ll add our own
	}
}

// Info logs informational messages.
func (l *Logger) Info(msg string) {
	l.logger.Println(formatLog("INFO", msg))
}

// Error logs error messages.
func (l *Logger) Error(msg string) {
	l.logger.Println(formatLog("ERROR", msg))
}

// Debug logs debug messages (for development).
func (l *Logger) Debug(msg string) {
	l.logger.Println(formatLog("DEBUG", msg))
}

// formatLog adds a timestamp and level before the message.
func formatLog(level, msg string) string {
	timestamp := time.Now().Format("2006-01-02 15:04:05")
	return fmt.Sprintf("[%s] [%s] %s", timestamp, level, msg)
}
