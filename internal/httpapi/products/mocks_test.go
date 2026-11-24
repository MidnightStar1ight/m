package products_test

import (
	"context"
	"testing"

	"m/internal/catalog"
	"m/internal/httpapi"
	"m/internal/httpapi/products"
)

// Unconfigured calls fail the test, so validation cannot silently reach storage.
type productMock struct {
	t          *testing.T
	ListFunc   func(ctx context.Context, categoryID *int32, descendants bool, search string, limit, offset int) ([]catalog.Product, int, error)
	GetFunc    func(ctx context.Context, id int32) (catalog.Product, error)
	CreateFunc func(ctx context.Context, value catalog.Product) (catalog.Product, error)
	UpdateFunc func(ctx context.Context, id int32, value catalog.Product) (catalog.Product, error)
	PatchFunc  func(ctx context.Context, id int32, fields map[string]any) (catalog.Product, error)
	DeleteFunc func(ctx context.Context, id int32) error
}

var _ products.Store = (*productMock)(nil)

func (m *productMock) List(ctx context.Context, categoryID *int32, descendants bool, search string, limit, offset int) ([]catalog.Product, int, error) {
	m.t.Helper()
	if m.ListFunc == nil {
		m.t.Fatalf("unexpected productMock.List call")
		panic("unreachable")
	}
	return m.ListFunc(ctx, categoryID, descendants, search, limit, offset)
}
func (m *productMock) Get(ctx context.Context, id int32) (catalog.Product, error) {
	m.t.Helper()
	if m.GetFunc == nil {
		m.t.Fatalf("unexpected productMock.Get call")
		panic("unreachable")
	}
	return m.GetFunc(ctx, id)
}
func (m *productMock) Create(ctx context.Context, value catalog.Product) (catalog.Product, error) {
	m.t.Helper()
	if m.CreateFunc == nil {
		m.t.Fatalf("unexpected productMock.Create call")
		panic("unreachable")
	}
	return m.CreateFunc(ctx, value)
}
func (m *productMock) Update(ctx context.Context, id int32, value catalog.Product) (catalog.Product, error) {
	m.t.Helper()
	if m.UpdateFunc == nil {
		m.t.Fatalf("unexpected productMock.Update call")
		panic("unreachable")
	}
	return m.UpdateFunc(ctx, id, value)
}
func (m *productMock) Patch(ctx context.Context, id int32, fields map[string]any) (catalog.Product, error) {
	m.t.Helper()
	if m.PatchFunc == nil {
		m.t.Fatalf("unexpected productMock.Patch call")
		panic("unreachable")
	}
	return m.PatchFunc(ctx, id, fields)
}
func (m *productMock) Delete(ctx context.Context, id int32) error {
	m.t.Helper()
	if m.DeleteFunc == nil {
		m.t.Fatalf("unexpected productMock.Delete call")
		panic("unreachable")
	}
	return m.DeleteFunc(ctx, id)
}

func testHandler(t *testing.T) (*httpapi.Handler, *productMock) {
	t.Helper()
	m := &productMock{t: t}
	return httpapi.NewHandler(httpapi.Dependencies{Products: m}), m
}
