package postgres

import (
	"context"
	"errors"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"testing"
)

type lab5Fixture struct {
	ctx                             context.Context
	db                              *pgxpool.Pool
	material, piece, assembly, root int
}

func lab5DB(t *testing.T) lab5Fixture {
	t.Helper()
	ctx, db := seedTestDB(t)
	f := lab5Fixture{ctx: ctx, db: db}
	f.exec(t, "INSERT INTO ei(name) VALUES ('gram'),('piece'); INSERT INTO product_categories(name,parent_id) VALUES ('Materials',NULL),('Assemblies',NULL),('Powders',1)")
	f.material = f.id(t, "INSERT INTO product(name,category_id,ei_id) VALUES ('Powder',3,1) RETURNING product_id")
	f.piece = f.id(t, "INSERT INTO product(name,category_id,ei_id) VALUES ('Scoop',1,2) RETURNING product_id")
	f.exec(t, "SELECT freeze_product($1),freeze_product($2)", f.material, f.piece)
	f.assembly = f.id(t, "INSERT INTO product(name,category_id,ei_id) VALUES ('Premix',2,2) RETURNING product_id")
	f.exec(t, "INSERT INTO product_specification(product_id,component_id,quantity,for_quantity,ei_id) VALUES ($1,$2,30,10,1)", f.assembly, f.material)
	f.exec(t, "SELECT freeze_product($1)", f.assembly)
	f.root = f.id(t, "INSERT INTO product(name,category_id,ei_id) VALUES ('Mix',2,2) RETURNING product_id")
	f.exec(t, "INSERT INTO product_specification(product_id,component_id,quantity,for_quantity,ei_id) VALUES ($1,$2,2,1,2),($1,$3,4,1,1),($1,$4,1,2,2)", f.root, f.assembly, f.material, f.piece)
	return f
}
func (f lab5Fixture) exec(t *testing.T, sql string, args ...any) {
	t.Helper()
	if _, err := f.db.Exec(f.ctx, sql, args...); err != nil {
		t.Fatalf("%s: %v", sql, err)
	}
}
func (f lab5Fixture) id(t *testing.T, sql string, args ...any) int {
	t.Helper()
	var id int
	if err := f.db.QueryRow(f.ctx, sql, args...).Scan(&id); err != nil {
		t.Fatalf("%s: %v", sql, err)
	}
	return id
}
func (f lab5Fixture) check(t *testing.T, sql string, args ...any) {
	t.Helper()
	var ok bool
	if err := f.db.QueryRow(f.ctx, sql, args...).Scan(&ok); err != nil {
		t.Fatalf("%s: %v", sql, err)
	}
	if !ok {
		t.Fatalf("check failed: %s", sql)
	}
}
func (f lab5Fixture) fails(t *testing.T, code, sql string, args ...any) {
	t.Helper()
	_, err := f.db.Exec(f.ctx, sql, args...)
	lab5Error(t, err, code)
}
func lab5Error(t *testing.T, err error, code string) {
	t.Helper()
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) || pgErr.Code != code {
		t.Fatalf("expected SQLSTATE %s, got %v", code, err)
	}
}
