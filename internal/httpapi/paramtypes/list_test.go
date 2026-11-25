package paramtypes_test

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
			m.ListFunc = func(context.Context) ([]catalog.ParamType, error) {
				calls++
				if failure {
					return nil, errors.New("failed")
				}
				return []catalog.ParamType{}, nil
			}
			status := 200
			if failure {
				status = 500
			}
			w := testutil.Request(t, h, "GET", "/api/v1/param-types", "", status)
			if failure {
				testutil.AssertErrorCode(t, w, "internal_error")
			} else {
				testutil.AssertJSON(t, w, "[]")
			}
			if calls != 1 {
				t.Fatalf("calls=%d", calls)
			}
		})
	}
}
