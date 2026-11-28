package operations_test

import (
	"fmt"
	"m/internal/httpapi/testutil"
	"m/internal/operations"
	"testing"
)

func TestHOIntegrationSearch(t *testing.T) {
	_, _, h := integrationDB(t)
	// One actor in two roles must not duplicate operations, including pagination totals.
	testutil.Request(t, h, "PUT", "/api/v1/ho/1/roles/1", `{"shd_id":1}`, 200)
	for _, tc := range []struct {
		query string
		ids   []int32
		total int
	}{
		{"?shd_id=1", []int32{1, 2}, 2},
		{"?shd_id=1&role_id=2", []int32{1}, 1},
		{"?shd_id=3&role_id=3", []int32{}, 0},
		{"?role_id=5", []int32{3}, 1},
		{"?date_from=2026-11-20T07:00:00Z&date_to=2026-11-21T11:30:00Z", []int32{1}, 1},
		{"?date_from=2026-11-21T11:30:00Z", []int32{2, 3}, 2},
		{"?search=продажа&category_id=2", []int32{2}, 1},
		{"?search=%25", []int32{}, 0},
		{"?shd_id=1&limit=1&page=2", []int32{2}, 2},
		{"?limit=1&page=100", []int32{}, 3},
		{"?category_id=99999", []int32{}, 0},
	} {
		page := request[operations.Page[operations.HO]](t, h, "GET", "/api/v1/ho"+tc.query, "", 200)
		if page.Pagination.Total != tc.total || len(page.Data) != len(tc.ids) {
			t.Fatalf("%s: %+v", tc.query, page)
		}
		for i, v := range page.Data {
			if v.ID != tc.ids[i] {
				t.Fatalf("%s: %+v", tc.query, page)
			}
		}
	}
	parent := request[operations.Category](t, h, "POST", "/api/v1/ho-categories", `{"name":"Общие"}`, 201)
	testutil.Request(t, h, "PATCH", "/api/v1/ho-categories/1", fmt.Sprintf(`{"parent_id":%d}`, parent.ID), 200)
	path := idPath("ho-categories", parent.ID) + "/ho"
	exact := request[operations.Page[operations.HO]](t, h, "GET", path, "", 200)
	all := request[operations.Page[operations.HO]](t, h, "GET", path+"?include_descendants=true", "", 200)
	if exact.Pagination.Total != 0 || all.Pagination.Total != 1 || all.Data[0].ID != 1 {
		t.Fatal("descendant filter")
	}
	reverse := request[operations.Page[operations.HO]](t, h, "GET", "/api/v1/shd/1/ho?role_id=2", "", 200)
	if reverse.Pagination.Total != 1 || reverse.Data[0].ID != 1 {
		t.Fatal(reverse)
	}
	actors := request[operations.Page[operations.SHD]](t, h, "GET", "/api/v1/shd-categories/1/shd?include_descendants=true", "", 200)
	if actors.Pagination.Total != 4 {
		t.Fatal(actors)
	}
	roles := request[operations.Page[operations.Role]](t, h, "GET", "/api/v1/ho-categories/1/roles?search=получатель", "", 200)
	if roles.Pagination.Total != 1 || roles.Data[0].ID != 2 {
		t.Fatal(roles)
	}
	for _, path := range []string{"/api/v1/ho-categories/99999/ho", "/api/v1/shd-categories/99999/shd", "/api/v1/ho-categories/99999/roles", "/api/v1/shd/99999/ho"} {
		testutil.Request(t, h, "GET", path, "", 404)
	}
	// Empty category has no inherited roles or implicit assignments.
	op := request[operations.HO](t, h, "POST", "/api/v1/ho", fmt.Sprintf(`{"category_id":%d,"name":"Без ролей","operation_date":"2026-01-01T00:00:00Z"}`, parent.ID), 201)
	w := testutil.Request(t, h, "GET", idPath("ho", op.ID)+"/roles", "", 200)
	testutil.AssertJSON(t, w, "[]")
}
