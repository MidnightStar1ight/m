package routes_test

import (
	"context"
	"m/internal/httpapi/routes"
	"m/internal/technology"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type stub struct {
	routes.Store
	calls int
	err   error
}

func (s *stub) Replace(_ context.Context, _ int32, v technology.RouteInput) ([]technology.Operation, error) {
	s.calls++
	return []technology.Operation{}, s.err
}
func TestRouteValidation(t *testing.T) {
	s := &stub{}
	m := http.NewServeMux()
	routes.NewHandler(s).Register(m)
	for _, body := range []string{`null`, `{}`, `{"operations":null}`, `{"operations":[],"unknown":1}`, `{"operations":[]} {}`, `{"operations":[{"num":1,"operation_category_id":1,"is_purchase":true,"setup_time":-1,"run_time":0}]}`, `{"operations":[{"num":1,"operation_category_id":1,"is_purchase":true,"setup_time":0,"run_time":0.0000001}]}`} {
		w := httptest.NewRecorder()
		m.ServeHTTP(w, httptest.NewRequest("PUT", "/api/v1/products/1/route", strings.NewReader(body)))
		if w.Code != 400 {
			t.Fatalf("%s: %d %s", body, w.Code, w.Body.String())
		}
	}
	if s.calls != 0 {
		t.Fatal("invalid requests reached store")
	}
	for _, q := range []string{"", "?quantity=0", "?quantity=NaN", "?quantity=1e2", "?quantity=1&quantity=2", "?quantity=1&other=2"} {
		w := httptest.NewRecorder()
		m.ServeHTTP(w, httptest.NewRequest("GET", "/api/v1/products/1/route/labor"+q, nil))
		if w.Code != 400 {
			t.Fatal(q, w.Code)
		}
	}
	for _, tc := range []struct {
		err    error
		status int
	}{{nil, 200}, {technology.ErrNotFound, 404}, {technology.ErrConflict, 409}, {technology.ErrInvalid, 400}} {
		s.err = tc.err
		w := httptest.NewRecorder()
		m.ServeHTTP(w, httptest.NewRequest("PUT", "/api/v1/products/1/route", strings.NewReader(`{"operations":[]}`)))
		if w.Code != tc.status {
			t.Fatal(w.Code, tc.status)
		}
	}
}
