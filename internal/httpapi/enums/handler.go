package enums

import (
	"context"
	"m/internal/catalog"
)

type Store interface {
	List(context.Context) ([]catalog.Enum, error)
	Get(context.Context, int32) (catalog.Enum, error)
	Create(context.Context, catalog.EnumInput) (catalog.Enum, error)
	Update(context.Context, int32, catalog.EnumInput) (catalog.Enum, error)
	Patch(context.Context, int32, catalog.EnumPatch) (catalog.Enum, error)
	Delete(context.Context, int32) error
	Tree(context.Context) ([]*catalog.EnumNode, error)
	Ancestors(context.Context, int32) ([]catalog.Enum, error)
	Descendants(context.Context, int32) ([]catalog.Enum, error)
}

// ValueLister supplies only the value query used by the nested endpoint.
type ValueLister interface {
	List(context.Context, *int32, bool, string, int, int) ([]catalog.EnumValue, int, error)
}

type Handler struct {
	store  Store
	values ValueLister
}

func NewHandler(store Store, values ValueLister) *Handler {
	return &Handler{store: store, values: values}
}
