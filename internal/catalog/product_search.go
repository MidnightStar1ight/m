package catalog

import (
	"context"
	"fmt"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"strings"
)

type ProductSearchRepository struct{ db *pgxpool.Pool }

func NewProductSearchRepository(db *pgxpool.Pool) *ProductSearchRepository {
	return &ProductSearchRepository{db: db}
}

// Search ищет товары без изменения данных.
// Правила: фильтры соединяются AND; in означает OR внутри списка ID enum-значений.
// class_parameter_id всегда точный: наследование/специализации параметров не учитываются.
// include_descendants относится только к категориям товаров.
// int/real/date поддерживают eq, gt, gte, lt, lte, between (обе границы включены).
// string поддерживает eq (регистрозависимое) и contains (без учёта регистра, буквальная подстрока).
// enum поддерживает eq/in по ID значений разрешённого справочника.
// Дата — RFC3339 с часовым поясом. Пропущенный параметр не удовлетворяет условию.
// Старые строки с class_id=NULL не участвуют в фильтрах; товары без фильтров видны как обычно.
// Неверный тип/оператор/ID параметра — ErrInvalid (HTTP 400).
// Каждый товар возвращается один раз; total считается после фильтрации, до пагинации.
// Сортировка — product_id ASC; page=1, limit=20 по умолчанию, максимум 100.
func (r *ProductSearchRepository) Search(ctx context.Context, input ProductSearchInput) ([]Product, int, error) {
	if err := input.Validate(); err != nil {
		return nil, 0, err
	}
	limit, offset, _ := input.Pagination()
	tx, err := r.db.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		return nil, 0, err
	}
	defer tx.Rollback(ctx)
	args := []any{input.CategoryID, input.IncludeDescendants, strings.TrimSpace(input.Search)}
	conditions := []string{"($1::int IS NULL OR p.category_id IN (SELECT id FROM cats))", "($3='' OR p.name ILIKE '%'||$3||'%')"}
	for _, f := range input.Filters {
		c, err := scanClassParameter(tx.QueryRow(ctx, "SELECT "+classparametersColumns+" FROM class_parameter WHERE class_id=$1", f.ClassID))
		if err != nil {
			if err == ErrNotFound {
				return nil, 0, invalid("unknown class_parameter_id")
			}
			return nil, 0, err
		}
		var kind string
		if err = tx.QueryRow(ctx, "SELECT COALESCE(parameter_type,'') FROM parameter_type WHERE parameter_id=$1", c.ParameterID).Scan(&kind); err != nil {
			if err == pgx.ErrNoRows {
				return nil, 0, invalid("parameter has no valid type")
			}
			return nil, 0, err
		}
		expression, err := productFilterSQL(ctx, tx, f, kind, c.EnumID, &args)
		if err != nil {
			return nil, 0, err
		}
		args = append(args, f.ClassID)
		conditions = append(conditions, fmt.Sprintf("EXISTS(SELECT 1 FROM product_parameter_value v WHERE v.product_id=p.product_id AND v.class_id=$%d AND %s)", len(args), expression))
	}
	prefix := "WITH RECURSIVE cats(id) AS (SELECT category_id FROM product_categories WHERE category_id=$1 UNION SELECT c.category_id FROM product_categories c JOIN cats t ON c.parent_id=t.id WHERE $2) "
	where := strings.Join(conditions, " AND ")
	var total int
	if err = tx.QueryRow(ctx, prefix+"SELECT COUNT(*) FROM product p WHERE "+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	n := len(args)
	args = append(args, limit, offset)
	rows, err := tx.Query(ctx, prefix+"SELECT p.product_id,p.name,COALESCE(p.short_name,''),COALESCE(p.description,''),p.category_id FROM product p WHERE "+where+fmt.Sprintf(" ORDER BY p.product_id LIMIT $%d OFFSET $%d", n+1, n+2), args...)
	if err != nil {
		return nil, 0, err
	}
	result := make([]Product, 0)
	for rows.Next() {
		var p Product
		if err = rows.Scan(&p.ID, &p.Name, &p.ShortName, &p.Description, &p.CategoryID); err != nil {
			rows.Close()
			return nil, 0, err
		}
		result = append(result, p)
	}
	rows.Close()
	if err = rows.Err(); err != nil {
		return nil, 0, err
	}
	if err = tx.Commit(ctx); err != nil {
		return nil, 0, err
	}
	return result, total, nil
}
