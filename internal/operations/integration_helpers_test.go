package operations_test

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	database "m/internal/db/postgres"
	"m/internal/httpapi"
	"m/internal/httpapi/testutil"
	"m/internal/operations"
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func integrationDB(t *testing.T) (context.Context, *pgxpool.Pool, http.Handler) {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("set TEST_DATABASE_URL for PostgreSQL integration tests")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	t.Cleanup(cancel)
	admin, err := pgxpool.New(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	schema := fmt.Sprintf("operations_test_%d", time.Now().UnixNano())
	quoted := pgx.Identifier{schema}.Sanitize()
	if _, err := admin.Exec(ctx, "CREATE SCHEMA "+quoted); err != nil {
		admin.Close()
		t.Fatal(err)
	}
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if _, err := admin.Exec(ctx, "DROP SCHEMA "+quoted+" CASCADE"); err != nil {
			t.Error(err)
		}
		admin.Close()
	})
	cfg, err := pgxpool.ParseConfig(url)
	if err != nil {
		t.Fatal(err)
	}
	cfg.ConnConfig.RuntimeParams["search_path"] = schema
	cfg.ConnConfig.RuntimeParams["lab6.qualification_category_id"] = "7"
	db, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(db.Close)
	paths, err := filepath.Glob("../../migrations/*.up.sql")
	if err != nil || len(paths) == 0 {
		t.Fatalf("migrations: %v", err)
	}
	for _, path := range paths {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := db.Exec(ctx, string(data)); err != nil {
			t.Fatalf("%s: %v", path, err)
		}
	}
	if err := database.Seed(ctx, db, "../db/fixtures"); err != nil {
		t.Fatal(err)
	}
	h := httpapi.NewHandler(httpapi.Dependencies{
		HO: operations.NewHORepository(db), SHD: operations.NewSHDRepository(db),
		HOCategories: operations.NewHOCategoryRepository(db), SHDCategories: operations.NewSHDCategoryRepository(db), HOClassRoles: operations.NewRoleRepository(db),
	})
	return ctx, db, h
}
func request[T any](t *testing.T, h http.Handler, method, path, body string, status int) T {
	t.Helper()
	w := testutil.Request(t, h, method, path, body, status)
	var v T
	if status != 204 {
		if err := json.Unmarshal(w.Body.Bytes(), &v); err != nil {
			t.Fatal(err)
		}
	}
	return v
}
func idPath(path string, id int32) string { return fmt.Sprintf("/api/v1/%s/%d", path, id) }
