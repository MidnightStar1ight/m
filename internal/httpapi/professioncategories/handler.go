package professioncategories

import (
	"m/internal/httpapi/techhttp"
	"net/http"
)

type Store = techhttp.CategoryStore
type Handler struct{ *techhttp.CategoryHandler }

func NewHandler(s Store) *Handler {
	return &Handler{techhttp.NewCategoryHandler(s, "profession_category")}
}
func (h *Handler) Register(mux *http.ServeMux) {
	h.CategoryHandler.Register(mux, "/api/v1/profession-categories")
}
