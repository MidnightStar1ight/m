// Package techhttp contains HTTP helpers shared by the technology endpoint groups.
package techhttp

import (
	"context"
	"errors"
	"m/internal/httpapi/httpx"
	"m/internal/technology"
	"net/http"
)

type Validatable interface{ Validate() error }
type Store[T any, I Validatable, P Validatable] interface {
	Get(context.Context, int32) (T, error)
	Create(context.Context, I) (T, error)
	Update(context.Context, int32, I) (T, error)
	Patch(context.Context, int32, P) (T, error)
	Delete(context.Context, int32) error
}
type CRUD[T any, I Validatable, P Validatable] struct {
	Store    Store[T, I, P]
	Resource string
}

func (h CRUD[T, I, P]) Get(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.PathID(w, r)
	if !ok {
		return
	}
	v, err := h.Store.Get(r.Context(), id)
	Reply(w, 200, v, err, h.Resource)
}
func (h CRUD[T, I, P]) Create(w http.ResponseWriter, r *http.Request) {
	var v I
	if !httpx.DecodeObject(w, r, &v) {
		return
	}
	if err := v.Validate(); err != nil {
		Error(w, err, h.Resource)
		return
	}
	result, err := h.Store.Create(r.Context(), v)
	Reply(w, 201, result, err, h.Resource)
}
func (h CRUD[T, I, P]) Put(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.PathID(w, r)
	if !ok {
		return
	}
	var v I
	if !httpx.DecodeObject(w, r, &v) {
		return
	}
	if err := v.Validate(); err != nil {
		Error(w, err, h.Resource)
		return
	}
	result, err := h.Store.Update(r.Context(), id, v)
	Reply(w, 200, result, err, h.Resource)
}
func (h CRUD[T, I, P]) Patch(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.PathID(w, r)
	if !ok {
		return
	}
	var v P
	if !httpx.DecodeObject(w, r, &v) {
		return
	}
	if err := v.Validate(); err != nil {
		Error(w, err, h.Resource)
		return
	}
	result, err := h.Store.Patch(r.Context(), id, v)
	Reply(w, 200, result, err, h.Resource)
}
func (h CRUD[T, I, P]) Delete(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.PathID(w, r)
	if !ok {
		return
	}
	if err := h.Store.Delete(r.Context(), id); err != nil {
		Error(w, err, h.Resource)
		return
	}
	w.WriteHeader(204)
}
func (h CRUD[T, I, P]) Register(mux *http.ServeMux, path string) {
	mux.HandleFunc("POST "+path, h.Create)
	mux.HandleFunc("GET "+path+"/{id}", h.Get)
	mux.HandleFunc("PUT "+path+"/{id}", h.Put)
	mux.HandleFunc("PATCH "+path+"/{id}", h.Patch)
	mux.HandleFunc("DELETE "+path+"/{id}", h.Delete)
}
func Reply(w http.ResponseWriter, status int, v any, err error, resource string) {
	if err != nil {
		Error(w, err, resource)
		return
	}
	httpx.JSON(w, status, v)
}
func Error(w http.ResponseWriter, err error, resource string) {
	switch {
	case errors.Is(err, technology.ErrNotFound):
		httpx.Error(w, 404, resource+"_not_found", "resource not found")
	case errors.Is(err, technology.ErrInvalid):
		httpx.Error(w, 400, "validation_error", err.Error())
	case errors.Is(err, technology.ErrConflict):
		httpx.Error(w, 409, resource+"_conflict", err.Error())
	default:
		httpx.Error(w, 500, "internal_error", "internal server error")
	}
}
