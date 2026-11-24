package enumvalues_test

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

func TestCreate(t *testing.T) {
	for _, tc := range []struct {
		name   string
		err    error
		status int
		code   string
	}{
		{"success", nil, 201, ""},
		{"failure", errors.New("storage failed"), 500, "internal_error"},
		{"not_found", fmt.Errorf("wrapped: %w", catalog.ErrNotFound), 404, "enum_value_not_found"},
		{"conflict", fmt.Errorf("wrapped: %w", catalog.ErrConflict), 409, "enum_value_conflict"},
		{"invalid", fmt.Errorf("wrapped: %w", catalog.ErrInvalid), 400, "validation_error"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h, m := testHandler(t)
			calls := 0
			input := catalog.EnumValueInput{Name: "Vanilla", EnumID: ptr(int32(1)), StringValue: ptr("vanilla")}
			result := catalog.EnumValue{ID: 7, EnumValueInput: input}
			m.CreateFunc = func(ctx context.Context, v catalog.EnumValueInput) (catalog.EnumValue, error) {
				calls++
				if !reflect.DeepEqual(v, input) {
					t.Fatalf("input=%+v", v)
				}
				return result, tc.err
			}
			w := testutil.Request(t, h, "POST", "/api/v1/enum-values", `{"name":"Vanilla","enum_id":1,"string_value":"vanilla"}`, tc.status)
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
