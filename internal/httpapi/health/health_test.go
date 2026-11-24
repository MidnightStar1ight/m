package health_test

import (
	"testing"

	"m/internal/httpapi"
	"m/internal/httpapi/testutil"
)

func TestHealth(t *testing.T) {
	h := httpapi.NewHandler(httpapi.Dependencies{})
	testutil.AssertJSON(t, testutil.Request(t, h, "GET", "/health", "", 200), `{"status":"ok"}`)
}
