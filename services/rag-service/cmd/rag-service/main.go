package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"

	"ai-sre-platform/db/sqlc"
	"ai-sre-platform/pkg/config"
	llmadapter "ai-sre-platform/services/rag-service/internal/adapters/llm"
	vectoradapter "ai-sre-platform/services/rag-service/internal/adapters/vector"
	"ai-sre-platform/services/rag-service/internal/app"
	httpadapter "ai-sre-platform/services/rag-service/internal/ports/http"

	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	ctx := context.Background()
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	cfg := config.Load("rag-service")

	pool, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		logger.Error("init db", "error", err)
		os.Exit(1)
	}
	defer pool.Close()

	_ = sqlc.New(pool)
	llmProvider := llmadapter.NewGeminiProvider(cfg.GeminiAPIKey, cfg.GeminiModel)
	vectorStore := vectoradapter.NewQdrantStore(cfg.QdrantURL)

	if err := vectorStore.EnsureCollection(ctx, "sre_knowledge", cfg.EmbeddingDimensions); err != nil {
		logger.Warn("ensure collection failed (may already exist)", "error", err)
	}

	svc := app.NewService(llmProvider, vectorStore)
	server := &http.Server{Addr: cfg.HTTPAddr, Handler: httpadapter.NewHandler(svc).Routes()}

	logger.Info("starting rag-service", "addr", cfg.HTTPAddr)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		logger.Error("http server failed", "error", err)
		os.Exit(1)
	}
}
