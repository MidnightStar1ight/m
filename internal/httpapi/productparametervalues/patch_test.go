package productparametervalues_test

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
		{"not_found", fmt.Errorf("wrapped: %w", catalog.ErrNotFound), 404, "product_parameter_value_not_found"},
		{"conflict", fmt.Errorf("wrapped: %w", catalog.ErrConflict), 409, "product_parameter_value_conflict"},
		{"invalid", fmt.Errorf("wrapped: %w", catalog.ErrInvalid), 400, "validation_error"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h, m := testHandler(t)
			calls := 0
			input := catalog.ProductParameterValueInput{ProductID: ptr(int32(4)), ClassID: ptr(int32(5)), FloatValue: ptr(24.0)}
			result := catalog.ProductParameterValue{ID: 7, ProductParameterValueInput: input}
			m.PatchFunc = func(ctx context.Context, id int32, p catalog.ProductParameterValuePatch) (catalog.ProductParameterValue, error) {
				calls++
				if id != 7 {
					t.Fatalf("id=%d", id)
				}
				if !p.FloatValue.Present || p.FloatValue.Value == nil || *p.FloatValue.Value != 0 {
					t.Fatalf("patch=%+v", p)
				}
				return result, tc.err
			}
			w := testutil.Request(t, h, "PATCH", "/api/v1/product-parameter-values/7", "{\"float_value\":0}", tc.status)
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
