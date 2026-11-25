package productparametervalues

import (
	"context"
	"m/internal/catalog"
)

type Store interface {
	Get(context.Context, int32) (catalog.ProductParameterValue, error)
	Create(context.Context, catalog.ProductParameterValueInput) (catalog.ProductParameterValue, error)
	Update(context.Context, int32, catalog.ProductParameterValueInput) (catalog.ProductParameterValue, error)
	Patch(context.Context, int32, catalog.ProductParameterValuePatch) (catalog.ProductParameterValue, error)
	Delete(context.Context, int32) error
	List(context.Context, catalog.ProductParameterValueFilter) ([]catalog.ProductParameterValue, int, error)
	ListForProduct(context.Context, int32, catalog.ProductParameterValueFilter) ([]catalog.ProductParameterValue, int, error)
	ReplaceForProduct(context.Context, int32, catalog.ReplaceParameterValuesInput) ([]catalog.ProductParameterValue, error)
}
type Handler struct{ store Store }

func NewHandler(store Store) *Handler { return &Handler{store: store} }
