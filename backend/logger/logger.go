package logger

import (
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"sync"
)

// Service manages local application logging to disk.
type Service struct {
	mu      sync.Mutex
	logPath string
	file    *os.File
}

// NewService initializes logging under UserConfigDir/DevBox/logs/devbox.log.
func NewService() (*Service, error) {
	configDir, err := os.UserConfigDir()
	if err != nil {
		configDir = "."
	}
	logDir := filepath.Join(configDir, "DevBox", "logs")
	if err := os.MkdirAll(logDir, 0o755); err != nil {
		return nil, fmt.Errorf("create log dir: %w", err)
	}

	logPath := filepath.Join(logDir, "devbox.log")
	f, err := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return nil, fmt.Errorf("open log file: %w", err)
	}

	log.SetOutput(io.MultiWriter(os.Stderr, f))
	log.SetFlags(log.LstdFlags | log.Lshortfile)
	log.Println("DevBox started")

	return &Service{logPath: logPath, file: f}, nil
}

// LogPath returns the path to the local log file.
func (s *Service) LogPath() string {
	return s.logPath
}

// Close closes the underlying log file handle.
func (s *Service) Close() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.file != nil {
		_ = s.file.Close()
		s.file = nil
	}
}
