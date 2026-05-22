package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"

	"ai-sre-platform/db/sqlc"
	"ai-sre-platform/pkg/config"
	dbadapter "ai-sre-platform/services/ai-service/internal/adapters/db"
	guardrailsadapter "ai-sre-platform/services/ai-service/internal/adapters/guardrails"
	llmadapter "ai-sre-platform/services/ai-service/internal/adapters/llm"
	"ai-sre-platform/services/ai-service/internal/adapters/rag"
	toolsadapter "ai-sre-platform/services/ai-service/internal/adapters/tools"
	"ai-sre-platform/services/ai-service/internal/app"
	httpadapter "ai-sre-platform/services/ai-service/internal/ports/http"
	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	ctx := context.Background()
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	cfg := config.Load("ai-service")

	pool, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		logger.Error("init db", "error", err)
		os.Exit(1)
	}
	defer pool.Close()

	queries := sqlc.New(pool)
	svc := app.NewService(
		dbadapter.NewIncidentRepository(queries),
		rag.NewClient(cfg.RAGServiceURL),
		llmadapter.NewGeminiProvider(cfg.GeminiAPIKey, cfg.GeminiModel),
		toolsadapter.NewDefaultRegistry(),
		guardrailsadapter.NewStaticPolicy(),
	)
	server := &http.Server{Addr: cfg.HTTPAddr, Handler: httpadapter.NewHandler(svc).Routes()}

	logger.Info("starting ai-service", "addr", cfg.HTTPAddr)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		logger.Error("http server failed", "error", err)
		os.Exit(1)
	}
}
