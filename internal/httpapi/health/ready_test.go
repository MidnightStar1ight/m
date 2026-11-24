package health_test

import (
	"context"
	"errors"
	"testing"

	"m/internal/httpapi"
	"m/internal/httpapi/health"
	"m/internal/httpapi/testutil"
)

type healthFunc func(context.Context) error

var _ health.Checker = healthFunc(nil)

func (f healthFunc) Ping(ctx context.Context) error { return f(ctx) }

func TestReady(t *testing.T) {
	for _, available := range []bool{true, false} {
		t.Run(map[bool]string{true: "available", false: "unavailable"}[available], func(t *testing.T) {
			calls := 0
			h := httpapi.NewHandler(httpapi.Dependencies{Health: healthFunc(func(ctx context.Context) error {
				calls++
				if !available {
					return errors.New("database offline")
				}
				return nil
			})})
			status := 200
			if !available {
				status = 503
			}
			w := testutil.Request(t, h, "GET", "/ready", "", status)
			if available {
				testutil.AssertJSON(t, w, `{"status":"ready"}`)
			} else {
				testutil.AssertErrorCode(t, w, "database_unavailable")
			}
			if calls != 1 {
				t.Fatalf("Ping calls = %d", calls)
			}
		})
	}
}
