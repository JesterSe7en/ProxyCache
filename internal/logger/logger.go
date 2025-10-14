// Package logger provides a logger for the application
package logger

import (
	"fmt"
	"log"
	"os"
	"time"
)

var (
	logger      *log.Logger
	fileToWrite *os.File // Move file handle to a global variable for proper closure handling
)

func InitLogger() error {
	year, month, day := time.Now().Date()
	logFilename := fmt.Sprintf("%04d-%02d-%02d.txt", year, month, day)

	// Check if log already exists, if not, create it
	if _, err := os.Stat(logFilename); os.IsNotExist(err) {
		fileToWrite, err = os.Create(logFilename) // Store file handle in a global var
		if err != nil {
			return fmt.Errorf("cannot create log file: %w", err)
		}
	} else {
		// Append to existing file
		fileToWrite, err = os.OpenFile(logFilename, os.O_APPEND|os.O_WRONLY, 0o644)
		if err != nil {
			return fmt.Errorf("cannot open log file: %w", err)
		}
	}

	// Initialize the logger with the file handle
	logger = log.New(fileToWrite, "", log.Ldate|log.Ltime)
	return nil
}

func CloseLogger() {
	// Ensure the file is closed when the program exits
	if fileToWrite != nil {
		fileToWrite.Close()
	}
}

// LogError logs non-fatal errors
func LogError(message string, err error) {
	logger.SetPrefix("ERROR: ")
	if err != nil {
		logger.Fatalf("%s: %v", message, err)
	} else {
		logger.Println(message)
	}
}

// LogWarn logs warnings
func LogWarn(message string) {
	logger.SetPrefix("WARN: ")
	logger.Println(message)
}

// LogInfo logs informational messages
func LogInfo(message string) {
	logger.SetPrefix("INFO: ")
	logger.Println(message)
}
