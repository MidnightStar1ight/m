package enums

import (
	"m/internal/catalog"
	"m/internal/httpapi/httpx"
	"net/http"
)

func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.PathID(w, r)
	if !ok {
		return
	}
	v, err := h.store.Get(r.Context(), id)
	if err != nil {
		httpx.RepositoryError(w, err, "enum")
		return
	}
	httpx.JSON(w, 200, v)
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	var input catalog.EnumInput
	if !httpx.DecodeObject(w, r, &input) {
		return
	}
	if err := input.Validate(); err != nil {
		httpx.RepositoryError(w, err, "enum")
		return
	}
	v, err := h.store.Create(r.Context(), input)
	if err != nil {
		httpx.RepositoryError(w, err, "enum")
		return
	}
	httpx.JSON(w, 201, v)
}

func (h *Handler) Put(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.PathID(w, r)
	if !ok {
		return
	}
	var input catalog.EnumInput
	if !httpx.DecodeObject(w, r, &input) {
		return
	}
	if err := input.Validate(); err != nil {
		httpx.RepositoryError(w, err, "enum")
		return
	}
	v, err := h.store.Update(r.Context(), id, input)
	if err != nil {
		httpx.RepositoryError(w, err, "enum")
		return
	}
	httpx.JSON(w, 200, v)
}

func (h *Handler) Patch(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.PathID(w, r)
	if !ok {
		return
	}
	var patch catalog.EnumPatch
	if !httpx.DecodeObject(w, r, &patch) {
		return
	}
	if err := patch.Validate(); err != nil {
		httpx.RepositoryError(w, err, "enum")
		return
	}
	v, err := h.store.Patch(r.Context(), id, patch)
	if err != nil {
		httpx.RepositoryError(w, err, "enum")
		return
	}
	httpx.JSON(w, 200, v)
}

func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.PathID(w, r)
	if !ok {
		return
	}
	if err := h.store.Delete(r.Context(), id); err != nil {
		httpx.RepositoryError(w, err, "enum")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
