package units_test

import (
	"net/http"
	"testing"

	"m/internal/httpapi/testutil"
)

func TestInvalidRequests(t *testing.T) {
	testutil.CheckInvalidCRUDRequests(t, "units", func(t *testing.T) http.Handler {
		h, _ := testHandler(t)
		return h
	})
}
