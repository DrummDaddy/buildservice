package config

import "os"

type Config struct {
	AppName  string
	AppPort  string
	DBPath   string
	LogLevel string
}

func Load() (*Config, error) {
	return &Config{
		AppName:  getEnv("APP_NAME", "BuildService"),
		AppPort:  getEnv("APP_PORT", ":8080"),
		DBPath:   getEnv("DB_PATH", "./buildservice.db"),
		LogLevel: getEnv("LOG_LEVEL", "INFO"),
	}, nil

}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
