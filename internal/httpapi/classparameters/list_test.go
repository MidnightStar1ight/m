package classparameters_test

import (
	"context"
	"errors"
	"m/internal/catalog"
	"m/internal/httpapi/testutil"
	"testing"
)

func TestList(t *testing.T) {
	for _, failure := range []bool{false, true} {
		t.Run(map[bool]string{false: "success", true: "failure"}[failure], func(t *testing.T) {
			h, m := testHandler(t)
			calls := 0
			m.ListFunc = func(ctx context.Context, f catalog.ClassParameterFilter) ([]catalog.ClassParameter, int, error) {
				calls++
				if f.Limit != 10 || f.Offset != 20 || f.CategoryID == nil || *f.CategoryID != 3 || f.ParameterID == nil || *f.ParameterID != 2 || f.Required == nil || !*f.Required {
					t.Fatalf("filter=%+v", f)
				}
				if failure {
					return nil, 0, errors.New("failed")
				}
				return []catalog.ClassParameter{}, 12, nil
			}
			status := 200
			if failure {
				status = 500
			}
			w := testutil.Request(t, h, "GET", "/api/v1/class-parameters?category_id=3&parameter_id=2&is_required=true&limit=10&page=3", "", status)
			if failure {
				testutil.AssertErrorCode(t, w, "internal_error")
			} else {
				testutil.AssertJSON(t, w, `{"data":[],"pagination":{"page":3,"limit":10,"total":12}}`)
			}
			if calls != 1 {
				t.Fatalf("calls=%d", calls)
			}
		})
	}
}
