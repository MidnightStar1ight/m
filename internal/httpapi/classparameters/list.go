package classparameters

import (
	"m/internal/catalog"
	"m/internal/httpapi/httpx"
	"net/http"
)

func (h *Handler) List(w http.ResponseWriter, r *http.Request)        { h.list(w, r, false) }
func (h *Handler) ForCategory(w http.ResponseWriter, r *http.Request) { h.list(w, r, true) }
func (h *Handler) list(w http.ResponseWriter, r *http.Request, nested bool) {
	limit, offset, err := httpx.Pagination(r)
	if err != nil {
		httpx.Error(w, 400, "invalid_pagination", err.Error())
		return
	}
	f := catalog.ClassParameterFilter{Limit: limit, Offset: offset}
	f.CategoryID, err = httpx.OptionalID(r, "category_id")
	if err != nil {
		httpx.Error(w, 400, "invalid_query", err.Error())
		return
	}
	f.ParameterID, err = httpx.OptionalID(r, "parameter_id")
	if err != nil {
		httpx.Error(w, 400, "invalid_query", err.Error())
		return
	}
	if _, ok := r.URL.Query()["include_inherited"]; ok {
		httpx.Error(w, 400, "invalid_query", "inheritance is not enabled")
		return
	}
	f.Required, err = httpx.OptionalBool(r, "is_required")
	if err != nil {
		httpx.Error(w, 400, "invalid_query", err.Error())
		return
	}
	var values []catalog.ClassParameter
	var total int
	if nested {
		id, ok := httpx.PathID(w, r)
		if !ok {
			return
		}
		if f.CategoryID != nil && *f.CategoryID != id {
			httpx.Error(w, 400, "invalid_query", "query ID conflicts with path ID")
			return
		}
		values, total, err = h.store.ListForCategory(r.Context(), id, f)
	} else {
		values, total, err = h.store.List(r.Context(), f)
	}
	if err != nil {
		httpx.RepositoryError(w, err, "class_parameter")
		return
	}
	httpx.JSON(w, 200, map[string]any{"data": values, "pagination": map[string]int{"page": offset/limit + 1, "limit": limit, "total": total}})
}
