package logger

import (
	"log"
	"os"
)

// New creates a structured logger with a prefix.
func New(prefix string) *log.Logger {
	return log.New(os.Stderr, prefix+" ", log.Ldate|log.Ltime|log.Lmsgprefix)
}
