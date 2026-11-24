package catalog_test

import (
	"errors"
	"testing"

	"m/internal/catalog"
)

func TestEnumValueRepositoryIntegration(t *testing.T) {
	ctx, pool := enumTestDB(t)
	enums := catalog.NewEnumRepository(pool)
	r := catalog.NewEnumValueRepository(pool)
	root := createEnum(t, ctx, enums, "Root", "string", nil)
	child := createEnum(t, ctx, enums, "Child", "string", &root.ID)
	v := createValue(t, ctx, r, root.ID, "vanilla")
	createValue(t, ctx, r, child.ID, "chocolate")
	if _, err := r.Create(ctx, catalog.EnumValueInput{Name: "bad", EnumID: &root.ID, IntValue: ref(int32(1))}); !errors.Is(err, catalog.ErrInvalid) {
		t.Fatalf("type mismatch accepted: %v", err)
	}
	if _, err := r.Create(ctx, catalog.EnumValueInput{Name: "bad", EnumID: ref(int32(99999)), StringValue: ref("x")}); !errors.Is(err, catalog.ErrInvalid) {
		t.Fatal(err)
	}
	items, total, err := r.List(ctx, &root.ID, false, "", 20, 0)
	if err != nil || total != 1 || len(items) != 1 {
		t.Fatalf("direct: %+v %d %v", items, total, err)
	}
	items, total, err = r.List(ctx, &root.ID, true, "", 1, 1)
	if err != nil || total != 2 || len(items) != 1 {
		t.Fatalf("descendants: %+v %d %v", items, total, err)
	}
	items, total, err = r.List(ctx, &root.ID, true, "", 1, 100)
	if err != nil || total != 2 || len(items) != 0 {
		t.Fatalf("empty page lost total: %+v %d %v", items, total, err)
	}
	items, total, err = r.List(ctx, nil, false, "VAN", 20, 0)
	if err != nil || total != 1 || len(items) != 1 {
		t.Fatalf("search: %+v %d %v", items, total, err)
	}
	items, total, err = r.List(ctx, ref(int32(99999)), false, "", 20, 0)
	if err != nil || total != 0 || len(items) != 0 {
		t.Fatal(err)
	}
	if _, err = pool.Exec(ctx, "UPDATE enum_value SET times_selected=11 WHERE value_id=$1", v.ID); err != nil {
		t.Fatal(err)
	}
	patch := catalog.EnumValuePatch{Name: catalog.PatchField[string]{Present: true, Value: ref("renamed")}}
	v, err = r.Patch(ctx, v.ID, patch)
	if err != nil || v.Name != "renamed" || v.StringValue == nil || *v.StringValue != "vanilla" || v.TimesSelected != 11 {
		t.Fatalf("patch: %+v %v", v, err)
	}
	integer := createEnum(t, ctx, enums, "Integers", "integer", nil)
	patch = catalog.EnumValuePatch{
		EnumID:      catalog.PatchField[int32]{Present: true, Value: &integer.ID},
		StringValue: catalog.PatchField[string]{Present: true},
		IntValue:    catalog.PatchField[int32]{Present: true, Value: ref(int32(0))},
	}
	v, err = r.Patch(ctx, v.ID, patch)
	if err != nil || v.IntValue == nil || *v.IntValue != 0 || v.StringValue != nil || v.TimesSelected != 11 {
		t.Fatalf("type transfer: %+v %v", v, err)
	}
	replace := catalog.EnumValueInput{Name: "replaced", EnumID: &integer.ID, IntValue: ref(int32(9))}
	v, err = r.Update(ctx, v.ID, replace)
	if err != nil || v.TimesSelected != 11 {
		t.Fatalf("PUT changed counter: %+v %v", v, err)
	}
	floatEnum := createEnum(t, ctx, enums, "Floats", "float", nil)
	if _, err = r.Create(ctx, catalog.EnumValueInput{Name: "float", EnumID: &floatEnum.ID, FloatValue: ref(2.5)}); err != nil {
		t.Fatal(err)
	}
	imageEnum := createEnum(t, ctx, enums, "Images", "image", nil)
	if _, err = r.Create(ctx, catalog.EnumValueInput{Name: "image", EnumID: &imageEnum.ID, ImageValue: ref("https://example.com/x.png")}); err != nil {
		t.Fatal(err)
	}
	if err = r.Delete(ctx, v.ID); err != nil {
		t.Fatal(err)
	}
	if _, err = r.Get(ctx, v.ID); !errors.Is(err, catalog.ErrNotFound) {
		t.Fatal(err)
	}
	if err = r.Delete(ctx, v.ID); !errors.Is(err, catalog.ErrNotFound) {
		t.Fatal(err)
	}
}

func TestEnumDeletionRestrictionsIntegration(t *testing.T) {
	ctx, pool := enumTestDB(t)
	enums := catalog.NewEnumRepository(pool)
	values := catalog.NewEnumValueRepository(pool)
	e := createEnum(t, ctx, enums, "Referenced", "string", nil)
	v := createValue(t, ctx, values, e.ID, "value")
	var productID, classID int32
	if err := pool.QueryRow(ctx, "INSERT INTO product(name) VALUES('product') RETURNING product_id").Scan(&productID); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, "INSERT INTO class_parameter(name,enum_category_id) VALUES('class',$1) RETURNING class_id", e.ID).Scan(&classID); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, "INSERT INTO product__enum_value(product_id,value_id) VALUES($1,$2)", productID, v.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, "INSERT INTO product_parameter_value(class_id,value_id,product_id) VALUES($1,$2,$3)", classID, v.ID, productID); err != nil {
		t.Fatal(err)
	}
	if err := values.Delete(ctx, v.ID); !errors.Is(err, catalog.ErrConflict) {
		t.Fatalf("deleted linked value: %v", err)
	}
	if _, err := pool.Exec(ctx, "DELETE FROM product__enum_value WHERE value_id=$1", v.ID); err != nil {
		t.Fatal(err)
	}
	if err := values.Delete(ctx, v.ID); !errors.Is(err, catalog.ErrConflict) {
		t.Fatalf("deleted parameter value: %v", err)
	}
	var count int
	if err := pool.QueryRow(ctx, "SELECT COUNT(*) FROM product_parameter_value WHERE value_id=$1", v.ID).Scan(&count); err != nil || count != 1 {
		t.Fatalf("link lost: %d %v", count, err)
	}
	if _, err := pool.Exec(ctx, "DELETE FROM product_parameter_value WHERE value_id=$1", v.ID); err != nil {
		t.Fatal(err)
	}
	if err := values.Delete(ctx, v.ID); err != nil {
		t.Fatal(err)
	}
	if err := enums.Delete(ctx, e.ID); !errors.Is(err, catalog.ErrConflict) {
		t.Fatalf("deleted enum referenced by class: %v", err)
	}
	if _, err := pool.Exec(ctx, "DELETE FROM class_parameter WHERE class_id=$1", classID); err != nil {
		t.Fatal(err)
	}
	if err := enums.Delete(ctx, e.ID); err != nil {
		t.Fatal(err)
	}
}

func TestEnumConcurrentTypeChangeIntegration(t *testing.T) {
	ctx, pool := enumTestDB(t)
	enums := catalog.NewEnumRepository(pool)
	values := catalog.NewEnumValueRepository(pool)
	e := createEnum(t, ctx, enums, "Type", "string", nil)
	start := make(chan struct{})
	result := make(chan error, 2)
	go func() {
		<-start
		input := e.EnumInput
		input.EnumType = "integer"
		_, err := enums.Update(ctx, e.ID, input)
		result <- err
	}()
	go func() {
		<-start
		_, err := values.Create(ctx, catalog.EnumValueInput{Name: "text", EnumID: &e.ID, StringValue: ref("x")})
		result <- err
	}()
	close(start)
	ok, rejected := 0, 0
	for range 2 {
		err := <-result
		if err == nil {
			ok++
		} else if errors.Is(err, catalog.ErrConflict) || errors.Is(err, catalog.ErrInvalid) {
			rejected++
		} else {
			t.Fatal(err)
		}
	}
	if ok != 1 || rejected != 1 {
		t.Fatalf("success=%d rejected=%d", ok, rejected)
	}
}
