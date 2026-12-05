package postgres

import (
	"os"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

type lab6Fixture struct {
	lab5Fixture
	raw, assembly, root, rawTM, assemblyTM, firstTM, finalTM int
}

func lab6DB(t *testing.T) lab6Fixture {
	t.Helper()
	ctx, initial := seedTestDB(t)
	cfg := initial.Config()
	cfg.ConnConfig.RuntimeParams["lab6.qualification_category_id"] = "1"
	db, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(db.Close)
	f := lab6Fixture{lab5Fixture: lab5Fixture{ctx: ctx, db: db}}
	f.exec(t, `INSERT INTO ei(name) VALUES ('gram'),('piece');
		INSERT INTO product_categories(name) VALUES ('Products');
		INSERT INTO enum_categories(name,enum_type) VALUES ('Qualification','integer'),('Other','integer');
		INSERT INTO enum_value(name,category_id,int_value) VALUES ('Grade 3',1,3),('Other',2,1);
		INSERT INTO operation_categories(name) VALUES ('Purchase'),('Mix');
		INSERT INTO profession_categories(name) VALUES ('Operator');
		INSERT INTO grc_categories(name) VALUES ('Mixer');
		INSERT INTO shd_categories(name) VALUES ('Department');
		INSERT INTO shd(name,category_id) VALUES ('Shop',1);
		INSERT INTO grc(category_id,shd_id) VALUES (1,1)`)
	f.raw = f.id(t, "INSERT INTO product(name,category_id,ei_id) VALUES ('Raw',1,1) RETURNING product_id")
	f.rawTM = f.id(t, "INSERT INTO tm(product_id,num,operation_category_id,is_purchase) VALUES ($1,10,1,true) RETURNING tm_id", f.raw)
	f.exec(t, "SELECT freeze_product($1)", f.raw)
	f.assembly = f.id(t, "INSERT INTO product(name,category_id,ei_id) VALUES ('Premix',1,2) RETURNING product_id")
	f.assemblyTM = f.manufacture(t, f.assembly, 10, 10, 2)
	f.exec(t, "INSERT INTO operation_input VALUES ($1,$2,3,2)", f.assemblyTM, f.rawTM)
	f.exec(t, "SELECT freeze_product($1)", f.assembly)
	f.root = f.id(t, "INSERT INTO product(name,category_id,ei_id) VALUES ('Result',1,2) RETURNING product_id")
	f.firstTM = f.manufacture(t, f.root, 10, 5, 1)
	f.finalTM = f.manufacture(t, f.root, 20, 7, 3)
	f.exec(t, "INSERT INTO operation_input VALUES ($1,$3,2,1),($2,$1,1,1),($2,$3,1,1)", f.firstTM, f.finalTM, f.assemblyTM)
	return f
}

func (f lab6Fixture) manufacture(t *testing.T, product, num, setup, run int) int {
	t.Helper()
	return f.id(t, `INSERT INTO tm(product_id,num,operation_category_id,profession_category_id,grc_id,qualification_id,setup_time,run_time)
		VALUES ($1,$2,2,1,1,1,$3,$4) RETURNING tm_id`, product, num, setup, run)
}

func TestLab6IntegrationCalculations(t *testing.T) {
	f := lab6DB(t)
	f.check(t, "SELECT count(*)=6 AND max(depth)=3 FROM find_tm($1)", f.root)
	f.check(t, "SELECT count(*)=2 FROM find_tm($1) WHERE tm_id=$2", f.root, f.assemblyTM)
	f.check(t, "SELECT product_id=$2 AND ei_id=1 AND total_quantity=9 FROM sum_mr($1,2)", f.root, f.raw)
	f.check(t, "SELECT total_quantity=6 FROM mr_q($1,2)", f.firstTM)
	f.check(t, "SELECT product_id=$2 AND total_quantity=2 FROM mr_q($1,2)", f.rawTM, f.raw)
	f.check(t, "SELECT profession_category_id=1 AND qualification_id=1 AND total_time=42 FROM tr_to($1,2)", f.root)
	f.check(t, "SELECT count(*)=0 FROM tr_to($1,2)", f.raw)
	for _, value := range []string{"0", "-1", "'NaN'", "'Infinity'", "NULL"} {
		for _, function := range []string{"sum_mr", "tr_to", "mr_q"} {
			id := f.root
			if function == "mr_q" {
				id = f.finalTM
			}
			f.fails(t, "23514", "SELECT * FROM "+function+"($1,"+value+"::numeric)", id)
		}
	}
	f.fails(t, "P0002", "SELECT * FROM find_tm(99999)")
	f.fails(t, "P0002", "SELECT * FROM mr_q(99999,1)")
	noRoute := f.id(t, "INSERT INTO product(name,category_id,ei_id) VALUES ('No route',1,2) RETURNING product_id")
	f.exec(t, "SELECT freeze_product($1)", noRoute)
	f.fails(t, "23514", "SELECT * FROM sum_mr($1,1)", noRoute)
}

func TestLab6IntegrationGuardsAndVersions(t *testing.T) {
	f := lab6DB(t)
	f.fails(t, "23514", "INSERT INTO operation_input VALUES ($1,$2,1,1)", f.firstTM, f.finalTM)
	f.fails(t, "23514", "UPDATE tm SET num=30 WHERE tm_id=$1", f.firstTM)
	f.fails(t, "23514", "UPDATE tm SET is_purchase=true,profession_category_id=NULL,grc_id=NULL,qualification_id=NULL,setup_time=0,run_time=0 WHERE tm_id=$1", f.firstTM)
	f.fails(t, "23514", "UPDATE tm SET qualification_id=2 WHERE tm_id=$1", f.firstTM)
	f.fails(t, "23514", "UPDATE enum_value SET category_id=2 WHERE value_id=1")
	f.fails(t, "23514", "UPDATE product SET ei_id=NULL WHERE product_id=$1", f.root)
	for _, value := range []string{"0", "-1", "'NaN'"} {
		f.fails(t, "23514", "UPDATE operation_input SET quantity="+value+"::numeric WHERE output_tm_id=$1", f.finalTM)
	}
	f.fails(t, "23514", "UPDATE tm SET run_time='NaN' WHERE tm_id=$1", f.firstTM)
	disconnected := f.manufacture(t, f.root, 30, 0, 1)
	f.fails(t, "23514", "SELECT freeze_product($1)", f.root)
	f.fails(t, "23514", "SELECT * FROM find_tm($1)", f.root)
	f.exec(t, "DELETE FROM tm WHERE tm_id=$1", disconnected)
	f.exec(t, "SELECT freeze_product($1)", f.root)
	f.fails(t, "23514", "UPDATE tm SET run_time=7 WHERE tm_id=$1", f.firstTM)
	f.fails(t, "23514", "DELETE FROM operation_input WHERE output_tm_id=$1", f.finalTM)
	f.fails(t, "23514", "DELETE FROM product WHERE product_id=$1", f.root)
	for _, query := range []string{"SELECT create_modification($1,'Variant')", "SELECT register_change($1,'New route')"} {
		copyID := f.id(t, query, f.root)
		f.check(t, "SELECT count(*)=2 AND bool_and(tm_id NOT IN ($2,$3)) FROM tm WHERE product_id=$1", copyID, f.firstTM, f.finalTM)
		f.check(t, "SELECT total_quantity=9 FROM sum_mr($1,2)", copyID)
		f.check(t, "SELECT total_time=42 FROM tr_to($1,2)", copyID)
		f.exec(t, "DELETE FROM product WHERE product_id=$1", copyID)
		f.check(t, "SELECT count(*)=0 FROM tm WHERE product_id=$1", copyID)
	}
	for _, table := range []string{"operation_categories", "profession_categories", "grc_categories"} {
		child := f.id(t, "INSERT INTO "+table+"(name,parent_id) VALUES ('Child',1) RETURNING category_id")
		f.fails(t, "23514", "UPDATE "+table+" SET parent_id=$1 WHERE category_id=1", child)
	}
}

func TestLab6IntegrationRoundTrip(t *testing.T) {
	f := lab6DB(t)
	f.exec(t, "SELECT freeze_product($1)", f.root)
	for _, suffix := range []string{"down", "up"} {
		data, err := os.ReadFile("../../../migrations/008_lab6." + suffix + ".sql")
		if err != nil {
			t.Fatal(err)
		}
		f.exec(t, string(data))
		f.check(t, "SELECT count(*)=3 AND bool_and(frozen_at IS NOT NULL) FROM product")
		copyID := f.id(t, "SELECT create_modification($1,'After migration')", f.root)
		f.exec(t, "DELETE FROM product WHERE product_id=$1", copyID)
	}
	f.check(t, "SELECT count(*)=0 FROM tm")
	if err := Seed(f.ctx, f.db, "../fixtures"); err != nil {
		t.Fatal(err)
	}
	f.check(t, "SELECT count(*)=3 FROM ho")
}
