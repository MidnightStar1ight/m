package units_test

import (
	"context"
	"testing"

	"m/internal/catalog"
	"m/internal/httpapi"
	"m/internal/httpapi/units"
)

// Unconfigured calls fail the test, so validation cannot silently reach storage.
type unitMock struct {
	t          *testing.T
	ListFunc   func(ctx context.Context) ([]catalog.Unit, error)
	GetFunc    func(ctx context.Context, id int32) (catalog.Unit, error)
	CreateFunc func(ctx context.Context, value catalog.Unit) (catalog.Unit, error)
	UpdateFunc func(ctx context.Context, id int32, value catalog.Unit) (catalog.Unit, error)
	DeleteFunc func(ctx context.Context, id int32) error
}

var _ units.Store = (*unitMock)(nil)

func (m *unitMock) List(ctx context.Context) ([]catalog.Unit, error) {
	m.t.Helper()
	if m.ListFunc == nil {
		m.t.Fatalf("unexpected unitMock.List call")
		panic("unreachable")
	}
	return m.ListFunc(ctx)
}
func (m *unitMock) Get(ctx context.Context, id int32) (catalog.Unit, error) {
	m.t.Helper()
	if m.GetFunc == nil {
		m.t.Fatalf("unexpected unitMock.Get call")
		panic("unreachable")
	}
	return m.GetFunc(ctx, id)
}
func (m *unitMock) Create(ctx context.Context, value catalog.Unit) (catalog.Unit, error) {
	m.t.Helper()
	if m.CreateFunc == nil {
		m.t.Fatalf("unexpected unitMock.Create call")
		panic("unreachable")
	}
	return m.CreateFunc(ctx, value)
}
func (m *unitMock) Update(ctx context.Context, id int32, value catalog.Unit) (catalog.Unit, error) {
	m.t.Helper()
	if m.UpdateFunc == nil {
		m.t.Fatalf("unexpected unitMock.Update call")
		panic("unreachable")
	}
	return m.UpdateFunc(ctx, id, value)
}
func (m *unitMock) Delete(ctx context.Context, id int32) error {
	m.t.Helper()
	if m.DeleteFunc == nil {
		m.t.Fatalf("unexpected unitMock.Delete call")
		panic("unreachable")
	}
	return m.DeleteFunc(ctx, id)
}

func testHandler(t *testing.T) (*httpapi.Handler, *unitMock) {
	t.Helper()
	m := &unitMock{t: t}
	return httpapi.NewHandler(httpapi.Dependencies{Units: m}), m
}
