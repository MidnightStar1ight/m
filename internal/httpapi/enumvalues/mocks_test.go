package enumvalues_test

import (
	"context"
	"m/internal/catalog"
	"m/internal/httpapi"
	"m/internal/httpapi/enumvalues"
	"testing"
)

type storeMock struct {
	t          *testing.T
	GetFunc    func(ctx context.Context, id int32) (catalog.EnumValue, error)
	CreateFunc func(ctx context.Context, v catalog.EnumValueInput) (catalog.EnumValue, error)
	UpdateFunc func(ctx context.Context, id int32, v catalog.EnumValueInput) (catalog.EnumValue, error)
	PatchFunc  func(ctx context.Context, id int32, p catalog.EnumValuePatch) (catalog.EnumValue, error)
	DeleteFunc func(ctx context.Context, id int32) error
	ListFunc   func(ctx context.Context, id *int32, descendants bool, search string, limit, offset int) ([]catalog.EnumValue, int, error)
}

var _ enumvalues.Store = (*storeMock)(nil)

func (m *storeMock) Get(ctx context.Context, id int32) (catalog.EnumValue, error) {
	m.t.Helper()
	if m.GetFunc == nil {
		m.t.Fatal("unexpected Get call")
		panic("unreachable")
	}
	return m.GetFunc(ctx, id)
}
func (m *storeMock) Create(ctx context.Context, v catalog.EnumValueInput) (catalog.EnumValue, error) {
	m.t.Helper()
	if m.CreateFunc == nil {
		m.t.Fatal("unexpected Create call")
		panic("unreachable")
	}
	return m.CreateFunc(ctx, v)
}
func (m *storeMock) Update(ctx context.Context, id int32, v catalog.EnumValueInput) (catalog.EnumValue, error) {
	m.t.Helper()
	if m.UpdateFunc == nil {
		m.t.Fatal("unexpected Update call")
		panic("unreachable")
	}
	return m.UpdateFunc(ctx, id, v)
}
func (m *storeMock) Patch(ctx context.Context, id int32, p catalog.EnumValuePatch) (catalog.EnumValue, error) {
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
func (m *storeMock) List(ctx context.Context, id *int32, descendants bool, search string, limit, offset int) ([]catalog.EnumValue, int, error) {
	m.t.Helper()
	if m.ListFunc == nil {
		m.t.Fatal("unexpected List call")
		panic("unreachable")
	}
	return m.ListFunc(ctx, id, descendants, search, limit, offset)
}
func testHandler(t *testing.T) (*httpapi.Handler, *storeMock) {
	t.Helper()
	m := &storeMock{t: t}
	return httpapi.NewHandler(httpapi.Dependencies{EnumValues: m}), m
}
func ptr[T any](v T) *T { return &v }
