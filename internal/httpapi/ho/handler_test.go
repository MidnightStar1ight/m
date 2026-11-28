package ho_test

import (
	"context"
	"m/internal/httpapi"
	"m/internal/httpapi/ho"
	"m/internal/httpapi/testutil"
	"m/internal/operations"
	"testing"
)

type storeMock struct {
	ho.Store
	list  func(context.Context, operations.Filter) (operations.Page[operations.HO], error)
	actor func(context.Context, int32, int32, operations.ActorInput) (operations.Assignment, error)
}

func (m *storeMock) List(ctx context.Context, f operations.Filter) (operations.Page[operations.HO], error) {
	return m.list(ctx, f)
}
func (m *storeMock) SetActor(ctx context.Context, id, role int32, v operations.ActorInput) (operations.Assignment, error) {
	return m.actor(ctx, id, role, v)
}
func TestListFilterForwarding(t *testing.T) {
	m := &storeMock{list: func(_ context.Context, f operations.Filter) (operations.Page[operations.HO], error) {
		if f.CategoryID == nil || *f.CategoryID != 7 || !f.IncludeDescendants || f.SHDID == nil || *f.SHDID != 2 || f.RoleID == nil || *f.RoleID != 3 || f.Search != "abc" || f.Limit != 10 || f.Offset != 20 || f.DateFrom == nil || f.DateTo == nil {
			t.Fatalf("filter: %+v", f)
		}
		return operations.Page[operations.HO]{Data: []operations.HO{}, Pagination: operations.Pagination{Page: 3, Limit: 10, Total: 25}}, nil
	}}
	h := httpapi.NewHandler(httpapi.Dependencies{HO: m})
	w := testutil.Request(t, h, "GET", "/api/v1/ho?category_id=7&include_descendants=true&shd_id=2&role_id=3&search=%20abc%20&page=3&limit=10&date_from=2026-01-01T00:00:00Z&date_to=2026-02-01T00:00:00Z", "", 200)
	testutil.AssertJSON(t, w, `{"data":[],"pagination":{"page":3,"limit":10,"total":25}}`)
}
func TestSetActorAndClear(t *testing.T) {
	for _, body := range []string{`{"shd_id":2}`, `{"shd_id":null}`} {
		called := false
		m := &storeMock{actor: func(_ context.Context, id, role int32, v operations.ActorInput) (operations.Assignment, error) {
			called = true
			if id != 7 || role != 3 || !v.SHDID.Present {
				t.Fatal("incorrect assignment arguments")
			}
			if body == `{"shd_id":null}` && v.SHDID.Value != nil {
				t.Fatal("null was lost")
			}
			if body == `{"shd_id":2}` && (v.SHDID.Value == nil || *v.SHDID.Value != 2) {
				t.Fatal("actor ID was lost")
			}
			return operations.Assignment{HOID: id, RoleID: role, CategoryID: 1, RoleName: "Role", SHDID: v.SHDID.Value}, nil
		}}
		h := httpapi.NewHandler(httpapi.Dependencies{HO: m})
		testutil.Request(t, h, "PUT", "/api/v1/ho/7/roles/3", body, 200)
		if !called {
			t.Fatal("store was not called")
		}
	}
}
