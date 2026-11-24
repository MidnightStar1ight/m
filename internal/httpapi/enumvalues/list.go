package enumvalues

import (
	"net/http"
	"strings"

	"m/internal/httpapi/httpx"
)

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	limit, offset, err := httpx.Pagination(r)
	if err != nil {
		httpx.Error(w, 400, "invalid_pagination", err.Error())
		return
	}
	var enumID *int32
	if raw, ok := r.URL.Query()["enum_id"]; ok {
		if len(raw) != 1 {
			httpx.Error(w, 400, "invalid_enum_id", "enum_id must be a single positive integer")
			return
		}
		id, err := httpx.ParseID(raw[0])
		if err != nil {
			httpx.Error(w, 400, "invalid_enum_id", err.Error())
			return
		}
		enumID = &id
	}
	descendants, err := httpx.BoolQuery(r, "include_descendants")
	if err != nil {
		httpx.Error(w, 400, "invalid_query", err.Error())
		return
	}
	if descendants && enumID == nil {
		httpx.Error(w, 400, "invalid_query", "include_descendants requires enum_id")
		return
	}
	values, total, err := h.store.List(r.Context(), enumID, descendants, strings.TrimSpace(r.URL.Query().Get("search")), limit, offset)
	if err != nil {
		httpx.RepositoryError(w, err, "enum_value")
		return
	}
	httpx.JSON(w, 200, map[string]any{"data": values, "pagination": map[string]int{"page": offset/limit + 1, "limit": limit, "total": total}})
}
