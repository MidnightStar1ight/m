package catalog_test

import (
	"context"
	"github.com/jackc/pgx/v5/pgxpool"
	"m/internal/catalog"
	"m/internal/httpapi"
	"testing"
)

type parameterFixture struct {
	ctx                              context.Context
	db                               *pgxpool.Pool
	types                            *catalog.ParamTypeRepository
	classes                          *catalog.ClassParameterRepository
	values                           *catalog.ProductParameterValueRepository
	search                           *catalog.ProductSearchRepository
	category, child, product, second int32
}

func newParameterFixture(t *testing.T) *parameterFixture {
	t.Helper()
	ctx, db := enumTestDB(t)
	f := &parameterFixture{ctx: ctx, db: db, types: catalog.NewParamTypeRepository(db), classes: catalog.NewClassParameterRepository(db), values: catalog.NewProductParameterValueRepository(db), search: catalog.NewProductSearchRepository(db)}
	if err := db.QueryRow(ctx, "INSERT INTO product_categories(name) VALUES('Root') RETURNING category_id").Scan(&f.category); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(ctx, "INSERT INTO product_categories(name,parent_id) VALUES('Child',$1) RETURNING category_id", f.category).Scan(&f.child); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(ctx, "INSERT INTO product(name,category_id) VALUES('First product',$1) RETURNING product_id", f.category).Scan(&f.product); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(ctx, "INSERT INTO product(name,category_id) VALUES('Second product',$1) RETURNING product_id", f.category).Scan(&f.second); err != nil {
		t.Fatal(err)
	}
	return f
}
func (f *parameterFixture) class(t *testing.T, kind string) catalog.ClassParameter {
	t.Helper()
	typ, err := f.types.Create(f.ctx, catalog.ParamTypeInput{Name: kind, ParameterType: kind})
	if err != nil {
		t.Fatal(err)
	}
	input := catalog.ClassParameterInput{Name: kind, ParameterID: &typ.ID, CategoryID: &f.category}
	if kind == "enum" {
		e := createEnum(t, f.ctx, catalog.NewEnumRepository(f.db), "Choices", "string", nil)
		input.EnumID = &e.ID
	}
	v, err := f.classes.Create(f.ctx, input)
	if err != nil {
		t.Fatal(err)
	}
	return v
}
func (f *parameterFixture) handler() *httpapi.Handler {
	return httpapi.NewHandler(httpapi.Dependencies{ParamTypes: f.types, ClassParameters: f.classes, ProductParameterValues: f.values, ProductSearch: f.search})
}
