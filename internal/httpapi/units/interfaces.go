package units

import (
	"context"

	"m/internal/catalog"
)

// Store supplies the operations needed by the units endpoints.
type Store interface {
	List(context.Context) ([]catalog.Unit, error)
	Get(context.Context, int32) (catalog.Unit, error)
	Create(context.Context, catalog.Unit) (catalog.Unit, error)
	Update(context.Context, int32, catalog.Unit) (catalog.Unit, error)
	Delete(context.Context, int32) error
}
