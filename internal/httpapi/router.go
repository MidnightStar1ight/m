package httpapi

import (
	"m/internal/httpapi/classparameters"
	"m/internal/httpapi/grc"
	"m/internal/httpapi/grccategories"
	"m/internal/httpapi/ho"
	"m/internal/httpapi/hocategories"
	"m/internal/httpapi/hoclassroles"
	"m/internal/httpapi/operationcategories"
	"m/internal/httpapi/paramtypes"
	"m/internal/httpapi/productparametervalues"
	"m/internal/httpapi/professioncategories"
	techroutes "m/internal/httpapi/routes"
	"m/internal/httpapi/shd"
	"m/internal/httpapi/shdcategories"
	"m/internal/httpapi/specifications"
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
	paramTypeHandler := paramtypes.NewHandler(deps.ParamTypes)
	classParameterHandler := classparameters.NewHandler(deps.ClassParameters)
	parameterValueHandler := productparametervalues.NewHandler(deps.ProductParameterValues)
	searchHandler := products.NewSearchHandler(deps.ProductSearch)
	enumHandler := enums.NewHandler(deps.Enums, deps.EnumValueLister)
	enumValueHandler := enumvalues.NewHandler(deps.EnumValues)
	productHandler := products.NewHandler(deps.Products)
	categoryHandler := categories.NewHandler(deps.Categories, deps.CategoryProducts)
	unitHandler := units.NewHandler(deps.Units)
	healthHandler := health.NewHandler(deps.Health)
	diagnosticsHandler := diagnostics.NewHandler(deps.Diagnostics)
	mux := http.NewServeMux()
	techroutes.NewHandler(deps.Routes).Register(mux)
	grc.NewHandler(deps.GRC).Register(mux)
	operationcategories.NewHandler(deps.OperationCategories).Register(mux)
	professioncategories.NewHandler(deps.ProfessionCategories).Register(mux)
	grccategories.NewHandler(deps.GRCCategories).Register(mux)
	specifications.NewHandler(deps.Specifications).Register(mux)
	ho.NewHandler(deps.HO).Register(mux)
	shd.NewHandler(deps.SHD).Register(mux)
	hocategories.NewHandler(deps.HOCategories).Register(mux)
	shdcategories.NewHandler(deps.SHDCategories).Register(mux)
	hoclassroles.NewHandler(deps.HOClassRoles).Register(mux)
	mux.HandleFunc("GET /api/v1/param-types", paramTypeHandler.List)
	mux.HandleFunc("POST /api/v1/param-types", paramTypeHandler.Create)
	mux.HandleFunc("GET /api/v1/param-types/{id}", paramTypeHandler.Get)
	mux.HandleFunc("PUT /api/v1/param-types/{id}", paramTypeHandler.Put)
	mux.HandleFunc("PATCH /api/v1/param-types/{id}", paramTypeHandler.Patch)
	mux.HandleFunc("DELETE /api/v1/param-types/{id}", paramTypeHandler.Delete)

	mux.HandleFunc("GET /api/v1/param-types/tree", paramTypeHandler.Tree)
	mux.HandleFunc("GET /api/v1/param-types/{id}/ancestors", paramTypeHandler.Ancestors)
	mux.HandleFunc("GET /api/v1/param-types/{id}/descendants", paramTypeHandler.Descendants)

	mux.HandleFunc("GET /api/v1/class-parameters", classParameterHandler.List)
	mux.HandleFunc("POST /api/v1/class-parameters", classParameterHandler.Create)
	mux.HandleFunc("GET /api/v1/class-parameters/{id}", classParameterHandler.Get)
	mux.HandleFunc("PUT /api/v1/class-parameters/{id}", classParameterHandler.Put)
	mux.HandleFunc("PATCH /api/v1/class-parameters/{id}", classParameterHandler.Patch)
	mux.HandleFunc("DELETE /api/v1/class-parameters/{id}", classParameterHandler.Delete)

	mux.HandleFunc("GET /api/v1/class-parameters/tree", classParameterHandler.Tree)
	mux.HandleFunc("GET /api/v1/class-parameters/{id}/ancestors", classParameterHandler.Ancestors)
	mux.HandleFunc("GET /api/v1/class-parameters/{id}/descendants", classParameterHandler.Descendants)

	mux.HandleFunc("GET /api/v1/product-parameter-values", parameterValueHandler.List)
	mux.HandleFunc("POST /api/v1/product-parameter-values", parameterValueHandler.Create)
	mux.HandleFunc("GET /api/v1/product-parameter-values/{id}", parameterValueHandler.Get)
	mux.HandleFunc("PUT /api/v1/product-parameter-values/{id}", parameterValueHandler.Put)
	mux.HandleFunc("PATCH /api/v1/product-parameter-values/{id}", parameterValueHandler.Patch)
	mux.HandleFunc("DELETE /api/v1/product-parameter-values/{id}", parameterValueHandler.Delete)

	mux.HandleFunc("GET /api/v1/categories/{id}/class-parameters", classParameterHandler.ForCategory)

	mux.HandleFunc("GET /api/v1/products/{id}/parameter-values", parameterValueHandler.ForProduct)
	mux.HandleFunc("PUT /api/v1/products/{id}/parameter-values", parameterValueHandler.Replace)
	mux.HandleFunc("POST /api/v1/products/search", searchHandler.Search)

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
