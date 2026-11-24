package enumvalues_test

import (
	"m/internal/httpapi/testutil"
	"testing"
)

func TestInvalidRequests(t *testing.T) {
	for _, method := range []string{"GET", "PUT", "PATCH", "DELETE"} {
		t.Run(method+"/id", func(t *testing.T) {
			h, _ := testHandler(t)
			testutil.AssertErrorCode(t, testutil.Request(t, h, method, "/api/v1/enum-values/0", "{}", 400), "invalid_id")
		})
	}
	for _, method := range []string{"POST", "PUT", "PATCH"} {
		for _, tc := range []struct{ body, code string }{
			{"null", "invalid_json"},
			{"[]", "invalid_json"},
			{"{} {}", "invalid_json"},
			{`{"unknown":1}`, "invalid_json"},
			{`{"id":7}`, "invalid_json"},
			{`{"name":123}`, "invalid_json"},
			{`{"sort_order":1.5}`, "invalid_json"},
			{`{"ei_id":2147483648}`, "invalid_json"},
			{`{}`, "validation_error"},
			{`{"name":null}`, "validation_error"},
			{`{"times_selected":3}`, "invalid_json"},
			{`{"enum_id":null}`, "validation_error"},
			{`{"enum_id":0}`, "validation_error"},
		} {
			t.Run(method+"/"+tc.body, func(t *testing.T) {
				h, _ := testHandler(t)
				target := "/api/v1/enum-values"
				if method != "POST" {
					target += "/7"
				}
				testutil.AssertErrorCode(t, testutil.Request(t, h, method, target, tc.body, 400), tc.code)
			})
		}
	}
}
