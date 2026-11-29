package main

import (
	"flag"
	"log/slog"
	"os"

	"m/internal/config"
	database "m/internal/db/postgres"
)

func main() {
	direction := flag.String("direction", "up", "migration direction: up or down")
	steps := flag.Int("steps", 1, "number of down migrations")
	flag.Parse()
	cfg, err := config.Load()
	if err != nil {
		slog.Error("load config", "err", err)
		os.Exit(1)
	}
	var migrationErr error
	if *direction == "down" {
		migrationErr = database.MigrateDown(cfg.DatabaseURL, "file://migrations", *steps)
	} else if *direction == "version" {
		version, dirty, err := database.MigrateVersion(cfg.DatabaseURL, "file://migrations")
		if err != nil {
			slog.Error("read migration version", "err", err)
			os.Exit(1)
		}
		slog.Info("migration version", "version", version, "dirty", dirty)
		return
	} else {
		migrationErr = database.Migrate(cfg.DatabaseURL, "file://migrations")
	}
	if migrationErr != nil {
		slog.Error("apply migrations", "err", migrationErr)
		os.Exit(1)
	}
	slog.Info("migrations applied")
}
