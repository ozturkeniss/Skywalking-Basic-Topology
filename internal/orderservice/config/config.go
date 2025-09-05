package config

import "os"

type Config struct {
	DatabaseURL       string
	Port              string
	UserServiceURL    string
	ProductServiceURL string
}

func Load() *Config {
	return &Config{
		DatabaseURL:       getEnv("ORDER_DATABASE_URL", "postgres://postgres:postgres@localhost:5432/orderdb?sslmode=disable"),
		Port:              getEnv("ORDER_SERVICE_PORT", "8082"),
		UserServiceURL:    getEnv("USER_SERVICE_URL", "http://localhost:8080"),
		ProductServiceURL: getEnv("PRODUCT_SERVICE_URL", "http://localhost:8081"),
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
