package productparametervalues_test

import (
	"m/internal/httpapi/testutil"
	"testing"
)

func TestInvalidRequests(t *testing.T) {
	for _, method := range []string{"GET", "PUT", "PATCH", "DELETE"} {
		t.Run(method+"/id", func(t *testing.T) {
			h, _ := testHandler(t)
			testutil.AssertErrorCode(t, testutil.Request(t, h, method, "/api/v1/product-parameter-values/0", "{}", 400), "invalid_id")
		})
	}
	for _, method := range []string{"POST", "PUT", "PATCH"} {
		for _, tc := range []struct{ body, code string }{
			{"null", "invalid_json"},
			{"[]", "invalid_json"},
			{"{} {}", "invalid_json"},
			{"{\"unknown\":1}", "invalid_json"},
			{"{\"id\":7}", "invalid_json"},
			{"{\"int_value\":1.5}", "invalid_json"},
			{"{}", "validation_error"},
			{"{\"class_parameter_id\":null}", "validation_error"},
		} {
			t.Run(method+"/"+tc.body, func(t *testing.T) {
				h, _ := testHandler(t)
				url := "/api/v1/product-parameter-values"
				if method != "POST" {
					url += "/7"
				}
				testutil.AssertErrorCode(t, testutil.Request(t, h, method, url, tc.body, 400), tc.code)
			})
		}
	}
}
