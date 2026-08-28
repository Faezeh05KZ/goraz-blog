package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	DatabaseURL   string
	Port          string
	SessionSecret string
	UploadDir     string
}

func Load() Config {

	if err := godotenv.Load(); err != nil {
		log.Println(".env file not found; assuming environment variables are set elsewhere")
	}

	cfg := Config{
		DatabaseURL:   getEnv("DATABASE_URL", ""),
		Port:          getEnv("PORT", "8080"),
		SessionSecret: getEnv("SESSION_SECRET", ""),
		UploadDir:     getEnv("UPLOAD_DIR", "static/uploads"),
	}


	if cfg.DatabaseURL == "" {
		log.Fatal("Error: DATABASE_URL environment variable is not set. Copy .env.example and fill it in.")
	}
	if cfg.SessionSecret == "" {
		log.Fatal("Error: SESSION_SECRET environment variable is not set. Put a long random string in .env.")
	}

	return cfg
}


func getEnv(key, defaultValue string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return defaultValue
}

