package database

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

func checkLab5Seed(t *testing.T, ctx context.Context, pool *pgxpool.Pool) {
	t.Helper()
	checks := []string{
		`SELECT count(*)=73 AND count(*) FILTER (WHERE frozen_at IS NOT NULL)=47
		 AND count(*) FILTER (WHERE previous_version_id IS NOT NULL)=26
		 AND bool_and(base_product_id IS NULL) AND bool_and(ei_id IS NOT NULL) FROM product`,
		`SELECT count(*)=26 AND bool_and(previous_version_id=product_id-47)
		 AND bool_and(frozen_at IS NULL) AND bool_and(change_description IS NOT NULL)
		 FROM product WHERE product_id>47`,
		`SELECT count(*)=142 FROM product_specification`,
		`SELECT count(*)=19 FROM product p WHERE p.product_id BETWEEN 27 AND 47
		 AND NOT EXISTS (SELECT 1 FROM product_specification s WHERE s.product_id=p.product_id)`,
		`SELECT max(depth)=2 FROM find_bom(1)`,
		`SELECT count(*)=3 FROM find_bom(1) WHERE component_id=38`,
		`SELECT total_quantity=72 AND ei_id=1 FROM calc_bom(1,100) WHERE component_id=27`,
		`SELECT total_quantity=24 FROM calc_bom(1,100) WHERE component_id=38`,
		`SELECT sum(total_quantity)=100 FROM calc_bom(1,100)`,
		`SELECT total_quantity=2 FROM calc_bom(13,2) WHERE component_id=42`,
		`SELECT total_quantity=4 FROM calc_bom(60,2) WHERE component_id=42`,
		`SELECT count(*)=3 AND bool_and(s.quantity=2 AND old.quantity=1)
		 FROM product v JOIN product_specification s USING(product_id)
		 JOIN product_specification old ON old.product_id=v.previous_version_id AND old.component_id=s.component_id
		 WHERE v.previous_version_id IN (13,14,15) AND s.component_id=42`,
		`SELECT NOT EXISTS (SELECT 1 FROM product_specification s JOIN product c ON c.product_id=s.component_id
		 WHERE c.frozen_at IS NULL OR c.ei_id<>s.ei_id)`,
		`WITH originals AS (
		 SELECT product_id, to_jsonb(p)-'parameter_id'-'product_id' AS value FROM product_parameter_value p WHERE product_id<=26
		), copies AS (
		 SELECT v.previous_version_id AS product_id, to_jsonb(p)-'parameter_id'-'product_id' AS value
		 FROM product_parameter_value p JOIN product v USING(product_id) WHERE v.previous_version_id IS NOT NULL
		) SELECT NOT EXISTS ((SELECT * FROM originals EXCEPT ALL SELECT * FROM copies)
		 UNION ALL (SELECT * FROM copies EXCEPT ALL SELECT * FROM originals))`,
		`WITH originals AS (SELECT product_id,value_id FROM product__enum_value WHERE product_id<=26),
		 copies AS (SELECT v.previous_version_id AS product_id,e.value_id FROM product__enum_value e
		 JOIN product v USING(product_id) WHERE v.previous_version_id IS NOT NULL)
		 SELECT NOT EXISTS ((SELECT * FROM originals EXCEPT ALL SELECT * FROM copies)
		 UNION ALL (SELECT * FROM copies EXCEPT ALL SELECT * FROM originals))`,
		`WITH originals AS (
		 SELECT product_id,component_id,quantity,for_quantity,ei_id FROM product_specification WHERE product_id<=26
		 AND NOT (product_id IN (13,14,15) AND component_id=42)
		), copies AS (
		 SELECT v.previous_version_id AS product_id,s.component_id,s.quantity,s.for_quantity,s.ei_id
		 FROM product_specification s JOIN product v USING(product_id) WHERE v.previous_version_id IS NOT NULL
		 AND NOT (v.previous_version_id IN (13,14,15) AND s.component_id=42)
		) SELECT NOT EXISTS ((SELECT * FROM originals EXCEPT ALL SELECT * FROM copies)
		 UNION ALL (SELECT * FROM copies EXCEPT ALL SELECT * FROM originals))`,
	}
	for _, query := range checks {
		var ok bool
		if err := pool.QueryRow(ctx, query).Scan(&ok); err != nil {
			t.Fatalf("lab5 fixture check: %v\n%s", err, query)
		}
		if !ok {
			t.Fatalf("lab5 fixture check failed: %s", query)
		}
	}
}

func TestSeedLab5IntegrationRollback(t *testing.T) {
	ctx, pool := seedTestDB(t)
	if err := Seed(ctx, pool, "../db/fixtures"); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, "UPDATE product SET description='Keep draft' WHERE product_id=48"); err != nil {
		t.Fatal(err)
	}
	const specs = "product_id,component_id,quantity,for_quantity,ei_id\n"
	const versions = "source_product_id,change_description,description,component_id,quantity\n"
	cases := []struct{ name, file, content string }{
		{"cycle", "product_specification", specs + "1,2,1,1,1\n2,1,1,1,1\n"},
		{"self reference", "product_specification", specs + "1,1,1,1,1\n"},
		{"missing component", "product_specification", specs + "1,999,1,1,1\n"},
		{"missing parent", "product_specification", specs + "999,27,1,1,1\n"},
		{"missing unit", "product_specification", specs + "1,27,1,1,999\n"},
		{"wrong unit", "product_specification", specs + "1,27,1,1,2\n"},
		{"duplicate component", "product_specification", specs + "1,27,1,1,1\n1,27,2,1,1\n"},
		{"zero denominator", "product_specification", specs + "1,27,1,0,1\n"},
		{"NaN quantity", "product_specification", specs + "1,27,NaN,1,1\n"},
		{"missing source", "product_versions", versions + "999,Change,,,\n"},
		{"duplicate source", "product_versions", versions + "1,Change,,,\n1,Again,,,\n"},
		{"empty reason", "product_versions", versions + "1,   ,,,\n"},
		{"incomplete override", "product_versions", versions + "1,Change,,38,\n"},
		{"negative override", "product_versions", versions + "1,Change,,38,-1\n"},
		{"absent position", "product_versions", versions + "1,Change,,42,2\n"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := copyFixtures(t)
			if err := os.WriteFile(filepath.Join(dir, tc.file+".csv"), []byte(tc.content), 0600); err != nil {
				t.Fatal(err)
			}
			if err := Seed(ctx, pool, dir); err == nil {
				t.Fatal("expected invalid fixture to fail")
			}
			checkLab5Seed(t, ctx, pool)
			var intact bool
			if err := pool.QueryRow(ctx, "SELECT description='Keep draft' FROM product WHERE product_id=48").Scan(&intact); err != nil || !intact {
				t.Fatalf("failed seed changed the existing draft: %v", err)
			}
		})
	}
}
