package diagnostics_test

import (
	"context"
	"errors"
	"testing"

	"m/internal/catalog"
	"m/internal/httpapi/testutil"
)

func TestCategoryCycles(t *testing.T) {
	for _, tc := range []struct {
		name   string
		cycles []catalog.CategoryCycle
		err    error
		status int
		body   string
	}{
		{"none", nil, nil, 200, `{"has_cycles":false,"cycles":null}`},
		{"cycle", []catalog.CategoryCycle{{StartID: 1, Path: []int32{1, 2, 1}}}, nil, 200, `{"has_cycles":true,"cycles":[{"start_id":1,"path":[1,2,1]}]}`},
		{"failure", nil, errors.New("query failed"), 500, ""},
		{"partial_failure", []catalog.CategoryCycle{{StartID: 1, Path: []int32{1, 1}}}, errors.New("read failed"), 500, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h, c := testHandler(t)
			calls := 0
			c.CyclesFunc = func(context.Context) ([]catalog.CategoryCycle, error) { calls++; return tc.cycles, tc.err }
			w := testutil.Request(t, h, "GET", "/api/v1/diagnostics/categories/cycles", "", tc.status)
			if tc.err != nil {
				testutil.AssertErrorCode(t, w, "internal_error")
			} else {
				testutil.AssertJSON(t, w, tc.body)
			}
			if calls != 1 {
				t.Fatalf("Cycles calls = %d", calls)
			}
		})
	}
}
