package postgres

import (
	"context"
	"github.com/jackc/pgx/v5"
	"testing"
	"time"
)

func TestLab5IntegrationFreezeConcurrency(t *testing.T) {
	for _, tc := range []struct {
		name        string
		level       pgx.TxIsoLevel
		freezeFirst bool
		code        string
	}{
		{"freeze then edit", pgx.ReadCommitted, true, "23514"},
		{"edit then freeze", pgx.ReadCommitted, false, ""},
		{"stale edit snapshot", pgx.RepeatableRead, true, "40001"},
		{"stale freeze snapshot", pgx.RepeatableRead, false, "40001"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := lab5DB(t)
			first, err := f.db.Begin(f.ctx)
			if err != nil {
				t.Fatal(err)
			}
			defer first.Rollback(context.Background())
			second, err := f.db.BeginTx(f.ctx, pgx.TxOptions{IsoLevel: tc.level})
			if err != nil {
				t.Fatal(err)
			}
			defer second.Rollback(context.Background())
			var pid int
			if err := second.QueryRow(f.ctx, "SELECT pg_backend_pid() FROM product WHERE product_id=$1", f.root).Scan(&pid); err != nil {
				t.Fatal(err)
			}
			freeze := "SELECT freeze_product($1)"
			edit := "UPDATE product_specification SET quantity=6 WHERE product_id=$1 AND component_id=$2"
			firstSQL, firstArgs := edit, []any{f.root, f.material}
			secondSQL, secondArgs := freeze, []any{f.root}
			if tc.freezeFirst {
				firstSQL, firstArgs, secondSQL, secondArgs = freeze, []any{f.root}, edit, []any{f.root, f.material}
			}
			if _, err := first.Exec(f.ctx, firstSQL, firstArgs...); err != nil {
				t.Fatal(err)
			}
			result := make(chan error, 1)
			go func() { _, err := second.Exec(f.ctx, secondSQL, secondArgs...); result <- err }()
			deadline := time.Now().Add(5 * time.Second)
			for {
				var blocked bool
				if err := f.db.QueryRow(f.ctx, "SELECT COALESCE(wait_event_type='Lock',false) FROM pg_stat_activity WHERE pid=$1", pid).Scan(&blocked); err != nil {
					t.Fatal(err)
				}
				if blocked {
					break
				}
				select {
				case err := <-result:
					t.Fatalf("query did not wait for product lock: %v", err)
				default:
				}
				if time.Now().After(deadline) {
					t.Fatal("query did not acquire expected lock")
				}
				time.Sleep(10 * time.Millisecond)
			}
			if err := first.Commit(f.ctx); err != nil {
				t.Fatal(err)
			}
			select {
			case err := <-result:
				if tc.code != "" {
					lab5Error(t, err, tc.code)
				} else {
					if err != nil {
						t.Fatal(err)
					}
					if err := second.Commit(f.ctx); err != nil {
						t.Fatal(err)
					}
					f.check(t, "SELECT frozen_at IS NOT NULL FROM product WHERE product_id=$1", f.root)
				}
			case <-f.ctx.Done():
				t.Fatal(f.ctx.Err())
			}
			if tc.freezeFirst {
				f.check(t, "SELECT total_quantity=30 FROM calc_bom($1,3) WHERE component_id=$2", f.root, f.material)
			} else {
				f.check(t, "SELECT total_quantity=36 FROM calc_bom($1,3) WHERE component_id=$2", f.root, f.material)
			}
		})
	}
}
