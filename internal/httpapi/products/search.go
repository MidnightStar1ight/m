package products

import (
	"context"
	"m/internal/catalog"
	"m/internal/httpapi/httpx"
	"net/http"
)

type Searcher interface {
	Search(context.Context, catalog.ProductSearchInput) ([]catalog.Product, int, error)
}
type SearchHandler struct{ store Searcher }

func NewSearchHandler(store Searcher) *SearchHandler { return &SearchHandler{store: store} }

// Search handles a read-only POST. Detailed filter semantics are documented on catalog.ProductSearchRepository.Search.
func (h *SearchHandler) Search(w http.ResponseWriter, r *http.Request) {
	var input catalog.ProductSearchInput
	if !httpx.DecodeObject(w, r, &input) {
		return
	}
	if err := input.Validate(); err != nil {
		httpx.RepositoryError(w, err, "product")
		return
	}
	values, total, err := h.store.Search(r.Context(), input)
	if err != nil {
		httpx.RepositoryError(w, err, "product")
		return
	}
	limit, offset, _ := input.Pagination()
	httpx.JSON(w, 200, map[string]any{"data": values, "pagination": map[string]int{"page": offset/limit + 1, "limit": limit, "total": total}})
}
