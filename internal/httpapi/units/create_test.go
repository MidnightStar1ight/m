package units_test

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"m/internal/catalog"
	"m/internal/httpapi/testutil"
)

func TestUnitCreate(t *testing.T) {
	for _, tc := range []struct {
		name   string
		err    error
		status int
		code   string
	}{
		{"success", nil, 201, ""},
		{"failure", errors.New("storage failed"), 500, "internal_error"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h, m := testHandler(t)
			var calls []string

			result := catalog.Unit{ID: 7, Name: "item", ShortName: "u"}
			m.CreateFunc = func(ctx context.Context, value catalog.Unit) (catalog.Unit, error) {
				calls = append(calls, "Create")
				if value != (catalog.Unit{Name: "item", ShortName: "u"}) {
					t.Fatalf("Create input = %+v", value)
				}
				return result, tc.err
			}

			w := testutil.Request(t, h, "POST", "/api/v1/units", `{"name":"item","short_name":"u"}`, tc.status)
			if tc.code != "" {
				testutil.AssertErrorCode(t, w, tc.code)
			} else {
				testutil.AssertJSON(t, w, `{"id":7,"name":"item","short_name":"u"}`)
			}
			wantCalls := []string{"Create"}

			if !reflect.DeepEqual(calls, wantCalls) {
				t.Fatalf("calls = %v, want %v", calls, wantCalls)
			}
		})
	}
}
