package logger

import (
	"fmt"
	"io"
	"log"
	"os"
)

// SetupLogger configures dual stdout + file logging for WalletBase.
func SetupLogger() (*os.File, error) {
	logDir := "storage/logs"
	logPath := logDir + "/app.log"

	if err := os.MkdirAll(logDir, 0755); err != nil {
		return nil, fmt.Errorf("create log directory %s: %w", logDir, err)
	}

	logFile, err := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return nil, fmt.Errorf("open log file %s: %w", logPath, err)
	}

	log.SetOutput(io.MultiWriter(os.Stdout, logFile))
	log.SetFlags(log.LstdFlags | log.Lshortfile)
	log.SetPrefix("[WALLET-BASE] ")
	log.Println("Logger initialized")

	return logFile, nil
}
