package httpapi

import (
	"errors"
	"net/http"

	"m/internal/catalog"
)

func (h *Handler) unitsList(w http.ResponseWriter, r *http.Request) {
	v, err := h.units.List(r.Context())
	if err != nil {
		jsonError(w, 500, "internal_error", err.Error())
		return
	}
	jsonResponse(w, 200, v)
}
func (h *Handler) unitCreate(w http.ResponseWriter, r *http.Request) {
	var u catalog.Unit
	if !decode(w, r, &u) {
		return
	}
	if u.Name == "" {
		jsonError(w, 400, "validation_error", "name is required")
		return
	}
	u, err := h.units.Create(r.Context(), u)
	if err != nil {
		jsonError(w, 500, "internal_error", err.Error())
		return
	}
	jsonResponse(w, 201, u)
}
func (h *Handler) unitGet(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	u, err := h.units.Get(r.Context(), id)
	if errors.Is(err, catalog.ErrNotFound) {
		jsonError(w, 404, "unit_not_found", "unit not found")
		return
	}
	if err != nil {
		jsonError(w, 500, "internal_error", err.Error())
		return
	}
	jsonResponse(w, 200, u)
}
func (h *Handler) unitPut(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var u catalog.Unit
	if !decode(w, r, &u) {
		return
	}
	if u.Name == "" {
		jsonError(w, 400, "validation_error", "name is required")
		return
	}
	u, err := h.units.Update(r.Context(), id, u)
	if errors.Is(err, catalog.ErrNotFound) {
		jsonError(w, 404, "unit_not_found", "unit not found")
		return
	}
	if err != nil {
		jsonError(w, 500, "internal_error", err.Error())
		return
	}
	jsonResponse(w, 200, u)
}
func (h *Handler) unitPatch(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var fields map[string]any
	if !decode(w, r, &fields) {
		return
	}
	u, err := h.units.Get(r.Context(), id)
	if errors.Is(err, catalog.ErrNotFound) {
		jsonError(w, 404, "unit_not_found", "unit not found")
		return
	}
	if err != nil {
		jsonError(w, 500, "internal_error", err.Error())
		return
	}
	if v, ok := fields["name"].(string); ok {
		u.Name = v
	}
	if v, ok := fields["short_name"].(string); ok {
		u.ShortName = v
	}
	if u.Name == "" {
		jsonError(w, 400, "validation_error", "name is required")
		return
	}
	u, err = h.units.Update(r.Context(), id, u)
	if err != nil {
		jsonError(w, 500, "internal_error", err.Error())
		return
	}
	jsonResponse(w, 200, u)
}
func (h *Handler) unitDelete(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	err := h.units.Delete(r.Context(), id)
	if errors.Is(err, catalog.ErrNotFound) {
		jsonError(w, 404, "unit_not_found", "unit not found")
		return
	}
	if err != nil {
		jsonError(w, 500, "internal_error", err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
