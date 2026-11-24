package database

import (
	"context"
	"encoding/csv"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/jackc/pgx/v5"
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

func Seed(ctx context.Context, pool *pgxpool.Pool, dir string) error {
	files, err := filepath.Glob(filepath.Join(dir, "*.csv"))
	if err != nil || len(files) == 0 {
		return fmt.Errorf("find fixtures: %w", err)
	}
	sort.Strings(files)
	tx, err := pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if _, err := tx.Exec(ctx, `TRUNCATE product_parameter_value, product__enum_value, product, class_parameter, enum_value, parameter_type, enum_categories, product_categories, ei RESTART IDENTITY CASCADE`); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, "SET CONSTRAINTS ALL DEFERRED"); err != nil {
		return err
	}
	for _, path := range files {
		if err := copyCSV(ctx, tx, path, strings.TrimSuffix(filepath.Base(path), ".csv")); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

func copyCSV(ctx context.Context, tx pgx.Tx, path, table string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	reader := csv.NewReader(f)
	header, err := reader.Read()
	f.Close()
	if err != nil {
		return err
	}
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()
	columns := make([]string, len(header))
	for i, column := range header {
		columns[i] = (pgx.Identifier{column}).Sanitize()
	}
	query := fmt.Sprintf("COPY %s (%s) FROM STDIN WITH (FORMAT csv, HEADER true, DELIMITER ',', NULL '')", (pgx.Identifier{table}).Sanitize(), strings.Join(columns, ", "))
	if _, err := tx.Conn().PgConn().CopyFrom(ctx, file, query); err != nil {
		return fmt.Errorf("copy %s: %w", table, err)
	}
	return nil
}
