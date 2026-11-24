package httpapi

import (
	"m/internal/httpapi/categories"
	"m/internal/httpapi/diagnostics"
	"m/internal/httpapi/enums"
	"m/internal/httpapi/enumvalues"
	"m/internal/httpapi/health"
	"m/internal/httpapi/products"
	"m/internal/httpapi/units"
)

// Dependencies connects endpoint groups to their data sources.
// Each field describes only the operations its group needs.
type Dependencies struct {
	Enums            enums.Store
	EnumValues       enumvalues.Store
	EnumValueLister  enums.ValueLister
	Products         products.Store
	Categories       categories.Store
	CategoryProducts categories.ProductLister
	Units            units.Store
	Health           health.Checker
	Diagnostics      diagnostics.Store
}
