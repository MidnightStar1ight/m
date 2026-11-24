package categories_test

import (
	"net/http"
	"testing"

	"m/internal/httpapi/testutil"
)

func TestInvalidRequests(t *testing.T) {
	testutil.CheckInvalidCRUDRequests(t, "categories", func(t *testing.T) http.Handler {
		h, _, _ := testHandler(t)
		return h
	})
}

func TestInvalidListParameters(t *testing.T) {
	for _, tc := range []struct{ target, code string }{
		{"/api/v1/categories/7/products?page=0", "invalid_pagination"},
	} {
		t.Run(tc.target, func(t *testing.T) {
			h, _, _ := testHandler(t)
			testutil.AssertErrorCode(t, testutil.Request(t, h, "GET", tc.target, "", 400), tc.code)
		})
	}
}
