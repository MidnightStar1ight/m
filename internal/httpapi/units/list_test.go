package units_test

import (
	"context"
	"errors"
	"testing"

	"m/internal/catalog"
	"m/internal/httpapi/testutil"
)

func TestUnitsList(t *testing.T) {
	for _, failure := range []bool{false, true} {
		name := "success"
		if failure {
			name = "failure"
		}
		t.Run(name, func(t *testing.T) {
			h, u := testHandler(t)
			calls := 0
			u.ListFunc = func(context.Context) ([]catalog.Unit, error) {
				calls++
				if failure {
					return nil, errors.New("list failed")
				}
				return []catalog.Unit{{ID: 7, Name: "gram"}}, nil
			}
			status := 200
			if failure {
				status = 500
			}
			w := testutil.Request(t, h, "GET", "/api/v1/units", "", status)
			if failure {
				testutil.AssertErrorCode(t, w, "internal_error")
			} else {
				testutil.AssertJSON(t, w, `[{"id":7,"name":"gram"}]`)
			}
			if calls != 1 {
				t.Fatalf("List calls = %d", calls)
			}
		})
	}
}
