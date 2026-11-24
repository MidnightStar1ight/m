package units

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
	var u catalog.Unit
	if !httpx.Decode(w, r, &u) {
		return
	}
	if u.Name == "" {
		httpx.Error(w, 400, "validation_error", "name is required")
		return
	}
	u, err := h.store.Create(r.Context(), u)
	if err != nil {
		httpx.Error(w, 500, "internal_error", err.Error())
		return
	}
	httpx.JSON(w, 201, u)
}
func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.PathID(w, r)
	if !ok {
		return
	}
	u, err := h.store.Get(r.Context(), id)
	if errors.Is(err, catalog.ErrNotFound) {
		httpx.Error(w, 404, "unit_not_found", "unit not found")
		return
	}
	if err != nil {
		httpx.Error(w, 500, "internal_error", err.Error())
		return
	}
	httpx.JSON(w, 200, u)
}
func (h *Handler) Put(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.PathID(w, r)
	if !ok {
		return
	}
	var u catalog.Unit
	if !httpx.Decode(w, r, &u) {
		return
	}
	if u.Name == "" {
		httpx.Error(w, 400, "validation_error", "name is required")
		return
	}
	u, err := h.store.Update(r.Context(), id, u)
	if errors.Is(err, catalog.ErrNotFound) {
		httpx.Error(w, 404, "unit_not_found", "unit not found")
		return
	}
	if err != nil {
		httpx.Error(w, 500, "internal_error", err.Error())
		return
	}
	httpx.JSON(w, 200, u)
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
	u, err := h.store.Get(r.Context(), id)
	if errors.Is(err, catalog.ErrNotFound) {
		httpx.Error(w, 404, "unit_not_found", "unit not found")
		return
	}
	if err != nil {
		httpx.Error(w, 500, "internal_error", err.Error())
		return
	}
	if v, ok := fields["name"].(string); ok {
		u.Name = v
	}
	if v, ok := fields["short_name"].(string); ok {
		u.ShortName = v
	}
	if u.Name == "" {
		httpx.Error(w, 400, "validation_error", "name is required")
		return
	}
	u, err = h.store.Update(r.Context(), id, u)
	if err != nil {
		httpx.Error(w, 500, "internal_error", err.Error())
		return
	}
	httpx.JSON(w, 200, u)
}
func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.PathID(w, r)
	if !ok {
		return
	}
	err := h.store.Delete(r.Context(), id)
	if errors.Is(err, catalog.ErrNotFound) {
		httpx.Error(w, 404, "unit_not_found", "unit not found")
		return
	}
	if err != nil {
		httpx.Error(w, 500, "internal_error", err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
