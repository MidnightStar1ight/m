package classparameters

import (
	"context"
	"m/internal/catalog"
)

type Store interface {
	Get(context.Context, int32) (catalog.ClassParameter, error)
	Create(context.Context, catalog.ClassParameterInput) (catalog.ClassParameter, error)
	Update(context.Context, int32, catalog.ClassParameterInput) (catalog.ClassParameter, error)
	Patch(context.Context, int32, catalog.ClassParameterPatch) (catalog.ClassParameter, error)
	Delete(context.Context, int32) error
	List(context.Context, catalog.ClassParameterFilter) ([]catalog.ClassParameter, int, error)
	ListForCategory(context.Context, int32, catalog.ClassParameterFilter) ([]catalog.ClassParameter, int, error)
	Tree(context.Context) ([]*catalog.ClassParameterNode, error)
	Ancestors(context.Context, int32) ([]catalog.ClassParameter, error)
	Descendants(context.Context, int32) ([]catalog.ClassParameter, error)
}
type Handler struct{ store Store }

func NewHandler(store Store) *Handler { return &Handler{store: store} }
