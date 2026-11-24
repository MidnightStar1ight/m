package enumvalues

import (
	"context"
	"m/internal/catalog"
)

type Store interface {
	List(context.Context, *int32, bool, string, int, int) ([]catalog.EnumValue, int, error)
	Get(context.Context, int32) (catalog.EnumValue, error)
	Create(context.Context, catalog.EnumValueInput) (catalog.EnumValue, error)
	Update(context.Context, int32, catalog.EnumValueInput) (catalog.EnumValue, error)
	Patch(context.Context, int32, catalog.EnumValuePatch) (catalog.EnumValue, error)
	Delete(context.Context, int32) error
}

type Handler struct {
	store Store
}

func NewHandler(store Store) *Handler { return &Handler{store: store} }
