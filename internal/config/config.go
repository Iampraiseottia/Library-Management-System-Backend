package config

import (
    "os"
    "github.com/joho/godotenv"
)

type Config struct {
    DatabaseURL string
    Port        string
}

func Load() (*Config, error) {
    godotenv.Load()
    
    return &Config{
        DatabaseURL: os.Getenv("DATABASE_URL"),
        Port:        getEnv("PORT", "8080"),
    }, nil
}

func getEnv(key, fallback string) string {
    if value := os.Getenv(key); value != "" {
        return value
    }
    return fallback
}