package specifications_test

import (
	"context"
	"encoding/json"
	"fmt"
	"m/internal/catalog"
	"m/internal/httpapi"
	"m/internal/httpapi/specifications"
	"m/internal/httpapi/testutil"
	"net/http"
	"testing"
)

type mock struct {
	specifications.Store
	requirements func(context.Context, int32, catalog.RequirementsInput) (catalog.Requirements, error)
	version      func(context.Context, int32, string) (catalog.Product, error)
}

func (m mock) Requirements(c context.Context, id int32, v catalog.RequirementsInput) (catalog.Requirements, error) {
	return m.requirements(c, id, v)
}
func (m mock) NewVersion(c context.Context, id int32, s string) (catalog.Product, error) {
	return m.version(c, id, s)
}
func TestRequirementsQuery(t *testing.T) {
	calls := 0
	m := mock{requirements: func(ctx context.Context, id int32, v catalog.RequirementsInput) (catalog.Requirements, error) {
		calls++
		if id != 7 || v.Quantity != "0.123456" || v.GroupBy != "component" || v.CategoryID == nil || *v.CategoryID != 20 || !v.IncludeDescendants {
			t.Fatalf("input: %d %+v", id, v)
		}
		return catalog.Requirements{Quantity: json.Number("0.123456"), Data: []catalog.Requirement{}}, nil
	}}
	h := httpapi.NewHandler(httpapi.Dependencies{Specifications: m})
	testutil.Request(t, h, "GET", "/api/v1/products/7/requirements?quantity=0.123456&group_by=component&category_id=20&include_descendants=true", "", 200)
	if calls != 1 {
		t.Fatal(calls)
	}
}
func TestVersionResponses(t *testing.T) {
	for _, tc := range []struct {
		err    error
		status int
	}{{nil, 201}, {catalog.ErrInvalid, 400}, {catalog.ErrNotFound, 404}, {catalog.ErrConflict, 409}, {fmt.Errorf("private database detail"), 500}} {
		t.Run(fmt.Sprint(tc.status), func(t *testing.T) {
			h := httpapi.NewHandler(httpapi.Dependencies{Specifications: mock{version: func(ctx context.Context, id int32, s string) (catalog.Product, error) {
				if id != 7 || s != "New revision" {
					t.Fatal(id, s)
				}
				return catalog.Product{ID: 42, Name: "New"}, tc.err
			}}})
			w := testutil.Request(t, h, "POST", "/api/v1/products/7/versions", `{"change_description":" New revision "}`, tc.status)
			if tc.status == 201 && w.Header().Get("Location") != "/api/v1/products/42" {
				t.Fatal("missing Location")
			}
		})
	}
}
func TestInvalidRequests(t *testing.T) {
	// No store is supplied: any accidental storage call would return 500, failing the test.
	h := httpapi.NewHandler(httpapi.Dependencies{})
	cases := []struct{ method, path, body string }{
		{"PUT", "specification", `{}`},
		{"PUT", "specification", `{"items":null}`},
		{"PUT", "specification", `{"items":[],"extra":1}`},
		{"PUT", "specification", `{"items":[{"component_id":27,"quantity":0,"for_quantity":1,"ei_id":1}]}`},
		{"PUT", "specification", `{"items":[{"component_id":27,"quantity":1,"for_quantity":0,"ei_id":1}]}`},
		{"PUT", "specification", `{"items":[{"component_id":27,"quantity":0.1234567,"for_quantity":1,"ei_id":1}]}`},
		{"PUT", "specification", `{"items":[{"component_id":27,"quantity":1,"for_quantity":1,"ei_id":1},{"component_id":27,"quantity":2,"for_quantity":1,"ei_id":1}]}`},
		{"POST", "versions", `{"change_description":" "}`},
		{"POST", "versions", `{"change_description":"ok","previous_version_id":2}`},
		{"POST", "modifications", `{"name":null}`},
		{"POST", "modifications", `{"name":"ok"}{}`},
	}
	for _, c := range cases {
		t.Run(c.path+c.body, func(t *testing.T) { testutil.Request(t, h, c.method, "/api/v1/products/7/"+c.path, c.body, 400) })
	}
	for _, query := range []string{"", "quantity=0", "quantity=-1", "quantity=NaN", "quantity=Infinity", "quantity=1e3", "quantity=0.0000001", "quantity=100000000000000", "quantity=1&group_by=bad", "quantity=1&group_by=", "quantity=1&category_id=", "quantity=1&include_descendants=true", "quantity=1&include_descendants=1", "quantity=1&quantity=2", "quantity=1&extra=2"} {
		t.Run(query, func(t *testing.T) { testutil.Request(t, h, "GET", "/api/v1/products/7/requirements?"+query, "", 400) })
	}
	for _, methodPath := range []struct{ method, path string }{{"GET", "bom"}, {"GET", "specification"}, {"GET", "versions"}, {"GET", "requirements"}, {"PUT", "specification"}, {"POST", "freeze"}, {"POST", "modifications"}, {"POST", "versions"}} {
		testutil.Request(t, h, methodPath.method, "/api/v1/products/0/"+methodPath.path, "", http.StatusBadRequest)
	}
}
