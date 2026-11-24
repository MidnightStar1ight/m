package httpapi

import (
	"net/http"

	"m/internal/httpapi/categories"
	"m/internal/httpapi/diagnostics"
	"m/internal/httpapi/docs"
	"m/internal/httpapi/enums"
	"m/internal/httpapi/enumvalues"
	"m/internal/httpapi/health"
	"m/internal/httpapi/products"
	"m/internal/httpapi/units"
)

func routes(deps Dependencies) http.Handler {
	enumHandler := enums.NewHandler(deps.Enums, deps.EnumValueLister)
	enumValueHandler := enumvalues.NewHandler(deps.EnumValues)
	productHandler := products.NewHandler(deps.Products)
	categoryHandler := categories.NewHandler(deps.Categories, deps.CategoryProducts)
	unitHandler := units.NewHandler(deps.Units)
	healthHandler := health.NewHandler(deps.Health)
	diagnosticsHandler := diagnostics.NewHandler(deps.Diagnostics)
	mux := http.NewServeMux()
	mux.HandleFunc("GET /openapi.yaml", docs.OpenAPI)
	mux.HandleFunc("GET /swagger/", docs.SwaggerUI)
	mux.HandleFunc("GET /health", healthHandler.Health)
	mux.HandleFunc("GET /ready", healthHandler.Ready)

	mux.HandleFunc("GET /api/v1/enums", enumHandler.List)
	mux.HandleFunc("POST /api/v1/enums", enumHandler.Create)
	mux.HandleFunc("GET /api/v1/enums/{id}", enumHandler.Get)
	mux.HandleFunc("PUT /api/v1/enums/{id}", enumHandler.Put)
	mux.HandleFunc("PATCH /api/v1/enums/{id}", enumHandler.Patch)
	mux.HandleFunc("DELETE /api/v1/enums/{id}", enumHandler.Delete)
	mux.HandleFunc("GET /api/v1/enum-values", enumValueHandler.List)
	mux.HandleFunc("POST /api/v1/enum-values", enumValueHandler.Create)
	mux.HandleFunc("GET /api/v1/enum-values/{id}", enumValueHandler.Get)
	mux.HandleFunc("PUT /api/v1/enum-values/{id}", enumValueHandler.Put)
	mux.HandleFunc("PATCH /api/v1/enum-values/{id}", enumValueHandler.Patch)
	mux.HandleFunc("DELETE /api/v1/enum-values/{id}", enumValueHandler.Delete)
	mux.HandleFunc("GET /api/v1/enums/tree", enumHandler.Tree)
	mux.HandleFunc("GET /api/v1/enums/{id}/ancestors", enumHandler.Ancestors)
	mux.HandleFunc("GET /api/v1/enums/{id}/descendants", enumHandler.Descendants)
	mux.HandleFunc("GET /api/v1/enums/{id}/values", enumHandler.Values)

	mux.HandleFunc("GET /api/v1/products", productHandler.List)
	mux.HandleFunc("POST /api/v1/products", productHandler.Create)
	mux.HandleFunc("GET /api/v1/products/{id}", productHandler.Get)
	mux.HandleFunc("PUT /api/v1/products/{id}", productHandler.Put)
	mux.HandleFunc("PATCH /api/v1/products/{id}", productHandler.Patch)
	mux.HandleFunc("DELETE /api/v1/products/{id}", productHandler.Delete)

	mux.HandleFunc("GET /api/v1/categories", categoryHandler.List)
	mux.HandleFunc("POST /api/v1/categories", categoryHandler.Create)
	mux.HandleFunc("GET /api/v1/categories/{id}", categoryHandler.Get)
	mux.HandleFunc("PUT /api/v1/categories/{id}", categoryHandler.Put)
	mux.HandleFunc("PATCH /api/v1/categories/{id}", categoryHandler.Patch)
	mux.HandleFunc("DELETE /api/v1/categories/{id}", categoryHandler.Delete)
	mux.HandleFunc("GET /api/v1/categories/{id}/descendants", categoryHandler.Descendants)
	mux.HandleFunc("GET /api/v1/categories/{id}/ancestors", categoryHandler.Ancestors)
	mux.HandleFunc("GET /api/v1/categories/{id}/products", categoryHandler.Products)

	mux.HandleFunc("GET /api/v1/categories/tree", categoryHandler.Tree)
	mux.HandleFunc("GET /api/v1/catalog/tree", categoryHandler.CatalogTree)

	mux.HandleFunc("GET /api/v1/units", unitHandler.List)
	mux.HandleFunc("POST /api/v1/units", unitHandler.Create)
	mux.HandleFunc("GET /api/v1/units/{id}", unitHandler.Get)
	mux.HandleFunc("PUT /api/v1/units/{id}", unitHandler.Put)
	mux.HandleFunc("PATCH /api/v1/units/{id}", unitHandler.Patch)
	mux.HandleFunc("DELETE /api/v1/units/{id}", unitHandler.Delete)

	mux.HandleFunc("GET /api/v1/diagnostics/categories/cycles", diagnosticsHandler.CategoryCycles)
	return mux
}
