package config

import "os"

type Config struct {
	HTTPAddr      string
	DatabaseURL   string
	QdrantURL     string
	GeminiAPIKey  string
	GeminiModel   string
	RAGServiceURL string
}

func Load(serviceName string) Config {
	return Config{
		HTTPAddr:      env("HTTP_ADDR", defaultAddr(serviceName)),
		DatabaseURL:   env("DATABASE_URL", "postgres://postgres:postgres@localhost:5432/ai_sre?sslmode=disable"),
		QdrantURL:     env("QDRANT_URL", "http://localhost:6333"),
		GeminiAPIKey:  env("GEMINI_API_KEY", ""),
		GeminiModel:   env("GEMINI_MODEL", "gemini-1.5-flash"),
		RAGServiceURL: env("RAG_SERVICE_URL", "http://localhost:8082"),
	}
}

func env(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func defaultAddr(serviceName string) string {
	switch serviceName {
	case "ingestion-service":
		return ":8081"
	case "rag-service":
		return ":8082"
	case "ai-service":
		return ":8083"
	default:
		return ":8080"
	}
}
