package config

import "os"

type Config struct {
	DatabaseURL string
	Port        string
}

func Load() *Config {
	return &Config{
		DatabaseURL: getEnv("PRODUCT_DATABASE_URL", "postgres://postgres:postgres@localhost:5432/productdb?sslmode=disable"),
		Port:        getEnv("PRODUCT_SERVICE_PORT", "8081"),
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
