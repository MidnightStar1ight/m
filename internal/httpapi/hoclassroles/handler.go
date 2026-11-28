package hoclassroles

import (
	"context"
	"m/internal/httpapi/httpx"
	"m/internal/httpapi/opshttp"
	"m/internal/operations"
	"net/http"
)

type Store interface {
	opshttp.Store[operations.Role, operations.RoleInput, operations.RolePatch]
	List(context.Context, operations.Filter) (operations.Page[operations.Role], error)
	ForCategory(context.Context, int32, operations.Filter) (operations.Page[operations.Role], error)
}
type Handler struct {
	opshttp.CRUD[operations.Role, operations.RoleInput, operations.RolePatch]
	store Store
}

func NewHandler(store Store) *Handler {
	return &Handler{CRUD: opshttp.CRUD[operations.Role, operations.RoleInput, operations.RolePatch]{Store: store, Resource: "ho_class_role"}, store: store}
}
func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	f, ok := opshttp.Query(w, r, "role", "", 0)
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
	f, ok := opshttp.Query(w, r, "role", "category_id", id)
	if !ok {
		return
	}
	v, err := h.store.ForCategory(r.Context(), id, f)
	opshttp.Reply(w, 200, v, err, h.Resource)
}
func (h *Handler) Register(mux *http.ServeMux) {
	h.CRUD.Register(mux, "/api/v1/ho-class-roles")
	mux.HandleFunc("GET /api/v1/ho-class-roles", h.List)
	mux.HandleFunc("GET /api/v1/ho-categories/{id}/roles", h.ForCategory)

}
