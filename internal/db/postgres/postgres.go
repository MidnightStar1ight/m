package postgres

import (
	"context"
	"fmt"
	"strconv"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/jackc/pgx/v5/pgxpool"
)

func Open(ctx context.Context, url string, qualificationCategoryID int) (*pgxpool.Pool, error) {
	if qualificationCategoryID <= 0 || int64(qualificationCategoryID) > 2147483647 {
		return nil, fmt.Errorf("qualification category ID must be a positive int32")
	}
	cfg, err := pgxpool.ParseConfig(url)
	if err != nil {
		return nil, err
	}
	cfg.ConnConfig.RuntimeParams["lab6.qualification_category_id"] = strconv.Itoa(qualificationCategoryID)
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, err
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, err
	}
	return pool, nil
}

func Migrate(url, source string) error {
	m, err := migrate.New(source, url)
	if err != nil {
		return err
	}
	defer m.Close()
	err = m.Up()
	if err == migrate.ErrNoChange {
		return nil
	}
	return err
}

func MigrateDown(url, source string, steps int) error {
	m, err := migrate.New(source, url)
	if err != nil {
		return err
	}
	defer m.Close()
	return m.Steps(-steps)
}

func MigrateVersion(url, source string) (uint, bool, error) {
	m, err := migrate.New(source, url)
	if err != nil {
		return 0, false, err
	}
	defer m.Close()
	return m.Version()
}
