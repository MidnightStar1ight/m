package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"m/internal/catalog"
	"m/internal/config"
	database "m/internal/db/postgres"
	"m/internal/httpapi"
	"m/internal/operations"
	"m/internal/technology"
)

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	slog.SetDefault(logger)

	cfg, err := config.Load()
	if err != nil {
		logger.Error("load config", "err", err)
		os.Exit(1)
	}

	ctx := context.Background()
	pool, err := database.Open(ctx, cfg.DatabaseURL, cfg.QualificationCategoryID)
	if err != nil {
		logger.Error("open database", "err", err)
		os.Exit(1)
	}
	defer pool.Close()

	products := catalog.NewProductRepository(pool)
	categories := catalog.NewCategoryRepository(pool)
	units := catalog.NewUnitRepository(pool)
	enums := catalog.NewEnumRepository(pool)
	enumValues := catalog.NewEnumValueRepository(pool)
	handler := httpapi.NewHandler(httpapi.Dependencies{
		Routes:                 technology.NewRouteRepository(pool),
		GRC:                    technology.NewGRCRepository(pool),
		OperationCategories:    technology.NewOperationCategoryRepository(pool),
		ProfessionCategories:   technology.NewProfessionCategoryRepository(pool),
		GRCCategories:          technology.NewGRCCategoryRepository(pool),
		Specifications:         catalog.NewSpecificationRepository(pool),
		HO:                     operations.NewHORepository(pool),
		SHD:                    operations.NewSHDRepository(pool),
		HOCategories:           operations.NewHOCategoryRepository(pool),
		SHDCategories:          operations.NewSHDCategoryRepository(pool),
		HOClassRoles:           operations.NewRoleRepository(pool),
		ParamTypes:             catalog.NewParamTypeRepository(pool),
		ClassParameters:        catalog.NewClassParameterRepository(pool),
		ProductParameterValues: catalog.NewProductParameterValueRepository(pool),
		ProductSearch:          catalog.NewProductSearchRepository(pool),
		Enums:                  enums,
		EnumValues:             enumValues,
		EnumValueLister:        enumValues,
		Products:               products,
		Categories:             categories,
		CategoryProducts:       products,
		Units:                  units,
		Health:                 pool,
		Diagnostics:            categories,
	})

	server := &http.Server{
		Addr:              cfg.HTTPAddress,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	serverErr := make(chan error, 1)
	go func() {
		logger.Info("api listening", "address", cfg.HTTPAddress)
		serverErr <- server.ListenAndServe()
	}()

	signalCtx, stop := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
	defer stop()
	select {
	case err := <-serverErr:
		if !errors.Is(err, http.ErrServerClosed) {
			logger.Error("api stopped unexpectedly", "err", err)
			os.Exit(1)
		}
	case <-signalCtx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := server.Shutdown(shutdownCtx); err != nil {
			logger.Error("shutdown api", "err", err)
			os.Exit(1)
		}
	}
}
