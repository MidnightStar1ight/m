package postgres

import (
	"encoding/csv"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
)

func TestSeedIntegrationRepeatable(t *testing.T) {
	ctx, pool := seedTestDB(t)
	dir := filepath.Join("..", "fixtures")
	for pass := 1; pass <= 2; pass++ {
		if err := Seed(ctx, pool, dir); err != nil {
			t.Fatalf("seed pass %d: %v", pass, err)
		}
		// Check all catalog and HO/SHD fixtures, including trigger-created rows.
		for _, table := range fixtureTables {
			data, err := os.ReadFile(filepath.Join(dir, table+".csv"))
			if err != nil {
				t.Fatal(err)
			}
			records, err := csv.NewReader(strings.NewReader(string(data))).ReadAll()
			if err != nil {
				t.Fatal(err)
			}
			var count int
			if err := pool.QueryRow(ctx, "SELECT count(*) FROM "+pgx.Identifier{table}.Sanitize()).Scan(&count); err != nil {
				t.Fatal(err)
			}
			want := len(records) - 1
			switch table {
			case "product":
				want += 26 // product_versions.csv creates one draft for each original product.
			case "product_parameter_value", "product__enum_value":
				want *= 2 // All existing values belong to the 26 copied products.
			}
			if count != want {
				t.Fatalf("%s: got %d rows, want %d", table, count, want)
			}
		}
		checks := []string{
			`SELECT count(*) = 3 AND bool_and(parent_id IS NULL) FROM ho_categories`,
			`SELECT array_agg(name ORDER BY category_id) = ARRAY['Закупка','Продажа','Списание']::varchar[] FROM ho_categories`,
			`SELECT count(*) = 5 AND count(*) FILTER (WHERE parent_id IS NULL) = 3 FROM shd_categories`,
			`SELECT count(*) = 2 FROM shd_categories WHERE parent_id = 1 AND name IN ('Поставщики','Покупатели')`,
			`SELECT array_agg(shd_id ORDER BY ho_id, role_id) IS NOT DISTINCT FROM ARRAY[2,1,1,3,NULL] FROM ho_role_assignment`,
			`SELECT category_id = 3 AND shd_id IS NULL FROM ho_role_assignment WHERE ho_id = 3 AND role_id = 5`,
			`SELECT operation_date = '2026-11-20T07:00:00Z'::timestamptz FROM ho WHERE ho_id = 1`,
			`SELECT count(*) = 0 FROM ho_role_assignment WHERE shd_id = 5`,
			`SELECT count(*) = 0 FROM ho_role_assignment a JOIN ho h USING (ho_id)
			 JOIN ho_class_role r USING (role_id) WHERE a.category_id <> h.category_id OR a.category_id <> r.category_id`,
		}
		for _, query := range checks {
			var ok bool
			if err := pool.QueryRow(ctx, query).Scan(&ok); err != nil {
				t.Fatal(err)
			}
			if !ok {
				t.Fatalf("fixture check failed: %s", query)
			}
		}
		checkLab5Seed(t, ctx, pool)
		checkLab6Seed(t, ctx, pool)
		// A subsequent run must reset IDs, remove added records and restore NULL actors.
		var id int
		if err := pool.QueryRow(ctx, `INSERT INTO ho(category_id,name,operation_date)
			VALUES (1,'Дополнительная закупка',now()) RETURNING ho_id`).Scan(&id); err != nil {
			t.Fatal(err)
		}
		if id != 4 {
			t.Fatalf("next HO ID = %d, want 4", id)
		}
		if _, err := pool.Exec(ctx, "SELECT set_ho_actor(3,5,4)"); err != nil {
			t.Fatal(err)
		}
	}
}

func TestSeedIntegrationRollback(t *testing.T) {
	ctx, pool := seedTestDB(t)
	if err := Seed(ctx, pool, filepath.Join("..", "fixtures")); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `UPDATE ho SET name = 'Сохранить операцию' WHERE ho_id = 1;
		UPDATE ei SET name = 'Сохранить каталог' WHERE ei_id = 1`); err != nil {
		t.Fatal(err)
	}
	cases := []struct{ name, file, content string }{
		{"unknown HO", "ho_role_assignment.csv", "ho_id,category_id,role_id,shd_id\n99,1,1,2\n"},
		{"wrong category", "ho_role_assignment.csv", "ho_id,category_id,role_id,shd_id\n1,2,1,2\n"},
		{"wrong role", "ho_role_assignment.csv", "ho_id,category_id,role_id,shd_id\n1,1,4,2\n"},
		{"unknown actor", "ho_role_assignment.csv", "ho_id,category_id,role_id,shd_id\n1,1,1,999\n"},
		{"duplicate assignment", "ho_role_assignment.csv", "ho_id,category_id,role_id,shd_id\n1,1,1,2\n1,1,1,3\n"},
		{"invalid CSV", "ho.csv", "category_id,name,operation_date\n1,missing date\n"},
		{"unknown table", "unexpected.csv", "name\nUnexpected\n"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := copyFixtures(t)
			if err := os.WriteFile(filepath.Join(dir, tc.file), []byte(tc.content), 0600); err != nil {
				t.Fatal(err)
			}
			if err := Seed(ctx, pool, dir); err == nil {
				t.Fatal("expected invalid fixture to fail")
			}
			var intact bool
			if err := pool.QueryRow(ctx, `SELECT
				(SELECT name FROM ho WHERE ho_id=1) = 'Сохранить операцию' AND
				(SELECT name FROM ei WHERE ei_id=1) = 'Сохранить каталог' AND
				(SELECT count(*) FROM ho_role_assignment) = 5 AND
				(SELECT shd_id FROM ho_role_assignment WHERE ho_id=1 AND role_id=1) = 2`).Scan(&intact); err != nil {
				t.Fatal(err)
			}
			if !intact {
				t.Fatal("failed seed changed previously committed data")
			}
		})
	}
}

func TestSeedEmptyDirectory(t *testing.T) {
	// An empty directory must fail before opening a transaction or resetting data.
	if err := Seed(t.Context(), nil, t.TempDir()); err == nil || !strings.Contains(err.Error(), "no CSV fixtures") {
		t.Fatalf("unexpected error: %v", err)
	}
}
