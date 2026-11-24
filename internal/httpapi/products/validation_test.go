package products_test

import (
	"net/http"
	"testing"

	"m/internal/httpapi/testutil"
)

func TestInvalidRequests(t *testing.T) {
	testutil.CheckInvalidCRUDRequests(t, "products", func(t *testing.T) http.Handler {
		h, _ := testHandler(t)
		return h
	})
}

func TestInvalidListParameters(t *testing.T) {
	for _, tc := range []struct{ target, code string }{
		{"/api/v1/products?limit=101", "invalid_pagination"},
		{"/api/v1/products?category_id=-1", "invalid_category_id"},
	} {
		t.Run(tc.target, func(t *testing.T) {
			h, _ := testHandler(t)
			testutil.AssertErrorCode(t, testutil.Request(t, h, "GET", tc.target, "", 400), tc.code)
		})
	}
}
