package productparametervalues_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"m/internal/catalog"
	"m/internal/httpapi/testutil"
	"reflect"
	"testing"
)

func TestPut(t *testing.T) {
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
			m.UpdateFunc = func(ctx context.Context, id int32, v catalog.ProductParameterValueInput) (catalog.ProductParameterValue, error) {
				calls++
				if id != 7 {
					t.Fatalf("id=%d", id)
				}
				if !reflect.DeepEqual(v, input) {
					t.Fatalf("input=%+v", v)
				}
				return result, tc.err
			}
			w := testutil.Request(t, h, "PUT", "/api/v1/product-parameter-values/7", "{\"product_id\":4,\"class_parameter_id\":5,\"float_value\":24}", tc.status)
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
