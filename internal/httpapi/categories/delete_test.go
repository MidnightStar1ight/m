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

func TestCategoryDelete(t *testing.T) {
	for _, tc := range []struct {
		name   string
		err    error
		status int
		code   string
	}{
		{"success", nil, 204, ""},
		{"failure", errors.New("storage failed"), 500, "internal_error"},
		{"not_found", fmt.Errorf("wrapped: %w", catalog.ErrNotFound), 404, "category_not_found"},
		{"conflict", fmt.Errorf("wrapped: %w", catalog.ErrConflict), 409, "category_has_children"},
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

			m.DeleteFunc = func(ctx context.Context, id int32) error {
				calls = append(calls, "Delete")
				checkID(id)
				return tc.err
			}

			w := testutil.Request(t, h, "DELETE", "/api/v1/categories/7", `{"name":"item","short_name":"u"}`, tc.status)
			if tc.code != "" {
				testutil.AssertErrorCode(t, w, tc.code)
			} else {
				if w.Body.Len() != 0 {
					t.Fatalf("DELETE response body = %s", w.Body.String())
				}
			}
			wantCalls := []string{"Delete"}

			if !reflect.DeepEqual(calls, wantCalls) {
				t.Fatalf("calls = %v, want %v", calls, wantCalls)
			}
		})
	}
}
