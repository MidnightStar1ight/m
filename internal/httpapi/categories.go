package httpapi

import (
	"errors"
	"net/http"

	"m/internal/catalog"
)

func (h *Handler) categoriesList(w http.ResponseWriter, r *http.Request) {
	v, err := h.categories.List(r.Context())
	if err != nil {
		jsonError(w, 500, "internal_error", err.Error())
		return
	}
	jsonResponse(w, 200, v)
}
func (h *Handler) categoryCreate(w http.ResponseWriter, r *http.Request) {
	var c catalog.Category
	if !decode(w, r, &c) {
		return
	}
	if c.Name == "" {
		jsonError(w, 400, "validation_error", "name is required")
		return
	}
	c, err := h.categories.Create(r.Context(), c)
	h.writeCategoryError(w, c, err, 201)
}
func (h *Handler) categoryGet(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	c, err := h.categories.Get(r.Context(), id)
	if errors.Is(err, catalog.ErrNotFound) {
		jsonError(w, 404, "category_not_found", "category not found")
		return
	}
	if err != nil {
		jsonError(w, 500, "internal_error", err.Error())
		return
	}
	jsonResponse(w, 200, c)
}
func (h *Handler) categoryPut(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var c catalog.Category
	if !decode(w, r, &c) {
		return
	}
	if c.Name == "" {
		jsonError(w, 400, "validation_error", "name is required")
		return
	}
	c.ID = id
	c, err := h.categories.Update(r.Context(), id, c)
	h.writeCategoryError(w, c, err, 200)
}
func (h *Handler) categoryPatch(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var fields map[string]any
	if !decode(w, r, &fields) {
		return
	}
	c, err := h.categories.Patch(r.Context(), id, fields)
	h.writeCategoryError(w, c, err, 200)
}
func (h *Handler) writeCategoryError(w http.ResponseWriter, c catalog.Category, err error, status int) {
	if errors.Is(err, catalog.ErrNotFound) {
		jsonError(w, 404, "category_not_found", "category not found")
		return
	}
	if errors.Is(err, catalog.ErrConflict) {
		jsonError(w, 409, "category_conflict", "category name conflict or cyclic parent")
		return
	}
	if err != nil {
		jsonError(w, 500, "internal_error", err.Error())
		return
	}
	jsonResponse(w, status, c)
}
func (h *Handler) categoryDelete(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	err := h.categories.Delete(r.Context(), id)
	if errors.Is(err, catalog.ErrNotFound) {
		jsonError(w, 404, "category_not_found", "category not found")
		return
	}
	if errors.Is(err, catalog.ErrConflict) {
		jsonError(w, 409, "category_has_children", "category has child categories")
		return
	}
	if err != nil {
		jsonError(w, 500, "internal_error", err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
func (h *Handler) categoryTree(w http.ResponseWriter, r *http.Request) {
	v, err := h.categories.Tree(r.Context(), false)
	if err != nil {
		jsonError(w, 500, "internal_error", err.Error())
		return
	}
	jsonResponse(w, 200, v)
}
func (h *Handler) catalogTree(w http.ResponseWriter, r *http.Request) {
	v, err := h.categories.Tree(r.Context(), true)
	if err != nil {
		jsonError(w, 500, "internal_error", err.Error())
		return
	}
	jsonResponse(w, 200, v)
}
func (h *Handler) categoryDescendants(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	v, err := h.categories.Descendants(r.Context(), id)
	if err != nil {
		jsonError(w, 500, "internal_error", err.Error())
		return
	}
	jsonResponse(w, 200, v)
}
func (h *Handler) categoryAncestors(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	v, err := h.categories.Ancestors(r.Context(), id)
	if err != nil {
		jsonError(w, 500, "internal_error", err.Error())
		return
	}
	jsonResponse(w, 200, v)
}
func (h *Handler) categoryProducts(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	limit, offset, err := page(r)
	if err != nil {
		jsonError(w, 400, "invalid_pagination", err.Error())
		return
	}
	v, total, err := h.products.List(r.Context(), &id, true, "", limit, offset)
	if err != nil {
		jsonError(w, 500, "internal_error", err.Error())
		return
	}
	jsonResponse(w, 200, map[string]any{"data": v, "pagination": map[string]int{"page": offset/limit + 1, "limit": limit, "total": total}})
}
