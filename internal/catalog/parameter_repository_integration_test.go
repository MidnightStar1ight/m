package catalog_test

import (
	"errors"
	"m/internal/catalog"
	"testing"
)

func TestParameterDefinitionsIntegration(t *testing.T) {
	f := newParameterFixture(t)
	root, err := f.types.Create(f.ctx, catalog.ParamTypeInput{Name: "Number", ParameterType: "real"})
	if err != nil {
		t.Fatal(err)
	}
	child, err := f.types.Create(f.ctx, catalog.ParamTypeInput{Name: "Specific", ParameterType: "real", ParentID: &root.ID})
	if err != nil {
		t.Fatal(err)
	}
	for _, query := range []func() ([]catalog.ParamType, error){func() ([]catalog.ParamType, error) { return f.types.Ancestors(f.ctx, child.ID) }, func() ([]catalog.ParamType, error) { return f.types.Descendants(f.ctx, root.ID) }} {
		v, err := query()
		if err != nil || len(v) != 1 {
			t.Fatalf("hierarchy=%+v %v", v, err)
		}
	}
	tree, err := f.types.Tree(f.ctx)
	if err != nil || len(tree) != 1 || tree[0].Children[0].Depth != 2 {
		t.Fatalf("tree=%+v %v", tree, err)
	}
	input := root.ParamTypeInput
	input.ParentID = &child.ID
	if _, err = f.types.Update(f.ctx, root.ID, input); !errors.Is(err, catalog.ErrConflict) {
		t.Fatalf("cycle=%v", err)
	}
	if err = f.types.Delete(f.ctx, root.ID); !errors.Is(err, catalog.ErrConflict) {
		t.Fatalf("parent delete=%v", err)
	}
	c, err := f.classes.Create(f.ctx, catalog.ClassParameterInput{Name: "Protein", ParameterID: &child.ID, CategoryID: &f.category, MinValue: ref(10.0), MaxValue: ref(100.0)})
	if err != nil {
		t.Fatal(err)
	}
	special, err := f.classes.Create(f.ctx, catalog.ClassParameterInput{Name: "Child definition", ParameterID: &child.ID, CategoryID: &f.child, ParentID: &c.ID})
	if err != nil {
		t.Fatal(err)
	}
	for _, query := range []func() ([]catalog.ClassParameter, error){func() ([]catalog.ClassParameter, error) { return f.classes.Ancestors(f.ctx, special.ID) }, func() ([]catalog.ClassParameter, error) { return f.classes.Descendants(f.ctx, c.ID) }} {
		v, err := query()
		if err != nil || len(v) != 1 {
			t.Fatalf("hierarchy=%+v %v", v, err)
		}
	}
	ct, err := f.classes.Tree(f.ctx)
	if err != nil || len(ct) != 1 || ct[0].Children[0].Depth != 2 {
		t.Fatalf("tree=%+v %v", ct, err)
	}
	ci := c.ClassParameterInput
	ci.ParentID = &special.ID
	if _, err = f.classes.Update(f.ctx, c.ID, ci); !errors.Is(err, catalog.ErrConflict) {
		t.Fatalf("class cycle=%v", err)
	}
	if err = f.classes.Delete(f.ctx, c.ID); !errors.Is(err, catalog.ErrConflict) {
		t.Fatalf("class parent delete=%v", err)
	}
	v, total, err := f.classes.ListForCategory(f.ctx, f.child, catalog.ClassParameterFilter{Limit: 20})
	if err != nil || total != 1 || len(v) != 1 || v[0].ID != special.ID {
		t.Fatalf("unexpected inheritance: %+v %d %v", v, total, err)
	}
	v, total, err = f.classes.List(f.ctx, catalog.ClassParameterFilter{ParameterID: &child.ID, Limit: 1, Offset: 50})
	if err != nil || total != 2 || len(v) != 0 {
		t.Fatalf("page=%+v %d %v", v, total, err)
	}
	if _, _, err = f.classes.ListForCategory(f.ctx, 999999, catalog.ClassParameterFilter{Limit: 20}); !errors.Is(err, catalog.ErrNotFound) {
		t.Fatal(err)
	}
	input = child.ParamTypeInput
	input.ParameterType = "int"
	if _, err = f.types.Update(f.ctx, child.ID, input); !errors.Is(err, catalog.ErrConflict) {
		t.Fatalf("used type changed=%v", err)
	}
	if err = f.types.Delete(f.ctx, child.ID); !errors.Is(err, catalog.ErrConflict) {
		t.Fatalf("used type deleted=%v", err)
	}
	updated, err := f.classes.Patch(f.ctx, c.ID, catalog.ClassParameterPatch{MinValue: catalog.PatchField[float64]{Present: true}})
	if err != nil || updated.MinValue != nil || updated.MaxValue == nil {
		t.Fatalf("patch=%+v %v", updated, err)
	}
	ci = updated.ClassParameterInput
	ci.CategoryID = ref(int32(99999))
	if _, err = f.classes.Update(f.ctx, c.ID, ci); !errors.Is(err, catalog.ErrInvalid) {
		t.Fatalf("invalid category=%v", err)
	}
	if err = f.classes.Delete(f.ctx, special.ID); err != nil {
		t.Fatal(err)
	}
	if err = f.classes.Delete(f.ctx, c.ID); err != nil {
		t.Fatal(err)
	}
	if err = f.types.Delete(f.ctx, child.ID); err != nil {
		t.Fatal(err)
	}
	if err = f.types.Delete(f.ctx, root.ID); err != nil {
		t.Fatal(err)
	}
	if _, err = f.types.Get(f.ctx, root.ID); !errors.Is(err, catalog.ErrNotFound) {
		t.Fatal(err)
	}
}
