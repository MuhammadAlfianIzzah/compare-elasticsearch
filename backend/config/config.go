package config

import (
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	AppPort              string
	DatabaseURL          string
	ElasticsearchURL     string
	ElasticsearchUsername string
	ElasticsearchPassword string
	ElasticsearchIndex   string
}

func Load() *Config {
	_ = godotenv.Load()

	return &Config{
		AppPort:              getEnv("APP_PORT", "8080"),
		DatabaseURL:          getEnv("DATABASE_URL", "postgres://postgres:postgres@localhost:5432/product_benchmark?sslmode=disable"),
		ElasticsearchURL:     getEnv("ELASTICSEARCH_URL", "http://localhost:9200"),
		ElasticsearchUsername: getEnv("ELASTICSEARCH_USERNAME", ""),
		ElasticsearchPassword: getEnv("ELASTICSEARCH_PASSWORD", ""),
		ElasticsearchIndex:   getEnv("ELASTICSEARCH_INDEX_PRODUCTS", "products"),
	}
}

func getEnv(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
}
