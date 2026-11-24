package categories_test

import (
	"context"
	"testing"

	"m/internal/catalog"
	"m/internal/httpapi"
	"m/internal/httpapi/categories"
)

// Unconfigured calls fail the test, so validation cannot silently reach storage.
type categoryMock struct {
	t               *testing.T
	ListFunc        func(ctx context.Context) ([]catalog.Category, error)
	GetFunc         func(ctx context.Context, id int32) (catalog.Category, error)
	CreateFunc      func(ctx context.Context, value catalog.Category) (catalog.Category, error)
	UpdateFunc      func(ctx context.Context, id int32, value catalog.Category) (catalog.Category, error)
	PatchFunc       func(ctx context.Context, id int32, fields map[string]any) (catalog.Category, error)
	DeleteFunc      func(ctx context.Context, id int32) error
	TreeFunc        func(ctx context.Context, products bool) ([]*catalog.CategoryNode, error)
	DescendantsFunc func(ctx context.Context, id int32) ([]catalog.Category, error)
	AncestorsFunc   func(ctx context.Context, id int32) ([]catalog.Category, error)
}

var _ categories.Store = (*categoryMock)(nil)

func (m *categoryMock) List(ctx context.Context) ([]catalog.Category, error) {
	m.t.Helper()
	if m.ListFunc == nil {
		m.t.Fatalf("unexpected categoryMock.List call")
		panic("unreachable")
	}
	return m.ListFunc(ctx)
}
func (m *categoryMock) Get(ctx context.Context, id int32) (catalog.Category, error) {
	m.t.Helper()
	if m.GetFunc == nil {
		m.t.Fatalf("unexpected categoryMock.Get call")
		panic("unreachable")
	}
	return m.GetFunc(ctx, id)
}
func (m *categoryMock) Create(ctx context.Context, value catalog.Category) (catalog.Category, error) {
	m.t.Helper()
	if m.CreateFunc == nil {
		m.t.Fatalf("unexpected categoryMock.Create call")
		panic("unreachable")
	}
	return m.CreateFunc(ctx, value)
}
func (m *categoryMock) Update(ctx context.Context, id int32, value catalog.Category) (catalog.Category, error) {
	m.t.Helper()
	if m.UpdateFunc == nil {
		m.t.Fatalf("unexpected categoryMock.Update call")
		panic("unreachable")
	}
	return m.UpdateFunc(ctx, id, value)
}
func (m *categoryMock) Patch(ctx context.Context, id int32, fields map[string]any) (catalog.Category, error) {
	m.t.Helper()
	if m.PatchFunc == nil {
		m.t.Fatalf("unexpected categoryMock.Patch call")
		panic("unreachable")
	}
	return m.PatchFunc(ctx, id, fields)
}
func (m *categoryMock) Delete(ctx context.Context, id int32) error {
	m.t.Helper()
	if m.DeleteFunc == nil {
		m.t.Fatalf("unexpected categoryMock.Delete call")
		panic("unreachable")
	}
	return m.DeleteFunc(ctx, id)
}
func (m *categoryMock) Tree(ctx context.Context, products bool) ([]*catalog.CategoryNode, error) {
	m.t.Helper()
	if m.TreeFunc == nil {
		m.t.Fatalf("unexpected categoryMock.Tree call")
		panic("unreachable")
	}
	return m.TreeFunc(ctx, products)
}
func (m *categoryMock) Descendants(ctx context.Context, id int32) ([]catalog.Category, error) {
	m.t.Helper()
	if m.DescendantsFunc == nil {
		m.t.Fatalf("unexpected categoryMock.Descendants call")
		panic("unreachable")
	}
	return m.DescendantsFunc(ctx, id)
}
func (m *categoryMock) Ancestors(ctx context.Context, id int32) ([]catalog.Category, error) {
	m.t.Helper()
	if m.AncestorsFunc == nil {
		m.t.Fatalf("unexpected categoryMock.Ancestors call")
		panic("unreachable")
	}
	return m.AncestorsFunc(ctx, id)
}

type productListerMock struct {
	t        *testing.T
	ListFunc func(context.Context, *int32, bool, string, int, int) ([]catalog.Product, int, error)
}

var _ categories.ProductLister = (*productListerMock)(nil)

func (m *productListerMock) List(ctx context.Context, id *int32, descendants bool, search string, limit, offset int) ([]catalog.Product, int, error) {
	m.t.Helper()
	if m.ListFunc == nil {
		m.t.Fatal("unexpected product List call")
		panic("unreachable")
	}
	return m.ListFunc(ctx, id, descendants, search, limit, offset)
}

func testHandler(t *testing.T) (*httpapi.Handler, *categoryMock, *productListerMock) {
	t.Helper()
	m := &categoryMock{t: t}
	p := &productListerMock{t: t}
	return httpapi.NewHandler(httpapi.Dependencies{Categories: m, CategoryProducts: p}), m, p
}
