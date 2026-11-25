package classparameters_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"m/internal/catalog"
	"m/internal/httpapi/testutil"
	"testing"
)

func TestPatch(t *testing.T) {
	for _, tc := range []struct {
		name   string
		err    error
		status int
		code   string
	}{
		{"success", nil, 200, ""},
		{"failure", errors.New("storage failed"), 500, "internal_error"},
		{"not_found", fmt.Errorf("wrapped: %w", catalog.ErrNotFound), 404, "class_parameter_not_found"},
		{"conflict", fmt.Errorf("wrapped: %w", catalog.ErrConflict), 409, "class_parameter_conflict"},
		{"invalid", fmt.Errorf("wrapped: %w", catalog.ErrInvalid), 400, "validation_error"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h, m := testHandler(t)
			calls := 0
			input := catalog.ClassParameterInput{Name: "Protein", ParameterID: ptr(int32(2)), CategoryID: ptr(int32(3))}
			result := catalog.ClassParameter{ID: 7, ClassParameterInput: input}
			m.PatchFunc = func(ctx context.Context, id int32, p catalog.ClassParameterPatch) (catalog.ClassParameter, error) {
				calls++
				if id != 7 {
					t.Fatalf("id=%d", id)
				}
				if !p.SortOrder.Present || p.SortOrder.Value != nil {
					t.Fatalf("patch=%+v", p)
				}
				return result, tc.err
			}
			w := testutil.Request(t, h, "PATCH", "/api/v1/class-parameters/7", "{\"sort_order\":null}", tc.status)
			if tc.code != "" {
				testutil.AssertErrorCode(t, w, tc.code)
			} else {
				want, err := json.Marshal(result)
				if err != nil {
					t.Fatal(err)
				}
				testutil.AssertJSON(t, w, string(want))
			}
			if calls != 1 {
				t.Fatalf("calls=%d", calls)
			}
		})
	}
}
