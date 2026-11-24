package httpapi

import (
	"errors"
	"net/http"
	"strings"

	"m/internal/catalog"
)

func (h *Handler) productsList(w http.ResponseWriter, r *http.Request) {
	limit, offset, err := page(r)
	if err != nil {
		jsonError(w, http.StatusBadRequest, "invalid_pagination", err.Error())
		return
	}
	var categoryID *int32
	if value := r.URL.Query().Get("category_id"); value != "" {
		id, err := parseID(value)
		if err != nil {
			jsonError(w, http.StatusBadRequest, "invalid_category_id", err.Error())
			return
		}
		categoryID = &id
	}
	items, total, err := h.products.List(r.Context(), categoryID, r.URL.Query().Get("include_descendants") == "true", strings.TrimSpace(r.URL.Query().Get("search")), limit, offset)
	if err != nil {
		jsonError(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	jsonResponse(w, http.StatusOK, map[string]any{"data": items, "pagination": map[string]int{"page": offset/limit + 1, "limit": limit, "total": total}})
}

func (h *Handler) productCreate(w http.ResponseWriter, r *http.Request) {
	var product catalog.Product
	if !decode(w, r, &product) {
		return
	}
	if product.Name == "" {
		jsonError(w, http.StatusBadRequest, "validation_error", "name is required")
		return
	}
	created, err := h.products.Create(r.Context(), product)
	if err != nil {
		jsonError(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	jsonResponse(w, http.StatusCreated, created)
}

func (h *Handler) productGet(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	product, err := h.products.Get(r.Context(), id)
	if errors.Is(err, catalog.ErrNotFound) {
		jsonError(w, http.StatusNotFound, "product_not_found", "product not found")
		return
	}
	if err != nil {
		jsonError(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	jsonResponse(w, http.StatusOK, product)
}

func (h *Handler) productPut(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var product catalog.Product
	if !decode(w, r, &product) {
		return
	}
	if product.Name == "" {
		jsonError(w, http.StatusBadRequest, "validation_error", "name is required")
		return
	}
	product.ID = id
	updated, err := h.products.Update(r.Context(), id, product)
	if errors.Is(err, catalog.ErrNotFound) {
		jsonError(w, http.StatusNotFound, "product_not_found", "product not found")
		return
	}
	if err != nil {
		jsonError(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	jsonResponse(w, http.StatusOK, updated)
}

func (h *Handler) productPatch(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var fields map[string]any
	if !decode(w, r, &fields) {
		return
	}
	product, err := h.products.Patch(r.Context(), id, fields)
	if errors.Is(err, catalog.ErrNotFound) {
		jsonError(w, http.StatusNotFound, "product_not_found", "product not found")
		return
	}
	if err != nil {
		jsonError(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	jsonResponse(w, http.StatusOK, product)
}

func (h *Handler) productDelete(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	err := h.products.Delete(r.Context(), id)
	if errors.Is(err, catalog.ErrNotFound) {
		jsonError(w, http.StatusNotFound, "product_not_found", "product not found")
		return
	}
	if err != nil {
		jsonError(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
