package categories_test

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"testing"

	"m/internal/catalog"
	"m/internal/httpapi/testutil"
)

func TestCategoryPut(t *testing.T) {
	for _, tc := range []struct {
		name   string
		err    error
		status int
		code   string
	}{
		{"success", nil, 200, ""},
		{"failure", errors.New("storage failed"), 500, "internal_error"},
		{"not_found", fmt.Errorf("wrapped: %w", catalog.ErrNotFound), 404, "category_not_found"},
		{"conflict", fmt.Errorf("wrapped: %w", catalog.ErrConflict), 409, "category_conflict"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h, m, _ := testHandler(t)
			var calls []string
			checkID := func(id int32) {
				t.Helper()
				if id != 7 {
					t.Fatalf("id = %d, want 7", id)
				}
			}
			result := catalog.Category{ID: 7, Name: "item", ShortName: "u"}
			m.UpdateFunc = func(ctx context.Context, id int32, value catalog.Category) (catalog.Category, error) {
				calls = append(calls, "Update")
				checkID(id)
				if value != (catalog.Category{ID: 7, Name: "item", ShortName: "u"}) {
					t.Fatalf("Update input = %+v", value)
				}
				return result, tc.err
			}

			w := testutil.Request(t, h, "PUT", "/api/v1/categories/7", `{"id":99,"name":"item","short_name":"u"}`, tc.status)
			if tc.code != "" {
				testutil.AssertErrorCode(t, w, tc.code)
			} else {
				testutil.AssertJSON(t, w, `{"id":7,"name":"item","short_name":"u"}`)
			}
			wantCalls := []string{"Update"}

			if !reflect.DeepEqual(calls, wantCalls) {
				t.Fatalf("calls = %v, want %v", calls, wantCalls)
			}
		})
	}
}
