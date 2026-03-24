package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

// Config centralizes runtime variables for the backend service.
type Config struct {
	AppPort   string
	ClientURL string
}

// Load reads environment variables and provides defaults.
func Load() Config {
	if err := godotenv.Load(); err != nil {
		log.Printf("no .env file found, using system environment")
	}

	return Config{
		AppPort:   getEnv("APP_PORT", "8080"),
		ClientURL: getEnv("CLIENT_URL", "http://localhost:5173"),
	}
}

func getEnv(key, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}
