package catalog_test

import (
	"context"
	"m/internal/catalog"
	"testing"
	"time"
)

// A parameter writer holds the product table lock while waiting on lab3 tables.
// Product edits must wait before locking a row, otherwise both writers deadlock
// when the parameter trigger attempts to update that row.
func TestProductParameterLockOrderIntegration(t *testing.T) {
	f := newParameterFixture(t)
	c := f.class(t, "real")
	blocker, err := f.db.Begin(f.ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer blocker.Rollback(context.Background())
	if _, err = blocker.Exec(f.ctx, "LOCK TABLE class_parameter IN SHARE MODE"); err != nil {
		t.Fatal(err)
	}
	results := make(chan error, 2)
	go func() {
		_, err := f.values.Create(f.ctx, catalog.ProductParameterValueInput{ProductID: &f.product, ClassID: &c.ID, FloatValue: ref(1.0)})
		results <- err
	}()
	wait := func(fragment string) {
		t.Helper()
		deadline := time.Now().Add(5 * time.Second)
		for {
			var waiting bool
			err := f.db.QueryRow(f.ctx, `SELECT EXISTS(SELECT 1 FROM pg_stat_activity
    WHERE pid<>pg_backend_pid() AND wait_event_type='Lock' AND query LIKE '%'||$1||'%'
    AND query NOT LIKE '%pg_stat_activity%'
    AND pid IN (SELECT pid FROM pg_locks WHERE relation='product'::regclass))`, fragment).Scan(&waiting)
			if err != nil {
				t.Fatal(err)
			}
			if waiting {
				return
			}
			if time.Now().After(deadline) {
				t.Fatalf("writer not waiting: %s", fragment)
			}
			time.Sleep(10 * time.Millisecond)
		}
	}
	wait("LOCK TABLE parameter_type")
	go func() {
		_, err := catalog.NewProductRepository(f.db).Patch(f.ctx, f.product, map[string]any{"description": "concurrent edit"})
		results <- err
	}()
	wait("LOCK TABLE product IN ROW EXCLUSIVE MODE")
	if err = blocker.Commit(f.ctx); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		select {
		case err := <-results:
			if err != nil {
				t.Fatal(err)
			}
		case <-f.ctx.Done():
			t.Fatal(f.ctx.Err())
		}
	}
	p, err := catalog.NewProductRepository(f.db).Get(f.ctx, f.product)
	if err != nil || p.Description != "concurrent edit" {
		t.Fatalf("product edit lost: %+v %v", p, err)
	}
}
