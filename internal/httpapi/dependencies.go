package httpapi

import (
	"m/internal/httpapi/categories"
	"m/internal/httpapi/classparameters"
	"m/internal/httpapi/diagnostics"
	"m/internal/httpapi/enums"
	"m/internal/httpapi/enumvalues"
	"m/internal/httpapi/grc"
	"m/internal/httpapi/grccategories"
	"m/internal/httpapi/health"
	"m/internal/httpapi/ho"
	"m/internal/httpapi/hocategories"
	"m/internal/httpapi/hoclassroles"
	"m/internal/httpapi/operationcategories"
	"m/internal/httpapi/paramtypes"
	"m/internal/httpapi/productparametervalues"
	"m/internal/httpapi/products"
	"m/internal/httpapi/professioncategories"
	techroutes "m/internal/httpapi/routes"
	"m/internal/httpapi/shd"
	"m/internal/httpapi/shdcategories"
	"m/internal/httpapi/specifications"
	"m/internal/httpapi/units"
)

// Dependencies connects endpoint groups to their data sources.
// Each field describes only the operations its group needs.
type Dependencies struct {
	Routes                 techroutes.Store
	GRC                    grc.Store
	OperationCategories    operationcategories.Store
	ProfessionCategories   professioncategories.Store
	GRCCategories          grccategories.Store
	Specifications         specifications.Store
	HO                     ho.Store
	SHD                    shd.Store
	HOCategories           hocategories.Store
	SHDCategories          shdcategories.Store
	HOClassRoles           hoclassroles.Store
	ParamTypes             paramtypes.Store
	ClassParameters        classparameters.Store
	ProductParameterValues productparametervalues.Store
	ProductSearch          products.Searcher
	Enums                  enums.Store
	EnumValues             enumvalues.Store
	EnumValueLister        enums.ValueLister
	Products               products.Store
	Categories             categories.Store
	CategoryProducts       categories.ProductLister
	Units                  units.Store
	Health                 health.Checker
	Diagnostics            diagnostics.Store
}
