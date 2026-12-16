package config

import (
	"os"
	"strings"
)

type Config struct {
	AppName  string
	AppPort  string
	DBPath   string
	DBDriver string
	LogLevel string
}

func Load() (*Config, error) {
	dbPath := getEnv("DB_PATH", "./buildservice.db")

	driver := "sqlite"
	if strings.HasPrefix(dbPath, "postgres://") {
		driver = "postgres"
	}

	return &Config{
		AppName:  getEnv("APP_NAME", "BuildService"),
		AppPort:  getEnv("APP_PORT", ":8080"),
		DBPath:   getEnv("DB_PATH", "./buildservice.db"),
		DBDriver: driver,
		LogLevel: getEnv("LOG_LEVEL", "INFO"),
	}, nil

}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
