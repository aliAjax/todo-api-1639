package config

import (
	"os"
	"strings"
)

const (
	defaultPort   = "8080"
	defaultDBPath = "data/todo.db"
)

type Config struct {
	Port   string
	DBPath string
}

func Load() Config {
	return Config{
		Port:   envOrDefault("PORT", defaultPort),
		DBPath: envOrDefault("DB_PATH", defaultDBPath),
	}
}

func envOrDefault(key, fallback string) string {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}
	return value
}
