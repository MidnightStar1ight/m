package opshttp

import (
	"context"
	"m/internal/httpapi/httpx"
	"m/internal/operations"
	"net/http"
)

type CategoryStore interface {
	Store[operations.Category, operations.CategoryInput, operations.CategoryPatch]
	List(context.Context) ([]operations.Category, error)
	Tree(context.Context) ([]*operations.CategoryNode, error)
	Ancestors(context.Context, int32) ([]operations.Category, error)
	Descendants(context.Context, int32) ([]operations.Category, error)
}
type CategoryHandler struct {
	CRUD[operations.Category, operations.CategoryInput, operations.CategoryPatch]
	store CategoryStore
}

func NewCategoryHandler(store CategoryStore, resource string) *CategoryHandler {
	return &CategoryHandler{CRUD: CRUD[operations.Category, operations.CategoryInput, operations.CategoryPatch]{Store: store, Resource: resource}, store: store}
}
func (h *CategoryHandler) List(w http.ResponseWriter, r *http.Request) {
	v, err := h.store.List(r.Context())
	Reply(w, 200, v, err, h.Resource)
}
func (h *CategoryHandler) Tree(w http.ResponseWriter, r *http.Request) {
	v, err := h.store.Tree(r.Context())
	Reply(w, 200, v, err, h.Resource)
}
func (h *CategoryHandler) Ancestors(w http.ResponseWriter, r *http.Request) { h.hierarchy(w, r, true) }
func (h *CategoryHandler) Descendants(w http.ResponseWriter, r *http.Request) {
	h.hierarchy(w, r, false)
}
func (h *CategoryHandler) hierarchy(w http.ResponseWriter, r *http.Request, ancestors bool) {
	id, ok := httpx.PathID(w, r)
	if !ok {
		return
	}
	var v []operations.Category
	var err error
	if ancestors {
		v, err = h.store.Ancestors(r.Context(), id)
	} else {
		v, err = h.store.Descendants(r.Context(), id)
	}
	Reply(w, 200, v, err, h.Resource)
}
func (h *CategoryHandler) Register(mux *http.ServeMux, path string) {
	h.CRUD.Register(mux, path)
	mux.HandleFunc("GET "+path, h.List)
	mux.HandleFunc("GET "+path+"/tree", h.Tree)
	mux.HandleFunc("GET "+path+"/{id}/ancestors", h.Ancestors)
	mux.HandleFunc("GET "+path+"/{id}/descendants", h.Descendants)
}
