package ho

import (
	"context"
	"m/internal/httpapi/httpx"
	"m/internal/httpapi/opshttp"
	"m/internal/operations"
	"net/http"
)

type Store interface {
	opshttp.Store[operations.HO, operations.HOInput, operations.HOPatch]
	List(context.Context, operations.Filter) (operations.Page[operations.HO], error)
	ForCategory(context.Context, int32, operations.Filter) (operations.Page[operations.HO], error)
	ForSHD(context.Context, int32, operations.Filter) (operations.Page[operations.HO], error)
	Assignments(context.Context, int32) ([]operations.Assignment, error)
	Assignment(context.Context, int32, int32) (operations.Assignment, error)
	SetActor(context.Context, int32, int32, operations.ActorInput) (operations.Assignment, error)
}
type Handler struct {
	opshttp.CRUD[operations.HO, operations.HOInput, operations.HOPatch]
	store Store
}

func NewHandler(store Store) *Handler {
	return &Handler{CRUD: opshttp.CRUD[operations.HO, operations.HOInput, operations.HOPatch]{Store: store, Resource: "ho"}, store: store}
}
func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	f, ok := opshttp.Query(w, r, "ho", "", 0)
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
	f, ok := opshttp.Query(w, r, "ho", "category_id", id)
	if !ok {
		return
	}
	v, err := h.store.ForCategory(r.Context(), id, f)
	opshttp.Reply(w, 200, v, err, h.Resource)
}
func (h *Handler) Register(mux *http.ServeMux) {
	h.CRUD.Register(mux, "/api/v1/ho")
	mux.HandleFunc("GET /api/v1/ho", h.List)
	mux.HandleFunc("GET /api/v1/ho-categories/{id}/ho", h.ForCategory)
	mux.HandleFunc("GET /api/v1/shd/{id}/ho", h.ForSHD)
	mux.HandleFunc("GET /api/v1/ho/{id}/roles", h.Assignments)
	mux.HandleFunc("GET /api/v1/ho/{id}/roles/{role_id}", h.Assignment)
	mux.HandleFunc("PUT /api/v1/ho/{id}/roles/{role_id}", h.SetActor)
}
