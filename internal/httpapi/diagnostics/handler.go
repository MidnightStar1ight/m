package diagnostics

import (
	"context"

	"m/internal/catalog"
)

// Store supplies category cycle diagnostics.
type Store interface {
	Cycles(context.Context) ([]catalog.CategoryCycle, error)
}

type Handler struct{ store Store }

func NewHandler(store Store) *Handler { return &Handler{store: store} }
