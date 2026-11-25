package classparameters_test

import (
	"context"
	"m/internal/catalog"
	"m/internal/httpapi/testutil"
	"testing"
)

func TestNestedList(t *testing.T) {
	for _, missing := range []bool{false, true} {
		t.Run(map[bool]string{false: "exists", true: "missing"}[missing], func(t *testing.T) {
			h, m := testHandler(t)
			calls := 0
			m.ListForCategoryFunc = func(ctx context.Context, id int32, f catalog.ClassParameterFilter) ([]catalog.ClassParameter, int, error) {
				calls++
				if id != 7 || f.Limit != 20 || f.Offset != 0 {
					t.Fatalf("id=%d filter=%+v", id, f)
				}
				if missing {
					return nil, 0, catalog.ErrNotFound
				}
				return []catalog.ClassParameter{}, 0, nil
			}
			status := 200
			if missing {
				status = 404
			}
			w := testutil.Request(t, h, "GET", "/api/v1/categories/7/class-parameters", "", status)
			if !missing {
				testutil.AssertJSON(t, w, `{"data":[],"pagination":{"page":1,"limit":20,"total":0}}`)
			}
			if calls != 1 {
				t.Fatalf("calls=%d", calls)
			}
		})
	}
}
func TestInvalidListQueries(t *testing.T) {
	for _, query := range []string{"?limit=0", "?page=-1", "?category_id=0", "?category_id=1&category_id=2", "?parameter_id=abc", "?is_required=1", "?include_inherited=true"} {
		h, _ := testHandler(t)
		testutil.Request(t, h, "GET", "/api/v1/class-parameters"+query, "", 400)
	}
	h, _ := testHandler(t)
	testutil.Request(t, h, "GET", "/api/v1/categories/7/class-parameters?category_id=9", "", 400)
}
