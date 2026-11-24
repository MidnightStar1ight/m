package enums_test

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
		{"not_found", fmt.Errorf("wrapped: %w", catalog.ErrNotFound), 404, "enum_not_found"},
		{"conflict", fmt.Errorf("wrapped: %w", catalog.ErrConflict), 409, "enum_conflict"},
		{"invalid", fmt.Errorf("wrapped: %w", catalog.ErrInvalid), 400, "validation_error"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h, m := testHandler(t)
			calls := 0
			input := catalog.EnumInput{Name: "Flavor", EnumType: "string"}
			result := catalog.Enum{ID: 7, EnumInput: input}
			m.CreateFunc = func(ctx context.Context, v catalog.EnumInput) (catalog.Enum, error) {
				calls++
				if !reflect.DeepEqual(v, input) {
					t.Fatalf("input=%+v", v)
				}
				return result, tc.err
			}
			w := testutil.Request(t, h, "POST", "/api/v1/enums", `{"name":"Flavor","enum_type":"string"}`, tc.status)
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
