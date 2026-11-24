package enums_test

import (
	"context"
	"errors"
	"m/internal/catalog"
	"m/internal/httpapi"
	"m/internal/httpapi/testutil"
	"testing"
)

func TestValues(t *testing.T) {
	for _, name := range []string{"success", "missing_enum", "list_failure"} {
		t.Run(name, func(t *testing.T) {
			m := &storeMock{t: t}
			getCalls, listCalls := 0, 0
			m.GetFunc = func(ctx context.Context, id int32) (catalog.Enum, error) {
				getCalls++
				if id != 7 {
					t.Fatal(id)
				}
				if name == "missing_enum" {
					return catalog.Enum{}, catalog.ErrNotFound
				}
				return catalog.Enum{ID: 7}, nil
			}
			lister := valueLister(func(ctx context.Context, id *int32, d bool, s string, l, o int) ([]catalog.EnumValue, int, error) {
				listCalls++
				if id == nil || *id != 7 || !d || s != "vanilla" || l != 10 || o != 20 {
					t.Fatal("incorrect filter")
				}
				if name == "list_failure" {
					return nil, 0, errors.New("list failed")
				}
				return []catalog.EnumValue{}, 23, nil
			})
			h := httpapi.NewHandler(httpapi.Dependencies{Enums: m, EnumValueLister: lister})
			status := 200
			if name == "missing_enum" {
				status = 404
			}
			if name == "list_failure" {
				status = 500
			}
			w := testutil.Request(t, h, "GET", "/api/v1/enums/7/values?include_descendants=true&search=%20vanilla%20&page=3&limit=10", "", status)
			switch name {
			case "success":
				testutil.AssertJSON(t, w, `{"data":[],"pagination":{"page":3,"limit":10,"total":23}}`)
			case "missing_enum":
				testutil.AssertErrorCode(t, w, "enum_not_found")
			case "list_failure":
				testutil.AssertErrorCode(t, w, "internal_error")
			}
			wantList := 1
			if name == "missing_enum" {
				wantList = 0
			}
			if getCalls != 1 || listCalls != wantList {
				t.Fatalf("calls=%d,%d", getCalls, listCalls)
			}
		})
	}
}

func TestInvalidQueries(t *testing.T) {
	for _, tc := range []struct{ url, code string }{
		{"/api/v1/enums/0/values", "invalid_id"},
		{"/api/v1/enums/0/ancestors", "invalid_id"},
		{"/api/v1/enums/0/descendants", "invalid_id"},
		{"/api/v1/enums/7/values?limit=101", "invalid_pagination"},
		{"/api/v1/enums/7/values?include_descendants=yes", "invalid_query"},
	} {
		t.Run(tc.url, func(t *testing.T) {
			h, _ := testHandler(t)
			testutil.AssertErrorCode(t, testutil.Request(t, h, "GET", tc.url, "", 400), tc.code)
		})
	}
}
