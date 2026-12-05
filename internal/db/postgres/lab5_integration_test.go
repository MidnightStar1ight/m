package postgres

import (
	"os"
	"testing"
)

func TestLab5IntegrationCalculations(t *testing.T) {
	f := lab5DB(t)
	f.check(t, "SELECT count(*)=4 AND max(depth)=2 FROM find_bom($1)", f.root)
	f.check(t, "SELECT count(*)=2 AND bool_and(normalized_quantity>0) FROM find_bom($1) WHERE component_id=$2", f.root, f.material)
	f.check(t, "SELECT total_quantity=30 AND ei_id=1 FROM calc_bom($1,3) WHERE component_id=$2", f.root, f.material)
	f.check(t, "SELECT total_quantity=1.5 AND ei_id=2 FROM calc_bom($1,3) WHERE component_id=$2", f.root, f.piece)
	f.check(t, "SELECT count(*)=1 FROM calc_bom($1,3,1)", f.root)
	f.check(t, "SELECT count(*)=2 FROM calc_bom($1,3,1,true)", f.root)
	f.check(t, "SELECT count(*)=2 FROM calc_bom_by_class($1,3,1,true)", f.root)
	f.check(t, "SELECT component_id=$1 AND total_quantity=2 FROM calc_bom($1,2)", f.material)
	f.check(t, "SELECT count(*)=0 FROM find_bom($1)", f.material)
	for _, q := range []string{"0", "-1", "'NaN'", "'Infinity'", "NULL"} {
		f.fails(t, "23514", "SELECT * FROM calc_bom($1,"+q+"::numeric)", f.root)
	}
	f.fails(t, "P0002", "SELECT * FROM calc_bom($1,1,99999)", f.root)
	f.fails(t, "23514", "SELECT * FROM calc_bom($1,1,NULL,true)", f.root)
	f.fails(t, "P0002", "SELECT * FROM find_bom(99999)")
	f.fails(t, "P0002", "SELECT * FROM calc_bom(99999,1)")
}

func TestLab5IntegrationVersions(t *testing.T) {
	f := lab5DB(t)
	f.exec(t, "INSERT INTO enum_categories(name,enum_type) VALUES ('Taste','string'); INSERT INTO enum_value(name,category_id,string_value) VALUES ('Vanilla',1,'vanilla')")
	f.exec(t, "INSERT INTO product__enum_value(product_id,value_id) VALUES ($1,1);", f.root)
	f.exec(t, "INSERT INTO product_parameter_value(product_id,float_value) VALUES ($1,12.5)", f.root)
	f.fails(t, "23514", "SELECT create_modification($1,'Draft source')", f.root)
	f.exec(t, "SELECT freeze_product($1)", f.root)
	f.exec(t, "SELECT freeze_product($1)", f.root) // idempotent
	f.fails(t, "23514", "UPDATE product SET name='overwrite' WHERE product_id=$1", f.root)
	f.fails(t, "23514", "UPDATE product SET frozen_at=NULL WHERE product_id=$1", f.root)
	f.fails(t, "23514", "DELETE FROM product WHERE product_id=$1", f.root)
	f.fails(t, "23514", "UPDATE product_specification SET quantity=8 WHERE product_id=$1", f.root)
	f.fails(t, "23514", "DELETE FROM product_specification WHERE product_id=$1", f.root)
	f.fails(t, "23514", "DELETE FROM product__enum_value WHERE product_id=$1", f.root)
	f.fails(t, "23514", "UPDATE product_parameter_value SET float_value=10 WHERE product_id=$1", f.root)

	modification := f.id(t, "SELECT create_modification($1,'Vanilla mix')", f.root)
	version := f.id(t, "SELECT register_change($1,'More powder')", f.root)
	f.check(t, "SELECT base_product_id=$2 AND previous_version_id IS NULL AND frozen_at IS NULL FROM product WHERE product_id=$1", modification, f.root)
	f.check(t, "SELECT previous_version_id=$2 AND base_product_id IS NULL AND change_description='More powder' AND frozen_at IS NULL FROM product WHERE product_id=$1", version, f.root)
	for _, id := range []int{modification, version} {
		f.check(t, "SELECT count(*)=3 FROM product_specification WHERE product_id=$1", id)
		f.check(t, "SELECT count(*)=1 AND min(value_id)=1 FROM product__enum_value WHERE product_id=$1", id)
		f.check(t, "SELECT count(*)=1 AND min(float_value)=12.5 FROM product_parameter_value WHERE product_id=$1", id)
	}
	f.fails(t, "23505", "SELECT register_change($1,'Branch rejected')", f.root)
	f.fails(t, "23514", "SELECT register_change($1,'  ')", f.root)
	f.exec(t, "UPDATE product_specification SET quantity=6 WHERE product_id=$1 AND component_id=$2", version, f.material)
	f.exec(t, "SELECT freeze_product($1)", version)
	f.check(t, "SELECT total_quantity=36 FROM calc_bom($1,3) WHERE component_id=$2", version, f.material)
	f.check(t, "SELECT total_quantity=30 FROM calc_bom($1,3) WHERE component_id=$2", f.root, f.material)
	f.check(t, "SELECT total_quantity=30 FROM calc_bom($1,3) WHERE component_id=$2", modification, f.material)
	f.exec(t, "SELECT freeze_product($1)", modification)
	next := f.id(t, "SELECT register_change($1,'Next modification version')", modification)
	f.check(t, "SELECT base_product_id=$2 AND previous_version_id=$3 FROM product WHERE product_id=$1", next, f.root, modification)
	f.fails(t, "23514", "UPDATE product SET previous_version_id=NULL WHERE product_id=$1", next)
	f.exec(t, "DELETE FROM product WHERE product_id=$1", next)
	f.check(t, "SELECT count(*)=0 FROM product_specification WHERE product_id=$1", next)
}

func TestLab5IntegrationConstraintsAndRoundTrip(t *testing.T) {
	f := lab5DB(t)
	draft := f.id(t, "INSERT INTO product(name,category_id) VALUES ('Draft',2) RETURNING product_id")
	f.fails(t, "23514", "SELECT freeze_product($1)", draft)
	f.fails(t, "23514", "INSERT INTO product_specification(product_id,component_id,quantity,ei_id) VALUES ($1,$2,1,1)", draft, f.material)
	f.exec(t, "UPDATE product SET ei_id=2 WHERE product_id=$1", draft)
	f.fails(t, "23514", "INSERT INTO product_specification(product_id,component_id,quantity,ei_id) VALUES ($1,$1,1,2)", draft)
	f.fails(t, "23514", "INSERT INTO product_specification(product_id,component_id,quantity,ei_id) VALUES ($1,$2,1,2)", draft, f.root)
	f.fails(t, "23514", "INSERT INTO product_specification(product_id,component_id,quantity,ei_id) VALUES ($1,$2,1,2)", draft, f.material)
	f.fails(t, "23503", "INSERT INTO product_specification(product_id,component_id,quantity,ei_id) VALUES ($1,99999,1,1)", draft)
	for _, value := range []string{"0", "-1", "'NaN'"} {
		f.fails(t, "23514", "INSERT INTO product_specification(product_id,component_id,quantity,ei_id) VALUES ($1,$2,"+value+"::numeric,1)", draft, f.material)
		f.fails(t, "23514", "INSERT INTO product_specification(product_id,component_id,quantity,for_quantity,ei_id) VALUES ($1,$2,1,"+value+"::numeric,1)", draft, f.material)
	}
	f.exec(t, "INSERT INTO product_specification(product_id,component_id,quantity,ei_id) VALUES ($1,$2,1,1)", draft, f.material)
	f.fails(t, "23505", "INSERT INTO product_specification(product_id,component_id,quantity,ei_id) VALUES ($1,$2,2,1)", draft, f.material)
	f.fails(t, "23514", "UPDATE product_specification SET product_id=$1 WHERE product_id=$2", f.root, draft)
	f.fails(t, "23503", "DELETE FROM ei WHERE ei_id=1")
	// Back edges would require editing a frozen component and are rejected.
	f.fails(t, "23514", "INSERT INTO product_specification(product_id,component_id,quantity,ei_id) VALUES ($1,$2,1,2)", f.material, draft)
	f.fails(t, "23514", "INSERT INTO product(name,category_id,ei_id,base_product_id) VALUES ('Bad origin',2,2,$1)", draft)
	count := f.id(t, "SELECT count(*) FROM product")
	// Более поздняя миграция расширяет функции lab5: откат в обратном порядке.
	for _, step := range []string{"008_lab6.down", "007_lab5.down", "007_lab5.up", "008_lab6.up"} {
		data, err := os.ReadFile("../../../migrations/" + step + ".sql")
		if err != nil {
			t.Fatal(err)
		}
		f.exec(t, string(data))
		if got := f.id(t, "SELECT count(*) FROM product"); got != count {
			t.Fatalf("products lost after %s", step)
		}
	}
	f.check(t, "SELECT count(*)=0 FROM product_specification")
	f.check(t, "SELECT bool_and(frozen_at IS NULL) FROM product")
	// Old fixtures still load after down/up and retain their historical ID ordering.
	if err := Seed(f.ctx, f.db, "../fixtures"); err != nil {
		t.Fatal(err)
	}
	f.check(t, "SELECT count(*)=3 FROM ho")
}
