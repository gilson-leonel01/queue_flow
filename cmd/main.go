package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"

	"github.com/seu-usuario/queueflow/internal/platform/audit"
	"github.com/seu-usuario/queueflow/internal/platform/config"
	"github.com/seu-usuario/queueflow/internal/platform/database"
	"github.com/seu-usuario/queueflow/internal/platform/httpx"
	"github.com/seu-usuario/queueflow/internal/platform/migrate"
	serverpkg "github.com/seu-usuario/queueflow/internal/platform/server"
	"github.com/seu-usuario/queueflow/internal/queueflow"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	cfg, err := config.Load("QUEUEFLOW", "queueflow", ":8081", "./migrations/queueflow", "./api/queueflow/openapi.yaml")
	if err != nil {
		logger.Error("configuration failed", "error", err)
		os.Exit(1)
	}
	ctx := context.Background()
	postgres, err := database.OpenPostgres(ctx, cfg.PostgresDSN)
	if err != nil {
		logger.Error("postgres connection failed", "error", err)
		os.Exit(1)
	}
	mysql, err := database.OpenMySQL(ctx, cfg.MySQLDSN)
	if err != nil {
		_ = postgres.Close()
		logger.Error("mysql connection failed", "error", err)
		os.Exit(1)
	}
	if err := migrate.ApplyDirectory(ctx, postgres, filepath.Join(cfg.MigrationDir, "postgres")); err != nil {
		logger.Error("postgres migration failed", "error", err)
		os.Exit(1)
	}
	if err := migrate.ApplyDirectory(ctx, mysql, filepath.Join(cfg.MigrationDir, "mysql")); err != nil {
		logger.Error("mysql migration failed", "error", err)
		os.Exit(1)
	}
	publisher := audit.NewAsyncPublisher(logger, mysql, cfg.AuditBuffer)
	repository := queueflow.NewPostgresRepository(postgres)
	service := queueflow.NewService(repository, publisher)
	handler := queueflow.NewHandler(service)

	mux := http.NewServeMux()
	httpx.MountHealth(mux, postgres, mysql)
	httpx.MountSwagger(mux, cfg.OpenAPIFile)
	mux.Handle("/api/v1/", http.StripPrefix("/api/v1", handler.Routes()))

	srv := &http.Server{Addr: cfg.HTTPAddr, Handler: httpx.Wrap(mux, logger, cfg.WriteTimeout), ReadTimeout: cfg.ReadTimeout, WriteTimeout: cfg.WriteTimeout, IdleTimeout: cfg.IdleTimeout}
	cleanup := func() {
		publisher.Close()
		_ = mysql.Close()
		_ = postgres.Close()
	}
	if err := serverpkg.Run(logger, srv, cfg.ShutdownTimeout, cleanup); err != nil {
		logger.Error("server stopped with error", "error", err)
		os.Exit(1)
	}
}
