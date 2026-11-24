package catalog

import (
	"context"

	"github.com/jackc/pgx/v5"
)

func (r *EnumValueRepository) List(ctx context.Context, enumID *int32, descendants bool, search string, limit, offset int) ([]EnumValue, int, error) {
	if limit < 1 || limit > 100 || offset < 0 || !validID(enumID) || (descendants && enumID == nil) {
		return nil, 0, invalid("invalid enum value query")
	}
	tx, err := r.db.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		return nil, 0, err
	}
	defer tx.Rollback(ctx)
	const filter = `WITH RECURSIVE enums(id) AS (
SELECT category_id FROM enum_categories WHERE category_id=$1
UNION
SELECT e.category_id FROM enum_categories e JOIN enums p ON e.parent_id=p.id WHERE $2
), filtered AS (
SELECT * FROM enum_value WHERE ($1::int IS NULL OR category_id IN (SELECT id FROM enums))
AND ($3='' OR name ILIKE '%'||$3||'%')
) `
	var total int
	if err = tx.QueryRow(ctx, filter+"SELECT COUNT(*) FROM filtered", enumID, descendants, search).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := tx.Query(ctx, filter+"SELECT "+enumValueColumns+" FROM filtered ORDER BY sort_order NULLS LAST,value_id LIMIT $4 OFFSET $5", enumID, descendants, search, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	result := make([]EnumValue, 0)
	for rows.Next() {
		v, err := scanEnumValue(rows)
		if err != nil {
			rows.Close()
			return nil, 0, err
		}
		result = append(result, v)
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
