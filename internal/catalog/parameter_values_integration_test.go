package catalog_test

import (
	"errors"
	"m/internal/catalog"
	"testing"
	"time"
)

func TestParameterValuesIntegration(t *testing.T) {
	f := newParameterFixture(t)
	c := f.class(t, "real")
	c.MinValue = ref(10.0)
	c.MaxValue = ref(100.0)
	c.IsRequired = true
	var err error
	c, err = f.classes.Update(f.ctx, c.ID, c.ClassParameterInput)
	if err != nil {
		t.Fatal(err)
	}
	input := catalog.ProductParameterValueInput{ProductID: &f.product, ClassID: &c.ID, FloatValue: ref(24.0)}
	v, err := f.values.Create(f.ctx, input)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = f.values.Create(f.ctx, input); !errors.Is(err, catalog.ErrConflict) {
		t.Fatalf("duplicate=%v", err)
	}
	if err = f.classes.Delete(f.ctx, c.ID); !errors.Is(err, catalog.ErrConflict) {
		t.Fatalf("used class deleted=%v", err)
	}
	changed := c.ClassParameterInput
	changed.MaxValue = ref(20.0)
	if _, err = f.classes.Update(f.ctx, c.ID, changed); !errors.Is(err, catalog.ErrConflict) {
		t.Fatalf("used bounds changed=%v", err)
	}
	input.FloatValue = ref(101.0)
	if _, err = f.values.Update(f.ctx, v.ID, input); !errors.Is(err, catalog.ErrInvalid) {
		t.Fatalf("bounds=%v", err)
	}
	input.FloatValue = nil
	input.IntValue = ref(int32(24))
	if _, err = f.values.Update(f.ctx, v.ID, input); !errors.Is(err, catalog.ErrInvalid) {
		t.Fatalf("type=%v", err)
	}
	patched, err := f.values.Patch(f.ctx, v.ID, catalog.ProductParameterValuePatch{FloatValue: catalog.PatchField[float64]{Present: true, Value: ref(30.0)}})
	if err != nil || *patched.FloatValue != 30 {
		t.Fatalf("patch=%+v %v", patched, err)
	}
	// Failed atomic replacement must leave the old row and its ID unchanged.
	for _, batch := range []catalog.ReplaceParameterValuesInput{
		{Values: []catalog.ParameterValueData{}},
		{Values: []catalog.ParameterValueData{{ClassID: &c.ID, FloatValue: ref(33.0)}, {ClassID: &c.ID, FloatValue: ref(34.0)}}},
		{Values: []catalog.ParameterValueData{{ClassID: &c.ID, FloatValue: ref(101.0)}}},
	} {
		if _, err = f.values.ReplaceForProduct(f.ctx, f.product, batch); err == nil {
			t.Fatal("invalid batch accepted")
		}
		old, err := f.values.Get(f.ctx, v.ID)
		if err != nil || *old.FloatValue != 30 {
			t.Fatalf("rollback failed: %+v %v", old, err)
		}
	}
	replacement, err := f.values.ReplaceForProduct(f.ctx, f.product, catalog.ReplaceParameterValuesInput{Values: []catalog.ParameterValueData{{ClassID: &c.ID, FloatValue: ref(40.0)}}})
	if err != nil || len(replacement) != 1 || *replacement[0].FloatValue != 40 {
		t.Fatalf("replace=%+v %v", replacement, err)
	}
	// Legacy values with class_id=NULL are readable and can be explicitly repaired.
	var legacyID int32
	if err = f.db.QueryRow(f.ctx, "INSERT INTO product_parameter_value(product_id,float_value) VALUES($1,8) RETURNING parameter_id", f.second).Scan(&legacyID); err != nil {
		t.Fatal(err)
	}
	legacy, err := f.values.Get(f.ctx, legacyID)
	if err != nil || legacy.ClassID != nil {
		t.Fatalf("legacy=%+v %v", legacy, err)
	}
	items, total, err := f.values.ListForProduct(f.ctx, f.second, catalog.ProductParameterValueFilter{Limit: 20})
	if err != nil || total != 1 || len(items) != 1 {
		t.Fatalf("legacy list=%+v %d %v", items, total, err)
	}
	if _, err = f.values.Patch(f.ctx, legacyID, catalog.ProductParameterValuePatch{ClassID: catalog.PatchField[int32]{Present: true, Value: &c.ID}, FloatValue: catalog.PatchField[float64]{Present: true, Value: ref(20.0)}}); err != nil {
		t.Fatal(err)
	}
	descendant := f.class(t, "int")
	descendant.CategoryID = &f.child
	descendant, err = f.classes.Update(f.ctx, descendant.ID, descendant.ClassParameterInput)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = f.values.Create(f.ctx, catalog.ProductParameterValueInput{ProductID: &f.product, ClassID: &descendant.ID, IntValue: ref(int32(1))}); !errors.Is(err, catalog.ErrInvalid) {
		t.Fatalf("wrong category=%v", err)
	}
	for _, kind := range []string{"int", "string", "date", "enum"} {
		def := f.class(t, kind)
		val := catalog.ProductParameterValueInput{ProductID: &f.product, ClassID: &def.ID}
		switch kind {
		case "int":
			val.IntValue = ref(int32(0))
		case "string":
			val.StringValue = ref("")
		case "date":
			val.DateValue = ref(time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC))
		case "enum":
			ev := createValue(t, f.ctx, catalog.NewEnumValueRepository(f.db), *def.EnumID, "choice")
			val.EnumValueID = &ev.ID
		}
		saved, err := f.values.Create(f.ctx, val)
		if err != nil {
			t.Fatalf("%s: %v", kind, err)
		}
		if err = f.values.Delete(f.ctx, saved.ID); err != nil {
			t.Fatal(err)
		}
	}
}
