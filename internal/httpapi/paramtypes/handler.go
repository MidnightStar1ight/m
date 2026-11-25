package paramtypes

import (
	"context"
	"m/internal/catalog"
)

type Store interface {
	Get(context.Context, int32) (catalog.ParamType, error)
	Create(context.Context, catalog.ParamTypeInput) (catalog.ParamType, error)
	Update(context.Context, int32, catalog.ParamTypeInput) (catalog.ParamType, error)
	Patch(context.Context, int32, catalog.ParamTypePatch) (catalog.ParamType, error)
	Delete(context.Context, int32) error
	List(context.Context) ([]catalog.ParamType, error)
	Tree(context.Context) ([]*catalog.ParamTypeNode, error)
	Ancestors(context.Context, int32) ([]catalog.ParamType, error)
	Descendants(context.Context, int32) ([]catalog.ParamType, error)
}
type Handler struct{ store Store }

func NewHandler(store Store) *Handler { return &Handler{store: store} }
