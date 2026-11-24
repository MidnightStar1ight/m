package categories

import (
	"context"

	"m/internal/catalog"
)

// Store supplies the operations needed by the categories endpoints.
type Store interface {
	List(context.Context) ([]catalog.Category, error)
	Get(context.Context, int32) (catalog.Category, error)
	Create(context.Context, catalog.Category) (catalog.Category, error)
	Update(context.Context, int32, catalog.Category) (catalog.Category, error)
	Patch(context.Context, int32, map[string]any) (catalog.Category, error)
	Delete(context.Context, int32) error
	Tree(context.Context, bool) ([]*catalog.CategoryNode, error)
	Descendants(context.Context, int32) ([]catalog.Category, error)
	Ancestors(context.Context, int32) ([]catalog.Category, error)
}

// ProductLister supplies only the product query used by category endpoints.
type ProductLister interface {
	List(context.Context, *int32, bool, string, int, int) ([]catalog.Product, int, error)
}
