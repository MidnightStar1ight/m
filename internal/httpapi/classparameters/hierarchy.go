package classparameters

import (
	"m/internal/catalog"
	"m/internal/httpapi/httpx"
	"net/http"
)

func (h *Handler) Tree(w http.ResponseWriter, r *http.Request) {
	v, err := h.store.Tree(r.Context())
	if err != nil {
		httpx.RepositoryError(w, err, "class_parameter")
		return
	}
	httpx.JSON(w, 200, v)
}
func (h *Handler) Ancestors(w http.ResponseWriter, r *http.Request)   { h.hierarchy(w, r, true) }
func (h *Handler) Descendants(w http.ResponseWriter, r *http.Request) { h.hierarchy(w, r, false) }
func (h *Handler) hierarchy(w http.ResponseWriter, r *http.Request, ancestors bool) {
	id, ok := httpx.PathID(w, r)
	if !ok {
		return
	}
	var v []catalog.ClassParameter
	var err error
	if ancestors {
		v, err = h.store.Ancestors(r.Context(), id)
	} else {
		v, err = h.store.Descendants(r.Context(), id)
	}
	if err != nil {
		httpx.RepositoryError(w, err, "class_parameter")
		return
	}
	httpx.JSON(w, 200, v)
}
