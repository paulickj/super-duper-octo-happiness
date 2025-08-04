package config

import (
	"os"
	"strings"
)

// Config holds the application configuration
type Config struct {
	ListenAddr string
	Debug      bool
}

// LoadConfig loads the configuration from environment variables
func LoadConfig() *Config {
	listenAddr := os.Getenv("LISTEN_ADDR")
	if listenAddr == "" {
		listenAddr = ":8080"
	}

	debug := strings.ToLower(os.Getenv("DEBUG")) == "true"

	return &Config{
		ListenAddr: listenAddr,
		Debug:      debug,
	}
}
