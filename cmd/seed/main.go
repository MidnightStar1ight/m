package main

import (
	"context"
	"log/slog"
	"os"

	"m/internal/config"
	database "m/internal/db/postgres"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		slog.Error("load config", "err", err)
		os.Exit(1)
	}
	pool, err := database.Open(context.Background(), cfg.DatabaseURL, cfg.QualificationCategoryID)
	if err != nil {
		slog.Error("open database", "err", err)
		os.Exit(1)
	}
	defer pool.Close()
	if err := database.Seed(context.Background(), pool, "internal/db/fixtures"); err != nil {
		slog.Error("seed database", "err", err)
		os.Exit(1)
	}
	slog.Info("database seeded")
}
