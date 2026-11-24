package enumvalues_test

import (
	"context"
	"errors"
	"m/internal/catalog"
	"m/internal/httpapi/testutil"
	"testing"
)

func TestList(t *testing.T) {
	for _, filtered := range []bool{false, true} {
		for _, failure := range []bool{false, true} {
			name := "default"
			if filtered {
				name = "filtered"
			}
			if failure {
				name += "/failure"
			}
			t.Run(name, func(t *testing.T) {
				h, m := testHandler(t)
				calls := 0
				m.ListFunc = func(ctx context.Context, id *int32, d bool, s string, l, o int) ([]catalog.EnumValue, int, error) {
					calls++
					if filtered {
						if id == nil || *id != 7 || !d || s != "vanilla" || l != 10 || o != 20 {
							t.Fatal("wrong filtered arguments")
						}
					} else {
						if id != nil || d || s != "" || l != 20 || o != 0 {
							t.Fatal("wrong default arguments")
						}
					}
					if failure {
						return nil, 0, errors.New("list failed")
					}
					return []catalog.EnumValue{}, 23, nil
				}
				url := "/api/v1/enum-values"
				if filtered {
					url += "?enum_id=7&include_descendants=true&search=%20vanilla%20&page=3&limit=10"
				}
				status := 200
				if failure {
					status = 500
				}
				w := testutil.Request(t, h, "GET", url, "", status)
				if failure {
					testutil.AssertErrorCode(t, w, "internal_error")
				} else if filtered {
					testutil.AssertJSON(t, w, `{"data":[],"pagination":{"page":3,"limit":10,"total":23}}`)
				} else {
					testutil.AssertJSON(t, w, `{"data":[],"pagination":{"page":1,"limit":20,"total":23}}`)
				}
				if calls != 1 {
					t.Fatalf("calls=%d", calls)
				}
			})
		}
	}
}

func TestInvalidFilters(t *testing.T) {
	for _, tc := range []struct{ query, code string }{
		{"?limit=0", "invalid_pagination"},
		{"?page=9223372036854775807", "invalid_pagination"},
		{"?enum_id=", "invalid_enum_id"}, {"?enum_id=abc", "invalid_enum_id"}, {"?enum_id=0", "invalid_enum_id"},
		{"?enum_id=1&enum_id=2", "invalid_enum_id"}, {"?include_descendants=1", "invalid_query"},
		{"?include_descendants=true&include_descendants=false", "invalid_query"},
		{"?include_descendants=true", "invalid_query"},
	} {
		t.Run(tc.query, func(t *testing.T) {
			h, _ := testHandler(t)
			testutil.AssertErrorCode(t, testutil.Request(t, h, "GET", "/api/v1/enum-values"+tc.query, "", 400), tc.code)
		})
	}
}
