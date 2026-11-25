package productparametervalues_test

import (
	"context"
	"m/internal/catalog"
	"m/internal/httpapi/testutil"
	"testing"
)

func TestReplace(t *testing.T) {
	for _, failure := range []bool{false, true} {
		t.Run(map[bool]string{false: "success", true: "failure"}[failure], func(t *testing.T) {
			h, m := testHandler(t)
			calls := 0
			m.ReplaceForProductFunc = func(ctx context.Context, id int32, input catalog.ReplaceParameterValuesInput) ([]catalog.ProductParameterValue, error) {
				calls++
				if id != 7 || input.Values == nil || len(input.Values) != 0 {
					t.Fatalf("input=%+v id=%d", input, id)
				}
				if failure {
					return nil, catalog.ErrInvalid
				}
				return []catalog.ProductParameterValue{}, nil
			}
			status := 200
			if failure {
				status = 400
			}
			w := testutil.Request(t, h, "PUT", "/api/v1/products/7/parameter-values", `{"values":[]}`, status)
			if failure {
				testutil.AssertErrorCode(t, w, "validation_error")
			} else {
				testutil.AssertJSON(t, w, "[]")
			}
			if calls != 1 {
				t.Fatalf("calls=%d", calls)
			}
		})
	}
}
func TestInvalidReplacement(t *testing.T) {
	for _, body := range []string{`{}`, `null`, `{"values":null}`, `{"values":[{"class_parameter_id":1}]}`, `{"values":[{"product_id":2,"class_parameter_id":1,"int_value":1}]}`} {
		h, _ := testHandler(t)
		testutil.Request(t, h, "PUT", "/api/v1/products/7/parameter-values", body, 400)
	}
	h, _ := testHandler(t)
	testutil.Request(t, h, "PUT", "/api/v1/products/0/parameter-values", `{"values":[]}`, 400)
}
