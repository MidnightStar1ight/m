package classparameters_test

import (
	"context"
	"m/internal/catalog"
	"m/internal/httpapi"
	"m/internal/httpapi/classparameters"
	"testing"
)

type storeMock struct {
	t                   *testing.T
	GetFunc             func(ctx context.Context, id int32) (catalog.ClassParameter, error)
	CreateFunc          func(ctx context.Context, v catalog.ClassParameterInput) (catalog.ClassParameter, error)
	UpdateFunc          func(ctx context.Context, id int32, v catalog.ClassParameterInput) (catalog.ClassParameter, error)
	PatchFunc           func(ctx context.Context, id int32, p catalog.ClassParameterPatch) (catalog.ClassParameter, error)
	DeleteFunc          func(ctx context.Context, id int32) error
	ListFunc            func(ctx context.Context, f catalog.ClassParameterFilter) ([]catalog.ClassParameter, int, error)
	ListForCategoryFunc func(ctx context.Context, id int32, f catalog.ClassParameterFilter) ([]catalog.ClassParameter, int, error)
	TreeFunc            func(ctx context.Context) ([]*catalog.ClassParameterNode, error)
	AncestorsFunc       func(ctx context.Context, id int32) ([]catalog.ClassParameter, error)
	DescendantsFunc     func(ctx context.Context, id int32) ([]catalog.ClassParameter, error)
}

var _ classparameters.Store = (*storeMock)(nil)

func (m *storeMock) Get(ctx context.Context, id int32) (catalog.ClassParameter, error) {
	m.t.Helper()
	if m.GetFunc == nil {
		m.t.Fatalf("unexpected Get call")
		panic("unreachable")
	}
	return m.GetFunc(ctx, id)
}
func (m *storeMock) Create(ctx context.Context, v catalog.ClassParameterInput) (catalog.ClassParameter, error) {
	m.t.Helper()
	if m.CreateFunc == nil {
		m.t.Fatalf("unexpected Create call")
		panic("unreachable")
	}
	return m.CreateFunc(ctx, v)
}
func (m *storeMock) Update(ctx context.Context, id int32, v catalog.ClassParameterInput) (catalog.ClassParameter, error) {
	m.t.Helper()
	if m.UpdateFunc == nil {
		m.t.Fatalf("unexpected Update call")
		panic("unreachable")
	}
	return m.UpdateFunc(ctx, id, v)
}
func (m *storeMock) Patch(ctx context.Context, id int32, p catalog.ClassParameterPatch) (catalog.ClassParameter, error) {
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
func (m *storeMock) List(ctx context.Context, f catalog.ClassParameterFilter) ([]catalog.ClassParameter, int, error) {
	m.t.Helper()
	if m.ListFunc == nil {
		m.t.Fatalf("unexpected List call")
		panic("unreachable")
	}
	return m.ListFunc(ctx, f)
}
func (m *storeMock) ListForCategory(ctx context.Context, id int32, f catalog.ClassParameterFilter) ([]catalog.ClassParameter, int, error) {
	m.t.Helper()
	if m.ListForCategoryFunc == nil {
		m.t.Fatalf("unexpected ListForCategory call")
		panic("unreachable")
	}
	return m.ListForCategoryFunc(ctx, id, f)
}
func (m *storeMock) Tree(ctx context.Context) ([]*catalog.ClassParameterNode, error) {
	m.t.Helper()
	if m.TreeFunc == nil {
		m.t.Fatalf("unexpected Tree call")
		panic("unreachable")
	}
	return m.TreeFunc(ctx)
}
func (m *storeMock) Ancestors(ctx context.Context, id int32) ([]catalog.ClassParameter, error) {
	m.t.Helper()
	if m.AncestorsFunc == nil {
		m.t.Fatalf("unexpected Ancestors call")
		panic("unreachable")
	}
	return m.AncestorsFunc(ctx, id)
}
func (m *storeMock) Descendants(ctx context.Context, id int32) ([]catalog.ClassParameter, error) {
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
	return httpapi.NewHandler(httpapi.Dependencies{ClassParameters: m}), m
}
func ptr[T any](v T) *T { return &v }
