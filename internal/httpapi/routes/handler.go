package routes

import (
	"context"
	"encoding/json"
	"m/internal/httpapi/httpx"
	"m/internal/httpapi/techhttp"
	"m/internal/technology"
	"net/http"
)

type Store interface {
	Route(context.Context, int32) ([]technology.Operation, error)
	Replace(context.Context, int32, technology.RouteInput) ([]technology.Operation, error)
	Operation(context.Context, int32) (technology.Operation, error)
	Expanded(context.Context, int32) ([]technology.Expanded, error)
	Materials(context.Context, int32, json.Number, bool) (technology.Materials, error)
	Labor(context.Context, int32, json.Number) (technology.LaborResult, error)
}
type Handler struct{ store Store }

func NewHandler(s Store) *Handler { return &Handler{s} }
func (h *Handler) Register(m *http.ServeMux) {
	m.HandleFunc("GET /api/v1/products/{id}/route", h.Route)
	m.HandleFunc("PUT /api/v1/products/{id}/route", h.Replace)
	m.HandleFunc("GET /api/v1/products/{id}/route/expanded", h.Expanded)
	m.HandleFunc("GET /api/v1/products/{id}/route/requirements", h.Materials)
	m.HandleFunc("GET /api/v1/products/{id}/route/labor", h.Labor)
	m.HandleFunc("GET /api/v1/tm/{id}", h.Operation)
	m.HandleFunc("GET /api/v1/tm/{id}/requirements", h.OperationMaterials)
}
func reply(w http.ResponseWriter, v any, e error) { techhttp.Reply(w, 200, v, e, "route") }
func noQuery(w http.ResponseWriter, r *http.Request) bool {
	if r.URL.RawQuery != "" {
		httpx.Error(w, 400, "invalid_query", "query parameters are not supported")
		return false
	}
	return true
}
func (h *Handler) Route(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.PathID(w, r)
	if !ok || !noQuery(w, r) {
		return
	}
	v, e := h.store.Route(r.Context(), id)
	reply(w, map[string]any{"data": v}, e)
}
func (h *Handler) Operation(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.PathID(w, r)
	if !ok || !noQuery(w, r) {
		return
	}
	v, e := h.store.Operation(r.Context(), id)
	reply(w, v, e)
}
func (h *Handler) Expanded(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.PathID(w, r)
	if !ok || !noQuery(w, r) {
		return
	}
	v, e := h.store.Expanded(r.Context(), id)
	reply(w, map[string]any{"data": v}, e)
}
func (h *Handler) Replace(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.PathID(w, r)
	if !ok || !noQuery(w, r) {
		return
	}
	var v technology.RouteInput
	if !httpx.DecodeObject(w, r, &v) {
		return
	}
	if e := v.Validate(); e != nil {
		techhttp.Error(w, e, "route")
		return
	}
	out, e := h.store.Replace(r.Context(), id, v)
	reply(w, map[string]any{"data": out}, e)
}
func quantity(w http.ResponseWriter, r *http.Request) (json.Number, bool) {
	query := r.URL.Query()
	for k, v := range query {
		if k != "quantity" || len(v) != 1 {
			httpx.Error(w, 400, "invalid_query", "only one quantity parameter is allowed")
			return "", false
		}
	}
	q := json.Number(query.Get("quantity"))
	e := technology.ValidateQuantity(q)
	if e != nil {
		techhttp.Error(w, e, "route")
		return "", false
	}
	return q, true
}
func (h *Handler) Materials(w http.ResponseWriter, r *http.Request)          { h.materials(w, r, false) }
func (h *Handler) OperationMaterials(w http.ResponseWriter, r *http.Request) { h.materials(w, r, true) }
func (h *Handler) materials(w http.ResponseWriter, r *http.Request, byOperation bool) {
	id, ok := httpx.PathID(w, r)
	if !ok {
		return
	}
	q, ok := quantity(w, r)
	if !ok {
		return
	}
	v, e := h.store.Materials(r.Context(), id, q, byOperation)
	reply(w, v, e)
}
func (h *Handler) Labor(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.PathID(w, r)
	if !ok {
		return
	}
	q, ok := quantity(w, r)
	if !ok {
		return
	}
	v, e := h.store.Labor(r.Context(), id, q)
	reply(w, v, e)
}
