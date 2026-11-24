package docs_test

import (
	"net/http"
	"strings"
	"testing"

	"m/internal/httpapi"
	"m/internal/httpapi/testutil"
)

func TestDocumentationRoutes(t *testing.T) {
	h := httpapi.NewHandler(httpapi.Dependencies{})
	w := testutil.Request(t, h, "GET", "/swagger", "", http.StatusTemporaryRedirect)
	if got := w.Header().Get("Location"); got != "/swagger/" {
		t.Fatalf("Location = %q", got)
	}
	w = testutil.Request(t, h, "GET", "/swagger/", "", 200)
	if got := w.Header().Get("Content-Type"); got != "text/html; charset=utf-8" {
		t.Fatalf("Content-Type = %q", got)
	}
	for _, fragment := range []string{`layout: "BaseLayout"`, `url: "/openapi.yaml"`} {
		if !strings.Contains(w.Body.String(), fragment) {
			t.Fatalf("missing %q in Swagger page", fragment)
		}
	}
	if strings.Contains(w.Body.String(), "Standalone") {
		t.Fatal("Swagger still depends on standalone preset")
	}
	w = testutil.Request(t, h, "GET", "/openapi.yaml", "", 200)
	if got := w.Header().Get("Content-Type"); got != "application/yaml; charset=utf-8" {
		t.Fatalf("Content-Type = %q", got)
	}
	if !strings.HasPrefix(w.Body.String(), "openapi: 3.0.3") || !strings.Contains(w.Body.String(), "/api/v1/products:") {
		t.Fatal("OpenAPI document not served")
	}
	// HEAD and method matching are exercised through the real ServeMux.
	testutil.Request(t, h, "HEAD", "/openapi.yaml", "", 200)
	testutil.Request(t, h, "POST", "/swagger/", "", 405)
	testutil.Request(t, h, "GET", "/missing", "", 404)
}
