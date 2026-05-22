package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"

	"ai-sre-platform/db/sqlc"
	"ai-sre-platform/pkg/config"
	"ai-sre-platform/pkg/llm"
	"ai-sre-platform/pkg/vector"
	"ai-sre-platform/services/ingestion-service/internal/adapters/connectors"
	dbadapter "ai-sre-platform/services/ingestion-service/internal/adapters/db"
	"ai-sre-platform/services/ingestion-service/internal/app"
	httpadapter "ai-sre-platform/services/ingestion-service/internal/ports/http"
	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	ctx := context.Background()
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	cfg := config.Load("ingestion-service")

	pool, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		logger.Error("init db", "error", err)
		os.Exit(1)
	}
	defer pool.Close()

	queries := sqlc.New(pool)
	_ = vector.NewQdrantStore(cfg.QdrantURL)
	_ = llm.NewGeminiProvider(cfg.GeminiAPIKey, cfg.GeminiModel)

	svc := app.NewService(
		dbadapter.NewIncidentRepository(queries),
		dbadapter.NewDocumentRepository(queries),
		connectors.NewLogEmbeddingQueue(logger),
		connectors.NewLogSignalPublisher(logger),
	)
	server := &http.Server{Addr: cfg.HTTPAddr, Handler: httpadapter.NewHandler(svc).Routes()}

	logger.Info("starting ingestion-service", "addr", cfg.HTTPAddr)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		logger.Error("http server failed", "error", err)
		os.Exit(1)
	}
}
