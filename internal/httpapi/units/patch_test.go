package units_test

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"testing"

	"m/internal/catalog"
	"m/internal/httpapi/testutil"
)

func TestUnitPatch(t *testing.T) {
	for _, tc := range []struct {
		name   string
		err    error
		status int
		code   string
	}{
		{"success", nil, 200, ""},
		{"failure", errors.New("storage failed"), 500, "internal_error"},
		{"not_found", fmt.Errorf("wrapped: %w", catalog.ErrNotFound), 404, "unit_not_found"},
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
			result := catalog.Unit{ID: 7, Name: "item", ShortName: "u"}
			m.GetFunc = func(ctx context.Context, id int32) (catalog.Unit, error) {
				calls = append(calls, "Get")
				checkID(id)
				return result, tc.err
			}
			m.UpdateFunc = func(ctx context.Context, id int32, value catalog.Unit) (catalog.Unit, error) {
				calls = append(calls, "Update")
				checkID(id)
				if value != result {
					t.Fatalf("Update input = %+v", value)
				}
				return result, tc.err
			}

			w := testutil.Request(t, h, "PATCH", "/api/v1/units/7", `{"name":"item","short_name":"u"}`, tc.status)
			if tc.code != "" {
				testutil.AssertErrorCode(t, w, tc.code)
			} else {
				testutil.AssertJSON(t, w, `{"id":7,"name":"item","short_name":"u"}`)
			}
			wantCalls := []string{"Get", "Update"}
			if tc.err != nil {
				wantCalls = []string{"Get"}
			}
			if !reflect.DeepEqual(calls, wantCalls) {
				t.Fatalf("calls = %v, want %v", calls, wantCalls)
			}
		})
	}
}

func TestUnitPatchPreservesFields(t *testing.T) {
	for _, tc := range []struct {
		name, body string
		updateErr  error
		status     int
	}{
		{"partial", `{"short_name":"kg"}`, nil, 200},
		{"empty_name", `{"name":""}`, nil, 400},
		{"update_failure", `{"short_name":"kg"}`, errors.New("update failed"), 500},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h, u := testHandler(t)
			var calls []string
			u.GetFunc = func(ctx context.Context, id int32) (catalog.Unit, error) {
				calls = append(calls, "Get")
				if id != 7 {
					t.Fatalf("id = %d", id)
				}
				return catalog.Unit{ID: 7, Name: "kilogram", ShortName: "old"}, nil
			}
			if tc.status != 400 {
				u.UpdateFunc = func(ctx context.Context, id int32, value catalog.Unit) (catalog.Unit, error) {
					calls = append(calls, "Update")
					if id != 7 || value != (catalog.Unit{ID: 7, Name: "kilogram", ShortName: "kg"}) {
						t.Fatalf("Update input: %d, %+v", id, value)
					}
					return value, tc.updateErr
				}
			}
			w := testutil.Request(t, h, "PATCH", "/api/v1/units/7", tc.body, tc.status)
			switch tc.status {
			case 200:
				testutil.AssertJSON(t, w, `{"id":7,"name":"kilogram","short_name":"kg"}`)
			case 400:
				testutil.AssertErrorCode(t, w, "validation_error")
			case 500:
				testutil.AssertErrorCode(t, w, "internal_error")
			}
			want := []string{"Get", "Update"}
			if tc.status == 400 {
				want = []string{"Get"}
			}
			if !reflect.DeepEqual(calls, want) {
				t.Fatalf("calls = %v, want %v", calls, want)
			}
		})
	}
}
