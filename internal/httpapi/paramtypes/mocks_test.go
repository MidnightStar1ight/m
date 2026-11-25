package paramtypes_test

import (
	"context"
	"m/internal/catalog"
	"m/internal/httpapi"
	"m/internal/httpapi/paramtypes"
	"testing"
)

type storeMock struct {
	t               *testing.T
	GetFunc         func(ctx context.Context, id int32) (catalog.ParamType, error)
	CreateFunc      func(ctx context.Context, v catalog.ParamTypeInput) (catalog.ParamType, error)
	UpdateFunc      func(ctx context.Context, id int32, v catalog.ParamTypeInput) (catalog.ParamType, error)
	PatchFunc       func(ctx context.Context, id int32, p catalog.ParamTypePatch) (catalog.ParamType, error)
	DeleteFunc      func(ctx context.Context, id int32) error
	ListFunc        func(ctx context.Context) ([]catalog.ParamType, error)
	TreeFunc        func(ctx context.Context) ([]*catalog.ParamTypeNode, error)
	AncestorsFunc   func(ctx context.Context, id int32) ([]catalog.ParamType, error)
	DescendantsFunc func(ctx context.Context, id int32) ([]catalog.ParamType, error)
}

var _ paramtypes.Store = (*storeMock)(nil)

func (m *storeMock) Get(ctx context.Context, id int32) (catalog.ParamType, error) {
	m.t.Helper()
	if m.GetFunc == nil {
		m.t.Fatalf("unexpected Get call")
		panic("unreachable")
	}
	return m.GetFunc(ctx, id)
}
func (m *storeMock) Create(ctx context.Context, v catalog.ParamTypeInput) (catalog.ParamType, error) {
	m.t.Helper()
	if m.CreateFunc == nil {
		m.t.Fatalf("unexpected Create call")
		panic("unreachable")
	}
	return m.CreateFunc(ctx, v)
}
func (m *storeMock) Update(ctx context.Context, id int32, v catalog.ParamTypeInput) (catalog.ParamType, error) {
	m.t.Helper()
	if m.UpdateFunc == nil {
		m.t.Fatalf("unexpected Update call")
		panic("unreachable")
	}
	return m.UpdateFunc(ctx, id, v)
}
func (m *storeMock) Patch(ctx context.Context, id int32, p catalog.ParamTypePatch) (catalog.ParamType, error) {
	m.t.Helper()
	if m.PatchFunc == nil {
		m.t.Fatalf("unexpected Patch call")
		panic("unreachable")
	}
	return m.PatchFunc(ctx, id, p)
}
func (m *storeMock) Delete(ctx context.Context, id int32) error {
	m.t.Helper()
	if m.DeleteFunc == nil {
		m.t.Fatalf("unexpected Delete call")
		panic("unreachable")
	}
	return m.DeleteFunc(ctx, id)
}
func (m *storeMock) List(ctx context.Context) ([]catalog.ParamType, error) {
	m.t.Helper()
	if m.ListFunc == nil {
		m.t.Fatalf("unexpected List call")
		panic("unreachable")
	}
	return m.ListFunc(ctx)
}
func (m *storeMock) Tree(ctx context.Context) ([]*catalog.ParamTypeNode, error) {
	m.t.Helper()
	if m.TreeFunc == nil {
		m.t.Fatalf("unexpected Tree call")
		panic("unreachable")
	}
	return m.TreeFunc(ctx)
}
func (m *storeMock) Ancestors(ctx context.Context, id int32) ([]catalog.ParamType, error) {
	m.t.Helper()
	if m.AncestorsFunc == nil {
		m.t.Fatalf("unexpected Ancestors call")
		panic("unreachable")
	}
	return m.AncestorsFunc(ctx, id)
}
func (m *storeMock) Descendants(ctx context.Context, id int32) ([]catalog.ParamType, error) {
	m.t.Helper()
	if m.DescendantsFunc == nil {
		m.t.Fatalf("unexpected Descendants call")
		panic("unreachable")
	}
	return m.DescendantsFunc(ctx, id)
}
func testHandler(t *testing.T) (*httpapi.Handler, *storeMock) {
	t.Helper()
	m := &storeMock{t: t}
	return httpapi.NewHandler(httpapi.Dependencies{ParamTypes: m}), m
}
func ptr[T any](v T) *T { return &v }
