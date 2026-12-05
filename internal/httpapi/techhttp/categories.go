package techhttp

import (
	"context"
	"m/internal/httpapi/httpx"
	"m/internal/technology"
	"net/http"
)

type CategoryStore interface {
	Store[technology.Category, technology.CategoryInput, technology.CategoryPatch]
	List(context.Context) ([]technology.Category, error)
	Tree(context.Context) ([]*technology.CategoryNode, error)
	Ancestors(context.Context, int32) ([]technology.Category, error)
	Descendants(context.Context, int32) ([]technology.Category, error)
}
type CategoryHandler struct {
	CRUD[technology.Category, technology.CategoryInput, technology.CategoryPatch]
	store CategoryStore
}

func NewCategoryHandler(store CategoryStore, resource string) *CategoryHandler {
	return &CategoryHandler{CRUD: CRUD[technology.Category, technology.CategoryInput, technology.CategoryPatch]{Store: store, Resource: resource}, store: store}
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
	var v []technology.Category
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
