package httpapi

import "net/http"

func (h *Handler) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /openapi.yaml", openAPISpecHandler)
	mux.HandleFunc("GET /swagger/", swaggerUIHandler)
	mux.HandleFunc("GET /health", h.health)
	mux.HandleFunc("GET /ready", h.ready)

	mux.HandleFunc("GET /api/v1/products", h.productsList)
	mux.HandleFunc("POST /api/v1/products", h.productCreate)
	mux.HandleFunc("GET /api/v1/products/{id}", h.productGet)
	mux.HandleFunc("PUT /api/v1/products/{id}", h.productPut)
	mux.HandleFunc("PATCH /api/v1/products/{id}", h.productPatch)
	mux.HandleFunc("DELETE /api/v1/products/{id}", h.productDelete)

	mux.HandleFunc("GET /api/v1/categories", h.categoriesList)
	mux.HandleFunc("POST /api/v1/categories", h.categoryCreate)
	mux.HandleFunc("GET /api/v1/categories/{id}", h.categoryGet)
	mux.HandleFunc("PUT /api/v1/categories/{id}", h.categoryPut)
	mux.HandleFunc("PATCH /api/v1/categories/{id}", h.categoryPatch)
	mux.HandleFunc("DELETE /api/v1/categories/{id}", h.categoryDelete)
	mux.HandleFunc("GET /api/v1/categories/{id}/descendants", h.categoryDescendants)
	mux.HandleFunc("GET /api/v1/categories/{id}/ancestors", h.categoryAncestors)
	mux.HandleFunc("GET /api/v1/categories/{id}/products", h.categoryProducts)

	mux.HandleFunc("GET /api/v1/categories/tree", h.categoryTree)
	mux.HandleFunc("GET /api/v1/catalog/tree", h.catalogTree)

	mux.HandleFunc("GET /api/v1/units", h.unitsList)
	mux.HandleFunc("POST /api/v1/units", h.unitCreate)
	mux.HandleFunc("GET /api/v1/units/{id}", h.unitGet)
	mux.HandleFunc("PUT /api/v1/units/{id}", h.unitPut)
	mux.HandleFunc("PATCH /api/v1/units/{id}", h.unitPatch)
	mux.HandleFunc("DELETE /api/v1/units/{id}", h.unitDelete)

	mux.HandleFunc("GET /api/v1/diagnostics/categories/cycles", h.categoryCycles)
	return mux
}
