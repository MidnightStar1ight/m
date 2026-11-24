package testutil

import (
	"net/http"
	"testing"
)

// CheckInvalidCRUDRequests verifies that malformed CRUD requests fail before accessing storage.
// newHandler should provide mocks that reject every storage call.
func CheckInvalidCRUDRequests(t *testing.T, resource string, newHandler func(*testing.T) http.Handler) {
	t.Helper()
	for _, method := range []string{"GET", "PUT", "PATCH", "DELETE"} {
		t.Run(resource+"/"+method+"/id", func(t *testing.T) {
			h := newHandler(t)
			w := Request(t, h, method, "/api/v1/"+resource+"/0", "{}", 400)
			AssertErrorCode(t, w, "invalid_id")
		})
	}
	for _, method := range []string{"POST", "PUT", "PATCH"} {
		for _, body := range []string{"", "{", "[]"} {
			t.Run(resource+"/"+method+"/json/"+body, func(t *testing.T) {
				h := newHandler(t)
				target := "/api/v1/" + resource
				if method != "POST" {
					target += "/7"
				}
				w := Request(t, h, method, target, body, 400)
				AssertErrorCode(t, w, "invalid_json")
			})
		}
	}
	for _, method := range []string{"POST", "PUT"} {
		for _, tc := range []struct{ body, code string }{
			{"{}", "validation_error"},
			{`{"name":"item","unknown":true}`, "invalid_json"},
		} {
			t.Run(resource+"/"+method+"/"+tc.code, func(t *testing.T) {
				h := newHandler(t)
				target := "/api/v1/" + resource
				if method == "PUT" {
					target += "/7"
				}
				AssertErrorCode(t, Request(t, h, method, target, tc.body, 400), tc.code)
			})
		}
	}
}
