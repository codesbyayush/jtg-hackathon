package config

import "os"

type Config struct {
	HTTPAddr             string
	DatabaseURL          string
	QdrantURL            string
	GeminiAPIKey         string
	GeminiModel          string
	GeminiEmbeddingModel string
	EmbeddingDimensions  int
	RAGServiceURL        string
	KnowledgeAPIURL      string
}

func Load(serviceName string) Config {
	return Config{
		HTTPAddr:             env("HTTP_ADDR", defaultAddr(serviceName)),
		DatabaseURL:          env("DATABASE_URL", "postgres://postgres:postgres@localhost:5432/ai_sre?sslmode=disable"),
		QdrantURL:            env("QDRANT_URL", "http://localhost:6333"),
		GeminiAPIKey:         env("GEMINI_API_KEY", ""),
		GeminiModel:          env("GEMINI_MODEL", "gemini-1.5-flash"),
		GeminiEmbeddingModel: env("GEMINI_EMBEDDING_MODEL", "gemini-embedding-2"),
		EmbeddingDimensions:  envInt("EMBEDDING_DIMENSIONS", 768),
		RAGServiceURL:        env("RAG_SERVICE_URL", "http://localhost:8082"),
		KnowledgeAPIURL:      env("KNOWLEDGE_API_URL", "http://localhost:8086"),
	}
}

func env(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func envInt(key string, fallback int) int {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	var parsed int
	for _, r := range value {
		if r < '0' || r > '9' {
			return fallback
		}
		parsed = parsed*10 + int(r-'0')
	}
	if parsed <= 0 {
		return fallback
	}
	return parsed
}

func defaultAddr(serviceName string) string {
	switch serviceName {
	case "ingestion-service":
		return ":8081"
	case "rag-service":
		return ":8082"
	case "ai-service":
		return ":8083"
	case "knowledge-ingestion-service":
		return ":8084"
	case "embedding-rag-service":
		return ":8085"
	case "knowledge-api-service":
		return ":8086"
	default:
		return ":8080"
	}
}
