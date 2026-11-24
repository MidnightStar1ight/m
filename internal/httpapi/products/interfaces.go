package products

import (
	"context"

	"m/internal/catalog"
)

// Store supplies the operations needed by the products endpoints.
type Store interface {
	List(context.Context, *int32, bool, string, int, int) ([]catalog.Product, int, error)
	Get(context.Context, int32) (catalog.Product, error)
	Create(context.Context, catalog.Product) (catalog.Product, error)
	Update(context.Context, int32, catalog.Product) (catalog.Product, error)
	Patch(context.Context, int32, map[string]any) (catalog.Product, error)
	Delete(context.Context, int32) error
}
