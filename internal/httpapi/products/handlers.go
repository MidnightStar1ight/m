package products

import (
	"errors"
	"net/http"
	"strings"

	"m/internal/catalog"
	"m/internal/httpapi/httpx"
)

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	limit, offset, err := httpx.Pagination(r)
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid_pagination", err.Error())
		return
	}
	var categoryID *int32
	if value := r.URL.Query().Get("category_id"); value != "" {
		id, err := httpx.ParseID(value)
		if err != nil {
			httpx.Error(w, http.StatusBadRequest, "invalid_category_id", err.Error())
			return
		}
		categoryID = &id
	}
	items, total, err := h.store.List(r.Context(), categoryID, r.URL.Query().Get("include_descendants") == "true", strings.TrimSpace(r.URL.Query().Get("search")), limit, offset)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"data": items, "pagination": map[string]int{"page": offset/limit + 1, "limit": limit, "total": total}})
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	var product catalog.Product
	if !httpx.Decode(w, r, &product) {
		return
	}
	if product.Name == "" {
		httpx.Error(w, http.StatusBadRequest, "validation_error", "name is required")
		return
	}
	created, err := h.store.Create(r.Context(), product)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	httpx.JSON(w, http.StatusCreated, created)
}

func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.PathID(w, r)
	if !ok {
		return
	}
	product, err := h.store.Get(r.Context(), id)
	if errors.Is(err, catalog.ErrNotFound) {
		httpx.Error(w, http.StatusNotFound, "product_not_found", "product not found")
		return
	}
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	httpx.JSON(w, http.StatusOK, product)
}

func (h *Handler) Put(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.PathID(w, r)
	if !ok {
		return
	}
	var product catalog.Product
	if !httpx.Decode(w, r, &product) {
		return
	}
	if product.Name == "" {
		httpx.Error(w, http.StatusBadRequest, "validation_error", "name is required")
		return
	}
	product.ID = id
	updated, err := h.store.Update(r.Context(), id, product)
	if errors.Is(err, catalog.ErrNotFound) {
		httpx.Error(w, http.StatusNotFound, "product_not_found", "product not found")
		return
	}
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	httpx.JSON(w, http.StatusOK, updated)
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
	product, err := h.store.Patch(r.Context(), id, fields)
	if errors.Is(err, catalog.ErrNotFound) {
		httpx.Error(w, http.StatusNotFound, "product_not_found", "product not found")
		return
	}
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	httpx.JSON(w, http.StatusOK, product)
}

func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.PathID(w, r)
	if !ok {
		return
	}
	err := h.store.Delete(r.Context(), id)
	if errors.Is(err, catalog.ErrNotFound) {
		httpx.Error(w, http.StatusNotFound, "product_not_found", "product not found")
		return
	}
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal_error", err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
