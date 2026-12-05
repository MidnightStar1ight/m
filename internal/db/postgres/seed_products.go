package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
)

// CSV сначала попадает во временную таблицу: обычный COPY не может загрузить
// состав, пока компоненты не зафиксированы. Триггеры при загрузке не отключаются.
func loadProductCompositions(ctx context.Context, tx pgx.Tx, path string) error {
	if _, err := tx.Exec(ctx, `CREATE TEMP TABLE seed_product_specification (
		product_id INT NOT NULL,
		component_id INT NOT NULL,
		quantity NUMERIC(20,6) NOT NULL CHECK (quantity > 0 AND quantity < 'Infinity'::numeric),
		for_quantity NUMERIC(20,6) NOT NULL DEFAULT 1 CHECK (for_quantity > 0 AND for_quantity < 'Infinity'::numeric),
		ei_id INT NOT NULL,
		PRIMARY KEY (product_id, component_id), CHECK (product_id <> component_id)
	) ON COMMIT DROP`); err != nil {
		return err
	}
	if path != "" {
		if err := copyCSV(ctx, tx, path, "seed_product_specification"); err != nil {
			return err
		}
	}
	// PostgreSQL запрещает FK из временной таблицы в постоянную. Проверяем
	// ссылки до обхода, чтобы неизвестный родитель не остался необработанным.
	var missing bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS (
		SELECT 1 FROM seed_product_specification s
		LEFT JOIN product p ON p.product_id=s.product_id
		LEFT JOIN product c ON c.product_id=s.component_id
		LEFT JOIN ei u ON u.ei_id=s.ei_id
		WHERE p.product_id IS NULL OR c.product_id IS NULL OR u.ei_id IS NULL
	)`).Scan(&missing); err != nil {
		return err
	}
	if missing {
		return fmt.Errorf("composition references an unknown product, component or unit")
	}
	for {
		rows, err := tx.Query(ctx, `SELECT p.product_id FROM product p
			WHERE p.frozen_at IS NULL AND NOT EXISTS (
				SELECT 1 FROM seed_product_specification s JOIN product c ON c.product_id=s.component_id
				WHERE s.product_id=p.product_id AND c.frozen_at IS NULL
			) AND NOT EXISTS (
				SELECT 1 FROM seed_operation_input r JOIN product c ON c.product_id=r.input_product_id
				WHERE r.output_product_id=p.product_id AND r.input_product_id<>p.product_id
				AND c.frozen_at IS NULL
			) ORDER BY p.product_id`)
		if err != nil {
			return err
		}
		ids, err := pgx.CollectRows(rows, pgx.RowTo[int32])
		if err != nil {
			return err
		}
		if len(ids) == 0 {
			var remaining int
			if err := tx.QueryRow(ctx, "SELECT count(*) FROM product WHERE frozen_at IS NULL").Scan(&remaining); err != nil {
				return err
			}
			if remaining != 0 {
				return fmt.Errorf("cyclic composition/route dependencies: %d products cannot be frozen", remaining)
			}
			return nil
		}
		for _, id := range ids {
			if _, err := tx.Exec(ctx, `INSERT INTO product_specification(product_id,component_id,quantity,for_quantity,ei_id)
				SELECT product_id,component_id,quantity,for_quantity,ei_id FROM seed_product_specification
				WHERE product_id=$1 ORDER BY component_id`, id); err != nil {
				return fmt.Errorf("composition of product %d: %w", id, err)
			}
			if err := loadProductRoute(ctx, tx, id); err != nil {
				return fmt.Errorf("route of product %d: %w", id, err)
			}
			if _, err := tx.Exec(ctx, "SELECT freeze_product($1)", id); err != nil {
				return fmt.Errorf("freeze product %d: %w", id, err)
			}
		}
	}
}

// product_versions.csv — инструкции, а не копия таблицы product. Для каждой
// исходной записи создаётся один черновик. Необязательная пара component_id/quantity
// меняет количество одной уже скопированной позиции, сохраняя её ЕИ и for_quantity.
func loadProductVersions(ctx context.Context, tx pgx.Tx, path string, hasRoutes bool) error {
	if _, err := tx.Exec(ctx, `CREATE TEMP TABLE seed_product_versions (
		source_product_id INT PRIMARY KEY,
		change_description TEXT NOT NULL CHECK (btrim(change_description) <> ''),
		description TEXT,
		component_id INT,
		quantity NUMERIC(20,6) CHECK (quantity > 0 AND quantity < 'Infinity'::numeric),
		CHECK ((component_id IS NULL) = (quantity IS NULL))
	) ON COMMIT DROP`); err != nil {
		return err
	}
	if err := copyCSV(ctx, tx, path, "seed_product_versions"); err != nil {
		return err
	}
	rows, err := tx.Query(ctx, "SELECT source_product_id FROM seed_product_versions ORDER BY source_product_id")
	if err != nil {
		return err
	}
	ids, err := pgx.CollectRows(rows, pgx.RowTo[int32])
	if err != nil {
		return err
	}
	for _, source := range ids {
		var id int32
		if err := tx.QueryRow(ctx, `SELECT register_change(source_product_id,change_description)
			FROM seed_product_versions WHERE source_product_id=$1`, source).Scan(&id); err != nil {
			return fmt.Errorf("version of product %d: %w", source, err)
		}
		if _, err := tx.Exec(ctx, `UPDATE product p SET description=v.description
			FROM seed_product_versions v WHERE p.product_id=$1 AND v.source_product_id=$2
			AND v.description IS NOT NULL`, id, source); err != nil {
			return err
		}
		result, err := tx.Exec(ctx, `UPDATE product_specification s SET quantity=v.quantity
			FROM seed_product_versions v WHERE v.source_product_id=$1 AND s.product_id=$2
			AND s.component_id=v.component_id`, source, id)
		if err != nil {
			return err
		}
		var hasChange bool
		if err := tx.QueryRow(ctx, "SELECT component_id IS NOT NULL FROM seed_product_versions WHERE source_product_id=$1", source).Scan(&hasChange); err != nil {
			return err
		}
		if hasChange && result.RowsAffected() != 1 {
			return fmt.Errorf("version of product %d: component is absent from the copied composition", source)
		}
		// Только инструкция фикстуры: явная замена количества в BOM и одном входе
		// скопированного маршрута. Общей автоматической синхронизации BOM/ТМ нет.
		if hasChange && hasRoutes {
			result, err := tx.Exec(ctx, `UPDATE operation_input e SET quantity=v.quantity
				FROM tm o, tm i, seed_product_versions v
				WHERE v.source_product_id=$1 AND o.product_id=$2
				AND e.output_tm_id=o.tm_id AND e.input_tm_id=i.tm_id
				AND i.product_id=v.component_id`, source, id)
			if err != nil {
				return err
			}
			if result.RowsAffected() != 1 {
				return fmt.Errorf("version of product %d: expected exactly one route input for component override", source)
			}
		}
	}
	return nil
}
