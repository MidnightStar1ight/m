package postgres

import (
	"context"
	"encoding/csv"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Порядок учитывает внешние ключи и триггеры: роли загружаются до ХО,
// а назначения участников — после автоматически созданных пустых назначений.
var fixtureTables = []string{
	"ei", "product_categories", "product", "enum_categories", "enum_value",
	"parameter_type", "class_parameter", "product__enum_value", "product_parameter_value",
	"ho_categories", "shd_categories", "shd", "ho_class_role", "ho", "ho_role_assignment",
	"operation_categories", "profession_categories", "grc_categories", "grc",
}

// Seed заменяет данные каталога и ХО/СХД фикстурами в одной транзакции.
// ID генерируются заново с 1, поэтому порядок строк в CSV определяет ссылки.
// Составы загружаются снизу вверх; product_versions.csv создаёт версии через register_change.
func Seed(ctx context.Context, pool *pgxpool.Pool, dir string) error {
	files, err := filepath.Glob(filepath.Join(dir, "*.csv"))
	if err != nil {
		return fmt.Errorf("find fixtures: %w", err)
	}
	if len(files) == 0 {
		return fmt.Errorf("no CSV fixtures found in %s", dir)
	}
	known := make(map[string]bool, len(fixtureTables))
	for _, table := range fixtureTables {
		known[table] = true
	}
	known["product_specification"] = true
	known["product_versions"] = true
	known["tm"] = true
	known["operation_input"] = true
	paths := make(map[string]string, len(files))
	for _, path := range files {
		table := strings.TrimSuffix(filepath.Base(path), ".csv")
		if !known[table] {
			return fmt.Errorf("unknown fixture table %q: add it to the loading order", table)
		}
		paths[table] = path
	}

	tx, err := pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(context.Background())
	if _, err := tx.Exec(ctx, `TRUNCATE
		operation_input, tm, grc, operation_categories, profession_categories, grc_categories,
		ho_role_assignment, ho, ho_class_role, shd, shd_categories, ho_categories,
		product_parameter_value, product__enum_value, product, class_parameter,
		enum_value, parameter_type, enum_categories, product_categories, ei
		RESTART IDENTITY CASCADE`); err != nil {
		return fmt.Errorf("reset fixture tables: %w", err)
	}
	if _, err := tx.Exec(ctx, "SET CONSTRAINTS ALL DEFERRED"); err != nil {
		return err
	}
	for _, table := range fixtureTables {
		path, ok := paths[table]
		if !ok {
			continue
		}
		if table == "ho_role_assignment" {
			err = loadHOAssignments(ctx, tx, path)
		} else {
			err = copyCSV(ctx, tx, path, table)
		}
		if err != nil {
			return fmt.Errorf("load fixture %s: %w", filepath.Base(path), err)
		}
	}
	hasRoutes, err := prepareRouteFixtures(ctx, tx, paths["tm"], paths["operation_input"])
	if err != nil {
		return fmt.Errorf("load route fixtures: %w", err)
	}
	if paths["product_specification"] != "" || paths["product_versions"] != "" || hasRoutes {
		if err := loadProductCompositions(ctx, tx, paths["product_specification"]); err != nil {
			return fmt.Errorf("load product_specification.csv: %w", err)
		}
	}
	if path := paths["product_versions"]; path != "" {
		if err := loadProductVersions(ctx, tx, path, hasRoutes); err != nil {
			return fmt.Errorf("load product_versions.csv: %w", err)
		}
	}
	return tx.Commit(ctx)
}

func loadHOAssignments(ctx context.Context, tx pgx.Tx, path string) error {
	// COPY напрямую в ho_role_assignment конфликтует со строками триггера.
	// Временная таблица проверяет формат и дубликаты, затем обновляется только shd_id.
	if _, err := tx.Exec(ctx, `CREATE TEMP TABLE seed_ho_role_assignment (
		ho_id INT NOT NULL, category_id INT NOT NULL, role_id INT NOT NULL, shd_id INT,
		PRIMARY KEY (ho_id, role_id)
	) ON COMMIT DROP`); err != nil {
		return err
	}
	if err := copyCSV(ctx, tx, path, "seed_ho_role_assignment"); err != nil {
		return err
	}
	var expected int64
	if err := tx.QueryRow(ctx, "SELECT count(*) FROM seed_ho_role_assignment").Scan(&expected); err != nil {
		return err
	}
	result, err := tx.Exec(ctx, `UPDATE ho_role_assignment AS a SET shd_id = f.shd_id
		FROM seed_ho_role_assignment AS f
		WHERE a.ho_id = f.ho_id AND a.category_id = f.category_id AND a.role_id = f.role_id`)
	if err != nil {
		return err
	}
	if result.RowsAffected() != expected {
		return fmt.Errorf("HO assignment fixture contains an unknown HO, role or mismatched category (matched %d of %d)", result.RowsAffected(), expected)
	}
	return nil
}

func copyCSV(ctx context.Context, tx pgx.Tx, path, table string) error {
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()
	header, err := csv.NewReader(file).Read()
	if err != nil {
		return err
	}
	if _, err := file.Seek(0, 0); err != nil {
		return err
	}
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
