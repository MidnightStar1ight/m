package catalog

import "context"

// Cycles returns paths containing a repeated category in the parent hierarchy.
func (r *CategoryRepository) Cycles(ctx context.Context) ([]CategoryCycle, error) {
	rows, err := r.db.Query(ctx, `WITH RECURSIVE walk(start_id,current_id,path,has_cycle) AS (
    SELECT category_id,category_id,ARRAY[category_id],false FROM product_categories
    UNION ALL
    SELECT w.start_id,c.parent_id,w.path||c.parent_id,c.parent_id=ANY(w.path)
    FROM walk w JOIN product_categories c ON c.category_id=w.current_id
    WHERE NOT w.has_cycle AND c.parent_id IS NOT NULL
) SELECT DISTINCT start_id,path FROM walk WHERE has_cycle`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var cycles []CategoryCycle
	for rows.Next() {
		var cycle CategoryCycle
		if err := rows.Scan(&cycle.StartID, &cycle.Path); err != nil {
			return nil, err
		}
		cycles = append(cycles, cycle)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return cycles, nil
}
