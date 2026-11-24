package categories

import (
	"errors"
	"net/http"

	"m/internal/catalog"
	"m/internal/httpapi/httpx"
)

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	v, err := h.store.List(r.Context())
	if err != nil {
		httpx.Error(w, 500, "internal_error", err.Error())
		return
	}
	httpx.JSON(w, 200, v)
}
func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	var c catalog.Category
	if !httpx.Decode(w, r, &c) {
		return
	}
	if c.Name == "" {
		httpx.Error(w, 400, "validation_error", "name is required")
		return
	}
	c, err := h.store.Create(r.Context(), c)
	h.writeCategoryError(w, c, err, 201)
}
func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.PathID(w, r)
	if !ok {
		return
	}
	c, err := h.store.Get(r.Context(), id)
	if errors.Is(err, catalog.ErrNotFound) {
		httpx.Error(w, 404, "category_not_found", "category not found")
		return
	}
	if err != nil {
		httpx.Error(w, 500, "internal_error", err.Error())
		return
	}
	httpx.JSON(w, 200, c)
}
func (h *Handler) Put(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.PathID(w, r)
	if !ok {
		return
	}
	var c catalog.Category
	if !httpx.Decode(w, r, &c) {
		return
	}
	if c.Name == "" {
		httpx.Error(w, 400, "validation_error", "name is required")
		return
	}
	c.ID = id
	c, err := h.store.Update(r.Context(), id, c)
	h.writeCategoryError(w, c, err, 200)
}
func (h *Handler) Patch(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.PathID(w, r)
	if !ok {
		return
	}
	var fields map[string]any
	if !httpx.Decode(w, r, &fields) {
		return
	}
	c, err := h.store.Patch(r.Context(), id, fields)
	h.writeCategoryError(w, c, err, 200)
}
func (h *Handler) writeCategoryError(w http.ResponseWriter, c catalog.Category, err error, status int) {
	if errors.Is(err, catalog.ErrNotFound) {
		httpx.Error(w, 404, "category_not_found", "category not found")
		return
	}
	if errors.Is(err, catalog.ErrConflict) {
		httpx.Error(w, 409, "category_conflict", "category name conflict or cyclic parent")
		return
	}
	if err != nil {
		httpx.Error(w, 500, "internal_error", err.Error())
		return
	}
	httpx.JSON(w, status, c)
}
func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.PathID(w, r)
	if !ok {
		return
	}
	err := h.store.Delete(r.Context(), id)
	if errors.Is(err, catalog.ErrNotFound) {
		httpx.Error(w, 404, "category_not_found", "category not found")
		return
	}
	if errors.Is(err, catalog.ErrConflict) {
		httpx.Error(w, 409, "category_has_children", "category has child categories")
		return
	}
	if err != nil {
		httpx.Error(w, 500, "internal_error", err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
func (h *Handler) Tree(w http.ResponseWriter, r *http.Request) {
	v, err := h.store.Tree(r.Context(), false)
	if err != nil {
		httpx.Error(w, 500, "internal_error", err.Error())
		return
	}
	httpx.JSON(w, 200, v)
}
func (h *Handler) CatalogTree(w http.ResponseWriter, r *http.Request) {
	v, err := h.store.Tree(r.Context(), true)
	if err != nil {
		httpx.Error(w, 500, "internal_error", err.Error())
		return
	}
	httpx.JSON(w, 200, v)
}
func (h *Handler) Descendants(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.PathID(w, r)
	if !ok {
		return
	}
	v, err := h.store.Descendants(r.Context(), id)
	if err != nil {
		httpx.Error(w, 500, "internal_error", err.Error())
		return
	}
	httpx.JSON(w, 200, v)
}
func (h *Handler) Ancestors(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.PathID(w, r)
	if !ok {
		return
	}
	v, err := h.store.Ancestors(r.Context(), id)
	if err != nil {
		httpx.Error(w, 500, "internal_error", err.Error())
		return
	}
	httpx.JSON(w, 200, v)
}
func (h *Handler) Products(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.PathID(w, r)
	if !ok {
		return
	}
	limit, offset, err := httpx.Pagination(r)
	if err != nil {
		httpx.Error(w, 400, "invalid_pagination", err.Error())
		return
	}
	v, total, err := h.products.List(r.Context(), &id, true, "", limit, offset)
	if err != nil {
		httpx.Error(w, 500, "internal_error", err.Error())
		return
	}
	httpx.JSON(w, 200, map[string]any{"data": v, "pagination": map[string]int{"page": offset/limit + 1, "limit": limit, "total": total}})
}
