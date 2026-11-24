package enumvalues_test

import (
	"context"
	"errors"
	"fmt"
	"m/internal/catalog"
	"m/internal/httpapi/testutil"
	"testing"
)

func TestDelete(t *testing.T) {
	for _, tc := range []struct {
		name   string
		err    error
		status int
		code   string
	}{
		{"success", nil, 204, ""},
		{"failure", errors.New("storage failed"), 500, "internal_error"},
		{"not_found", fmt.Errorf("wrapped: %w", catalog.ErrNotFound), 404, "enum_value_not_found"},
		{"conflict", fmt.Errorf("wrapped: %w", catalog.ErrConflict), 409, "enum_value_conflict"},
		{"invalid", fmt.Errorf("wrapped: %w", catalog.ErrInvalid), 400, "validation_error"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h, m := testHandler(t)
			calls := 0
			m.DeleteFunc = func(ctx context.Context, id int32) error {
				calls++
				if id != 7 {
					t.Fatalf("id=%d", id)
				}
				return tc.err
			}
			w := testutil.Request(t, h, "DELETE", "/api/v1/enum-values/7", `{"name":"Vanilla","enum_id":1,"string_value":"vanilla"}`, tc.status)
			if tc.code != "" {
				testutil.AssertErrorCode(t, w, tc.code)
			} else {
				if w.Body.Len() != 0 {
					t.Fatal("DELETE must have no body")
				}
			}
			if calls != 1 {
				t.Fatalf("calls=%d", calls)
			}
		})
	}
}
