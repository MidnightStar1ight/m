package enums

import (
	"net/http"
	"strings"

	"m/internal/catalog"
	"m/internal/httpapi/httpx"
)

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	v, err := h.store.List(r.Context())
	if err != nil {
		httpx.RepositoryError(w, err, "enum")
		return
	}
	httpx.JSON(w, 200, v)
}
func (h *Handler) Tree(w http.ResponseWriter, r *http.Request) {
	v, err := h.store.Tree(r.Context())
	if err != nil {
		httpx.RepositoryError(w, err, "enum")
		return
	}
	httpx.JSON(w, 200, v)
}
func (h *Handler) Ancestors(w http.ResponseWriter, r *http.Request)   { h.hierarchy(w, r, true) }
func (h *Handler) Descendants(w http.ResponseWriter, r *http.Request) { h.hierarchy(w, r, false) }
func (h *Handler) hierarchy(w http.ResponseWriter, r *http.Request, ancestors bool) {
	id, ok := httpx.PathID(w, r)
	if !ok {
		return
	}
	var v []catalog.Enum
	var err error
	if ancestors {
		v, err = h.store.Ancestors(r.Context(), id)
	} else {
		v, err = h.store.Descendants(r.Context(), id)
	}
	if err != nil {
		httpx.RepositoryError(w, err, "enum")
		return
	}
	httpx.JSON(w, 200, v)
}
func (h *Handler) Values(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.PathID(w, r)
	if !ok {
		return
	}
	limit, offset, err := httpx.Pagination(r)
	if err != nil {
		httpx.Error(w, 400, "invalid_pagination", err.Error())
		return
	}
	descendants, err := httpx.BoolQuery(r, "include_descendants")
	if err != nil {
		httpx.Error(w, 400, "invalid_query", err.Error())
		return
	}
	if _, err = h.store.Get(r.Context(), id); err != nil {
		httpx.RepositoryError(w, err, "enum")
		return
	}
	values, total, err := h.values.List(r.Context(), &id, descendants, strings.TrimSpace(r.URL.Query().Get("search")), limit, offset)
	if err != nil {
		httpx.RepositoryError(w, err, "enum_value")
		return
	}
	httpx.JSON(w, 200, map[string]any{"data": values, "pagination": map[string]int{"page": offset/limit + 1, "limit": limit, "total": total}})
}
