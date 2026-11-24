package health

import "context"

// Checker reports whether the backing database is available.
type Checker interface{ Ping(context.Context) error }

type Handler struct{ checker Checker }

func NewHandler(checker Checker) *Handler { return &Handler{checker: checker} }
