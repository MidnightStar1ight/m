package postgres

import (
	"context"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/jackc/pgx/v5/pgxpool"
)

func Open(ctx context.Context, url string) (*pgxpool.Pool, error) {
	pool, err := pgxpool.New(ctx, url)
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
