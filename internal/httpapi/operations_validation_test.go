package httpapi_test

import (
	"m/internal/httpapi"
	"m/internal/httpapi/testutil"
	"testing"
)

func TestOperationsInvalidRequests(t *testing.T) {
	h := httpapi.NewHandler(httpapi.Dependencies{})
	for _, path := range []string{"ho-categories", "shd-categories", "ho", "shd", "ho-class-roles"} {
		base := "/api/v1/" + path
		for _, body := range []string{"null", "[]", "{} {}", `{"unknown":1}`, `{"name":""}`, `{"id":1,"name":"x"}`} {
			testutil.Request(t, h, "POST", base, body, 400)
		}
		for _, body := range []string{"{}", `{"name":null}`, `{"name":"   "}`, `{"id":1}`} {
			testutil.Request(t, h, "PATCH", base+"/1", body, 400)
		}
		testutil.Request(t, h, "GET", base+"/0", "", 400)
		testutil.Request(t, h, "DELETE", base+"/2147483648", "", 400)
	}
	for _, body := range []string{`{"name":"x"}`, `{"name":"x","category_id":0}`, `{"name":"x","category_id":1,"operation_date":"2026-01-01"}`, `{"name":"x","category_id":1,"operation_date":null}`} {
		testutil.Request(t, h, "POST", "/api/v1/ho", body, 400)
	}
	for _, body := range []string{"{}", `{"shd_id":0}`, `{"shd_id":-1}`, `{"shd_id":2147483648}`, `{"category_id":1,"shd_id":2}`} {
		testutil.Request(t, h, "PUT", "/api/v1/ho/1/roles/1", body, 400)
	}
	testutil.Request(t, h, "PUT", "/api/v1/ho/1/roles/no", `{"shd_id":null}`, 400)
	for _, query := range []string{"limit=101", "page=0", "page=", "limit=1&limit=2", "category_id=-1", "include_descendants=true", "category_id=1&include_descendants=1", "date_from=2026-01-01", "date_from=2026-01-02T00:00:00Z&date_to=2026-01-01T00:00:00Z", "shd_id=1&shd_id=2", "unknown=x"} {
		testutil.Request(t, h, "GET", "/api/v1/ho?"+query, "", 400)
	}
	for _, path := range []string{"/api/v1/shd?role_id=1", "/api/v1/ho-class-roles?include_descendants=true", "/api/v1/ho-categories/1/ho?category_id=2", "/api/v1/shd/1/ho?shd_id=2"} {
		testutil.Request(t, h, "GET", path, "", 400)
	}
	// The assignment lifecycle intentionally has no POST/DELETE routes.
	testutil.Request(t, h, "POST", "/api/v1/ho/1/roles", "{}", 405)
	testutil.Request(t, h, "DELETE", "/api/v1/ho/1/roles/1", "", 405)
}
