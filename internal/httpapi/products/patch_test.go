package products_test

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"testing"

	"m/internal/catalog"
	"m/internal/httpapi/testutil"
)

func TestProductPatch(t *testing.T) {
	for _, tc := range []struct {
		name   string
		err    error
		status int
		code   string
	}{
		{"success", nil, 200, ""},
		{"failure", errors.New("storage failed"), 500, "internal_error"},
		{"not_found", fmt.Errorf("wrapped: %w", catalog.ErrNotFound), 404, "product_not_found"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h, m := testHandler(t)
			var calls []string
			checkID := func(id int32) {
				t.Helper()
				if id != 7 {
					t.Fatalf("id = %d, want 7", id)
				}
			}
			result := catalog.Product{ID: 7, Name: "item", ShortName: "u"}
			m.PatchFunc = func(ctx context.Context, id int32, fields map[string]any) (catalog.Product, error) {
				calls = append(calls, "Patch")
				checkID(id)
				if !reflect.DeepEqual(fields, map[string]any{"name": "item", "short_name": "u"}) {
					t.Fatalf("Patch input = %#v", fields)
				}
				return result, tc.err
			}

			w := testutil.Request(t, h, "PATCH", "/api/v1/products/7", `{"name":"item","short_name":"u"}`, tc.status)
			if tc.code != "" {
				testutil.AssertErrorCode(t, w, tc.code)
			} else {
				testutil.AssertJSON(t, w, `{"id":7,"name":"item","short_name":"u"}`)
			}
			wantCalls := []string{"Patch"}

			if !reflect.DeepEqual(calls, wantCalls) {
				t.Fatalf("calls = %v, want %v", calls, wantCalls)
			}
		})
	}
}
