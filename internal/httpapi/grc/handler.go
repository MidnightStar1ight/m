package grc

import (
	"context"
	"m/internal/httpapi/httpx"
	"m/internal/httpapi/techhttp"
	"m/internal/technology"
	"net/http"
)

type Store interface {
	techhttp.Store[technology.GRC, technology.GRCInput, technology.GRCPatch]
	List(context.Context, technology.Filter) (technology.Page[technology.GRC], error)
	ForCategory(context.Context, int32, technology.Filter) (technology.Page[technology.GRC], error)
	ForSHD(context.Context, int32, technology.Filter) (technology.Page[technology.GRC], error)
}
type Handler struct {
	techhttp.CRUD[technology.GRC, technology.GRCInput, technology.GRCPatch]
	store Store
}

func NewHandler(s Store) *Handler {
	return &Handler{techhttp.CRUD[technology.GRC, technology.GRCInput, technology.GRCPatch]{Store: s, Resource: "grc"}, s}
}
func (h *Handler) Register(m *http.ServeMux) {
	h.CRUD.Register(m, "/api/v1/grc")
	m.HandleFunc("GET /api/v1/grc", h.List)
	m.HandleFunc("GET /api/v1/grc-categories/{id}/grc", h.ForCategory)
	m.HandleFunc("GET /api/v1/shd/{id}/grc", h.ForSHD)
}
func (h *Handler) List(w http.ResponseWriter, r *http.Request)        { h.list(w, r, "") }
func (h *Handler) ForCategory(w http.ResponseWriter, r *http.Request) { h.list(w, r, "category_id") }
func (h *Handler) ForSHD(w http.ResponseWriter, r *http.Request)      { h.list(w, r, "shd_id") }
func (h *Handler) list(w http.ResponseWriter, r *http.Request, fixed string) {
	var id int32
	var ok bool
	if fixed != "" {
		id, ok = httpx.PathID(w, r)
		if !ok {
			return
		}
	}
	f := technology.Filter{}
	q := r.URL.Query()
	for k, values := range q {
		if len(values) != 1 || k == fixed || (k != "page" && k != "limit" && k != "category_id" && k != "shd_id") || values[0] == "" {
			httpx.Error(w, 400, "invalid_query", "unsupported, empty, repeated or path-defined parameter")
			return
		}
	}
	var e error
	f.Limit, f.Offset, e = httpx.Pagination(r)
	if e != nil {
		httpx.Error(w, 400, "invalid_pagination", e.Error())
		return
	}
	for k, dest := range map[string]**int32{"category_id": &f.CategoryID, "shd_id": &f.SHDID} {
		if s := q.Get(k); s != "" {
			v, e := httpx.ParseID(s)
			if e != nil {
				httpx.Error(w, 400, "invalid_query", e.Error())
				return
			}
			*dest = &v
		}
	}
	var out technology.Page[technology.GRC]
	switch fixed {
	case "category_id":
		out, e = h.store.ForCategory(r.Context(), id, f)
	case "shd_id":
		out, e = h.store.ForSHD(r.Context(), id, f)
	default:
		out, e = h.store.List(r.Context(), f)
	}
	techhttp.Reply(w, 200, out, e, "grc")
}
