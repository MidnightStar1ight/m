package diagnostics_test

import (
	"context"
	"testing"

	"m/internal/catalog"
	"m/internal/httpapi"
	"m/internal/httpapi/diagnostics"
)

type storeMock struct {
	t          *testing.T
	CyclesFunc func(context.Context) ([]catalog.CategoryCycle, error)
}

var _ diagnostics.Store = (*storeMock)(nil)

func (m *storeMock) Cycles(ctx context.Context) ([]catalog.CategoryCycle, error) {
	m.t.Helper()
	if m.CyclesFunc == nil {
		m.t.Fatal("unexpected Cycles call")
		panic("unreachable")
	}
	return m.CyclesFunc(ctx)
}

func testHandler(t *testing.T) (*httpapi.Handler, *storeMock) {
	t.Helper()
	m := &storeMock{t: t}
	return httpapi.NewHandler(httpapi.Dependencies{Diagnostics: m}), m
}
