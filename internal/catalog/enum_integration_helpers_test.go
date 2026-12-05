package catalog_test

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"m/internal/catalog"
)

// Integration tests are opt-in and use a unique schema; they never reset public tables.
func enumTestDB(t *testing.T) (context.Context, *pgxpool.Pool) {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("set TEST_DATABASE_URL to run PostgreSQL integration tests")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	t.Cleanup(cancel)
	admin, err := pgxpool.New(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	schema := fmt.Sprintf("enum_api_test_%d", time.Now().UnixNano())
	quoted := pgx.Identifier{schema}.Sanitize()
	if _, err = admin.Exec(ctx, "CREATE SCHEMA "+quoted); err != nil {
		admin.Close()
		t.Fatal(err)
	}
	t.Cleanup(func() {
		cleanup, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if _, err := admin.Exec(cleanup, "DROP SCHEMA "+quoted+" CASCADE"); err != nil {
			t.Errorf("cleanup schema: %v", err)
		}
		admin.Close()
	})
	cfg, err := pgxpool.ParseConfig(url)
	if err != nil {
		t.Fatal(err)
	}
	cfg.ConnConfig.RuntimeParams["search_path"] = schema
	cfg.ConnConfig.RuntimeParams["lab6.qualification_category_id"] = "7"
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	paths, err := filepath.Glob(filepath.Join("..", "..", "migrations", "*.up.sql"))
	if err != nil {
		t.Fatal(err)
	}
	if len(paths) == 0 {
		t.Fatal("no migrations found")
	}
	for _, path := range paths {
		applyEnumMigration(t, ctx, pool, path)
	}
	return ctx, pool
}

func applyEnumMigration(t *testing.T, ctx context.Context, pool *pgxpool.Pool, path string) {
	t.Helper()
	sql, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = pool.Exec(ctx, string(sql)); err != nil {
		t.Fatalf("migration %s: %v", filepath.Base(path), err)
	}
}
func ref[T any](v T) *T { return &v }
func createEnum(t *testing.T, ctx context.Context, r *catalog.EnumRepository, name, kind string, parent *int32) catalog.Enum {
	t.Helper()
	v, err := r.Create(ctx, catalog.EnumInput{Name: name, EnumType: kind, ParentID: parent})
	if err != nil {
		t.Fatal(err)
	}
	return v
}
func createValue(t *testing.T, ctx context.Context, r *catalog.EnumValueRepository, id int32, name string) catalog.EnumValue {
	t.Helper()
	v, err := r.Create(ctx, catalog.EnumValueInput{Name: name, EnumID: &id, StringValue: ref(name)})
	if err != nil {
		t.Fatal(err)
	}
	return v
}
