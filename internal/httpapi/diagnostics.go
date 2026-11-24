package httpapi

import "net/http"

func (h *Handler) categoryCycles(w http.ResponseWriter, r *http.Request) {
	var cycles []map[string]any
	rows, err := h.db.Query(r.Context(), `WITH RECURSIVE walk(start_id,current_id,path,has_cycle) AS (SELECT category_id,category_id,ARRAY[category_id],false FROM product_categories UNION ALL SELECT w.start_id,c.parent_id,w.path||c.parent_id,c.parent_id=ANY(w.path) FROM walk w JOIN product_categories c ON c.category_id=w.current_id WHERE NOT w.has_cycle AND c.parent_id IS NOT NULL) SELECT DISTINCT start_id,path FROM walk WHERE has_cycle`)
	if err != nil {
		jsonError(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	defer rows.Close()
	for rows.Next() {
		var id int32
		var path []int32
		if err := rows.Scan(&id, &path); err != nil {
			jsonError(w, 500, "internal_error", err.Error())
			return
		}
		cycles = append(cycles, map[string]any{"start_id": id, "path": path})
	}
	jsonResponse(w, http.StatusOK, map[string]any{"has_cycles": len(cycles) > 0, "cycles": cycles})
}
