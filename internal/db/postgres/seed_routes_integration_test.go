package postgres

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

func checkLab6Seed(t *testing.T, ctx context.Context, pool *pgxpool.Pool) {
	t.Helper()
	for _, q := range []string{
		`SELECT count(*)=125 AND count(*) FILTER(WHERE is_purchase)=19 FROM tm`,
		`SELECT count(*)=194 FROM operation_input`,
		`SELECT count(DISTINCT product_id)=73 FROM tm`,
		`SELECT count(*)=5 FROM grc`,
		`SELECT count(*)=3 AND bool_and(int_value BETWEEN 2 AND 4) FROM enum_value WHERE category_id=7`,
		`SELECT total_quantity=72 AND ei_id=1 FROM sum_mr(1,100) WHERE product_id=27`,
		`SELECT total_quantity=24 FROM sum_mr(1,100) WHERE product_id=38`,
		`SELECT total_quantity=4 FROM sum_mr(1,100) WHERE product_id=37`,
		`SELECT sum(total_time)=34.15 FROM tr_to(1,100)`,
		`SELECT count(*)=3 FROM find_tm(1) t JOIN tm r USING(tm_id) WHERE r.product_id=38`,
		`SELECT total_quantity=2 FROM sum_mr(13,2) WHERE product_id=42`,
		`SELECT total_quantity=4 FROM sum_mr(60,2) WHERE product_id=42`,
		`SELECT NOT EXISTS(SELECT 1 FROM operation_input e JOIN tm o ON o.tm_id=e.output_tm_id
		 JOIN tm i ON i.tm_id=e.input_tm_id JOIN product p ON p.product_id=i.product_id
		 WHERE o.product_id<>i.product_id AND p.frozen_at IS NULL)`,
		`SELECT count(*)=26 FROM operation_input e JOIN tm o ON o.tm_id=e.output_tm_id
		 JOIN tm i ON i.tm_id=e.input_tm_id WHERE o.product_id>=48 AND o.num=20
		 AND i.product_id=o.product_id AND i.num=10`,
	} {
		var ok bool
		if err := pool.QueryRow(ctx, q).Scan(&ok); err != nil || !ok {
			t.Fatalf("lab6 fixture check: %v, %s", err, q)
		}
	}
}

func TestSeedLab6IntegrationRollback(t *testing.T) {
	ctx, pool := seedTestDB(t)
	if err := Seed(ctx, pool, "../fixtures"); err != nil {
		t.Fatal(err)
	}
	const header = "output_product_id,output_num,input_product_id,input_num,quantity,for_quantity\n"
	for _, tc := range []struct{ name, content string }{
		{"unknown input", header + "1,10,999,10,1,1\n"},
		{"unknown position", header + "1,10,27,99,1,1\n"},
		{"backward edge", header + "1,10,1,20,1,1\n"},
		{"external cycle", header + "1,10,2,20,1,1\n2,10,1,20,1,1\n"},
		{"zero denominator", header + "1,10,27,10,1,0\n"},
		{"disconnected route", header},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := copyFixtures(t)
			if err := os.WriteFile(filepath.Join(dir, "operation_input.csv"), []byte(tc.content), 0600); err != nil {
				t.Fatal(err)
			}
			if err := Seed(ctx, pool, dir); err == nil {
				t.Fatal("invalid routes accepted")
			}
			checkLab6Seed(t, ctx, pool)
		})
	}
	// Парные файлы обязательны, но их совместное отсутствие оставляет режим lab5.
	dir := copyFixtures(t)
	if err := os.Remove(filepath.Join(dir, "tm.csv")); err != nil {
		t.Fatal(err)
	}
	if err := Seed(ctx, pool, dir); err == nil {
		t.Fatal("unpaired route fixture accepted")
	}
	checkLab6Seed(t, ctx, pool)
	if err := os.Remove(filepath.Join(dir, "operation_input.csv")); err != nil {
		t.Fatal(err)
	}
	if err := Seed(ctx, pool, dir); err != nil {
		t.Fatal(err)
	}
	checkLab5Seed(t, ctx, pool)
}

func TestOpenLab6IntegrationEveryConnection(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("set TEST_DATABASE_URL")
	}
	pool, err := Open(t.Context(), url, 7)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	// Одновременно удерживаем соединения: проверка не ограничивается первым Ping.
	for i := 0; i < 3; i++ {
		conn, err := pool.Acquire(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		defer conn.Release()
		var value string
		if err := conn.QueryRow(t.Context(), "SELECT current_setting('lab6.qualification_category_id')").Scan(&value); err != nil || value != "7" {
			t.Fatalf("connection setting: %q, %v", value, err)
		}
	}
}
