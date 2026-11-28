package shd

import (
	"context"
	"m/internal/httpapi/httpx"
	"m/internal/httpapi/opshttp"
	"m/internal/operations"
	"net/http"
)

type Store interface {
	opshttp.Store[operations.SHD, operations.SHDInput, operations.SHDPatch]
	List(context.Context, operations.Filter) (operations.Page[operations.SHD], error)
	ForCategory(context.Context, int32, operations.Filter) (operations.Page[operations.SHD], error)
}
type Handler struct {
	opshttp.CRUD[operations.SHD, operations.SHDInput, operations.SHDPatch]
	store Store
}

func NewHandler(store Store) *Handler {
	return &Handler{CRUD: opshttp.CRUD[operations.SHD, operations.SHDInput, operations.SHDPatch]{Store: store, Resource: "shd"}, store: store}
}
func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	f, ok := opshttp.Query(w, r, "shd", "", 0)
	if !ok {
		return
	}
	v, err := h.store.List(r.Context(), f)
	opshttp.Reply(w, 200, v, err, h.Resource)
}
func (h *Handler) ForCategory(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.PathID(w, r)
	if !ok {
		return
	}
	f, ok := opshttp.Query(w, r, "shd", "category_id", id)
	if !ok {
		return
	}
	v, err := h.store.ForCategory(r.Context(), id, f)
	opshttp.Reply(w, 200, v, err, h.Resource)
}
func (h *Handler) Register(mux *http.ServeMux) {
	h.CRUD.Register(mux, "/api/v1/shd")
	mux.HandleFunc("GET /api/v1/shd", h.List)
	mux.HandleFunc("GET /api/v1/shd-categories/{id}/shd", h.ForCategory)

}
