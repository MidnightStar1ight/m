package enums_test

import (
	"context"
	"m/internal/catalog"
	"m/internal/httpapi"
	"m/internal/httpapi/enums"
	"testing"
)

type storeMock struct {
	t               *testing.T
	GetFunc         func(ctx context.Context, id int32) (catalog.Enum, error)
	CreateFunc      func(ctx context.Context, v catalog.EnumInput) (catalog.Enum, error)
	UpdateFunc      func(ctx context.Context, id int32, v catalog.EnumInput) (catalog.Enum, error)
	PatchFunc       func(ctx context.Context, id int32, p catalog.EnumPatch) (catalog.Enum, error)
	DeleteFunc      func(ctx context.Context, id int32) error
	ListFunc        func(ctx context.Context) ([]catalog.Enum, error)
	TreeFunc        func(ctx context.Context) ([]*catalog.EnumNode, error)
	AncestorsFunc   func(ctx context.Context, id int32) ([]catalog.Enum, error)
	DescendantsFunc func(ctx context.Context, id int32) ([]catalog.Enum, error)
}

var _ enums.Store = (*storeMock)(nil)

func (m *storeMock) Get(ctx context.Context, id int32) (catalog.Enum, error) {
	m.t.Helper()
	if m.GetFunc == nil {
		m.t.Fatal("unexpected Get call")
		panic("unreachable")
	}
	return m.GetFunc(ctx, id)
}
func (m *storeMock) Create(ctx context.Context, v catalog.EnumInput) (catalog.Enum, error) {
	m.t.Helper()
	if m.CreateFunc == nil {
		m.t.Fatal("unexpected Create call")
		panic("unreachable")
	}
	return m.CreateFunc(ctx, v)
}
func (m *storeMock) Update(ctx context.Context, id int32, v catalog.EnumInput) (catalog.Enum, error) {
	m.t.Helper()
	if m.UpdateFunc == nil {
		m.t.Fatal("unexpected Update call")
		panic("unreachable")
	}
	return m.UpdateFunc(ctx, id, v)
}
func (m *storeMock) Patch(ctx context.Context, id int32, p catalog.EnumPatch) (catalog.Enum, error) {
	m.t.Helper()
	if m.PatchFunc == nil {
		m.t.Fatal("unexpected Patch call")
		panic("unreachable")
	}
	return m.PatchFunc(ctx, id, p)
}
func (m *storeMock) Delete(ctx context.Context, id int32) error {
	m.t.Helper()
	if m.DeleteFunc == nil {
		m.t.Fatal("unexpected Delete call")
		panic("unreachable")
	}
	return m.DeleteFunc(ctx, id)
}
func (m *storeMock) List(ctx context.Context) ([]catalog.Enum, error) {
	m.t.Helper()
	if m.ListFunc == nil {
		m.t.Fatal("unexpected List call")
		panic("unreachable")
	}
	return m.ListFunc(ctx)
}
func (m *storeMock) Tree(ctx context.Context) ([]*catalog.EnumNode, error) {
	m.t.Helper()
	if m.TreeFunc == nil {
		m.t.Fatal("unexpected Tree call")
		panic("unreachable")
	}
	return m.TreeFunc(ctx)
}
func (m *storeMock) Ancestors(ctx context.Context, id int32) ([]catalog.Enum, error) {
	m.t.Helper()
	if m.AncestorsFunc == nil {
		m.t.Fatal("unexpected Ancestors call")
		panic("unreachable")
	}
	return m.AncestorsFunc(ctx, id)
}
func (m *storeMock) Descendants(ctx context.Context, id int32) ([]catalog.Enum, error) {
	m.t.Helper()
	if m.DescendantsFunc == nil {
		m.t.Fatal("unexpected Descendants call")
		panic("unreachable")
	}
	return m.DescendantsFunc(ctx, id)
}

type valueLister func(context.Context, *int32, bool, string, int, int) ([]catalog.EnumValue, int, error)

func (f valueLister) List(ctx context.Context, id *int32, d bool, s string, l, o int) ([]catalog.EnumValue, int, error) {
	return f(ctx, id, d, s, l, o)
}
func testHandler(t *testing.T) (*httpapi.Handler, *storeMock) {
	t.Helper()
	m := &storeMock{t: t}
	return httpapi.NewHandler(httpapi.Dependencies{Enums: m}), m
}
func ptr[T any](v T) *T { return &v }
