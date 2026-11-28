package shdcategories

import (
	"m/internal/httpapi/opshttp"
	"net/http"
)

type Store = opshttp.CategoryStore
type Handler struct{ *opshttp.CategoryHandler }

func NewHandler(store Store) *Handler {
	return &Handler{opshttp.NewCategoryHandler(store, "shd_category")}
}
func (h *Handler) Register(mux *http.ServeMux) {
	h.CategoryHandler.Register(mux, "/api/v1/shd-categories")
}
