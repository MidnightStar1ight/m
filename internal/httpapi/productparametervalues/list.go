package productparametervalues

import (
	"m/internal/catalog"
	"m/internal/httpapi/httpx"
	"net/http"
)

func (h *Handler) List(w http.ResponseWriter, r *http.Request)       { h.list(w, r, false) }
func (h *Handler) ForProduct(w http.ResponseWriter, r *http.Request) { h.list(w, r, true) }
func (h *Handler) list(w http.ResponseWriter, r *http.Request, nested bool) {
	limit, offset, err := httpx.Pagination(r)
	if err != nil {
		httpx.Error(w, 400, "invalid_pagination", err.Error())
		return
	}
	f := catalog.ProductParameterValueFilter{Limit: limit, Offset: offset}
	f.ProductID, err = httpx.OptionalID(r, "product_id")
	if err != nil {
		httpx.Error(w, 400, "invalid_query", err.Error())
		return
	}
	f.ClassID, err = httpx.OptionalID(r, "class_parameter_id")
	if err != nil {
		httpx.Error(w, 400, "invalid_query", err.Error())
		return
	}
	var values []catalog.ProductParameterValue
	var total int
	if nested {
		id, ok := httpx.PathID(w, r)
		if !ok {
			return
		}
		if f.ProductID != nil && *f.ProductID != id {
			httpx.Error(w, 400, "invalid_query", "query ID conflicts with path ID")
			return
		}
		values, total, err = h.store.ListForProduct(r.Context(), id, f)
	} else {
		values, total, err = h.store.List(r.Context(), f)
	}
	if err != nil {
		httpx.RepositoryError(w, err, "product_parameter_value")
		return
	}
	httpx.JSON(w, 200, map[string]any{"data": values, "pagination": map[string]int{"page": offset/limit + 1, "limit": limit, "total": total}})
}
