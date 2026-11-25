package productparametervalues_test

import (
	"context"
	"m/internal/catalog"
	"m/internal/httpapi"
	"m/internal/httpapi/productparametervalues"
	"testing"
)

type storeMock struct {
	t                     *testing.T
	GetFunc               func(ctx context.Context, id int32) (catalog.ProductParameterValue, error)
	CreateFunc            func(ctx context.Context, v catalog.ProductParameterValueInput) (catalog.ProductParameterValue, error)
	UpdateFunc            func(ctx context.Context, id int32, v catalog.ProductParameterValueInput) (catalog.ProductParameterValue, error)
	PatchFunc             func(ctx context.Context, id int32, p catalog.ProductParameterValuePatch) (catalog.ProductParameterValue, error)
	DeleteFunc            func(ctx context.Context, id int32) error
	ListFunc              func(ctx context.Context, f catalog.ProductParameterValueFilter) ([]catalog.ProductParameterValue, int, error)
	ListForProductFunc    func(ctx context.Context, id int32, f catalog.ProductParameterValueFilter) ([]catalog.ProductParameterValue, int, error)
	ReplaceForProductFunc func(ctx context.Context, id int32, input catalog.ReplaceParameterValuesInput) ([]catalog.ProductParameterValue, error)
}

var _ productparametervalues.Store = (*storeMock)(nil)

func (m *storeMock) Get(ctx context.Context, id int32) (catalog.ProductParameterValue, error) {
	m.t.Helper()
	if m.GetFunc == nil {
		m.t.Fatalf("unexpected Get call")
		panic("unreachable")
	}
	return m.GetFunc(ctx, id)
}
func (m *storeMock) Create(ctx context.Context, v catalog.ProductParameterValueInput) (catalog.ProductParameterValue, error) {
	m.t.Helper()
	if m.CreateFunc == nil {
		m.t.Fatalf("unexpected Create call")
		panic("unreachable")
	}
	return m.CreateFunc(ctx, v)
}
func (m *storeMock) Update(ctx context.Context, id int32, v catalog.ProductParameterValueInput) (catalog.ProductParameterValue, error) {
	m.t.Helper()
	if m.UpdateFunc == nil {
		m.t.Fatalf("unexpected Update call")
		panic("unreachable")
	}
	return m.UpdateFunc(ctx, id, v)
}
func (m *storeMock) Patch(ctx context.Context, id int32, p catalog.ProductParameterValuePatch) (catalog.ProductParameterValue, error) {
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
func (m *storeMock) List(ctx context.Context, f catalog.ProductParameterValueFilter) ([]catalog.ProductParameterValue, int, error) {
	m.t.Helper()
	if m.ListFunc == nil {
		m.t.Fatalf("unexpected List call")
		panic("unreachable")
	}
	return m.ListFunc(ctx, f)
}
func (m *storeMock) ListForProduct(ctx context.Context, id int32, f catalog.ProductParameterValueFilter) ([]catalog.ProductParameterValue, int, error) {
	m.t.Helper()
	if m.ListForProductFunc == nil {
		m.t.Fatalf("unexpected ListForProduct call")
		panic("unreachable")
	}
	return m.ListForProductFunc(ctx, id, f)
}
func (m *storeMock) ReplaceForProduct(ctx context.Context, id int32, input catalog.ReplaceParameterValuesInput) ([]catalog.ProductParameterValue, error) {
	m.t.Helper()
	if m.ReplaceForProductFunc == nil {
		m.t.Fatalf("unexpected ReplaceForProduct call")
		panic("unreachable")
	}
	return m.ReplaceForProductFunc(ctx, id, input)
}
func testHandler(t *testing.T) (*httpapi.Handler, *storeMock) {
	t.Helper()
	m := &storeMock{t: t}
	return httpapi.NewHandler(httpapi.Dependencies{ProductParameterValues: m}), m
}
func ptr[T any](v T) *T { return &v }
