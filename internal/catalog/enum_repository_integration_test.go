package catalog_test

import (
	"errors"
	"path/filepath"
	"testing"

	"m/internal/catalog"
	database "m/internal/db/postgres"
)

func TestEnumRepositoryIntegration(t *testing.T) {
	ctx, pool := enumTestDB(t)
	r := catalog.NewEnumRepository(pool)
	values := catalog.NewEnumValueRepository(pool)
	root := createEnum(t, ctx, r, "Root", "string", nil)
	child := createEnum(t, ctx, r, "Child", "string", &root.ID)
	leaf := createEnum(t, ctx, r, "Leaf", "string", &child.ID)
	desc, err := r.Descendants(ctx, root.ID)
	if err != nil || len(desc) != 2 || desc[0].ID != child.ID || desc[1].ID != leaf.ID {
		t.Fatalf("descendants: %+v, %v", desc, err)
	}
	anc, err := r.Ancestors(ctx, leaf.ID)
	if err != nil || len(anc) != 2 || anc[0].ID != child.ID || anc[1].ID != root.ID {
		t.Fatalf("ancestors: %+v, %v", anc, err)
	}
	tree, err := r.Tree(ctx)
	if err != nil || len(tree) != 1 || tree[0].Children[0].Children[0].Depth != 3 {
		t.Fatalf("tree: %+v, %v", tree, err)
	}
	if _, err = r.Ancestors(ctx, 99999); !errors.Is(err, catalog.ErrNotFound) {
		t.Fatal(err)
	}
	changed := root.EnumInput
	changed.ParentID = &leaf.ID
	if _, err = r.Update(ctx, root.ID, changed); !errors.Is(err, catalog.ErrConflict) {
		t.Fatalf("cycle allowed: %v", err)
	}
	if err = r.Delete(ctx, root.ID); !errors.Is(err, catalog.ErrConflict) {
		t.Fatalf("deleted parent: %v", err)
	}
	changed.ParentID = ref(int32(99999))
	if _, err = r.Update(ctx, root.ID, changed); !errors.Is(err, catalog.ErrInvalid) {
		t.Fatal(err)
	}
	patch := catalog.EnumPatch{ShortName: catalog.PatchField[string]{Present: true, Value: ref("short")}}
	updated, err := r.Patch(ctx, root.ID, patch)
	if err != nil || updated.ShortName == nil || *updated.ShortName != "short" || updated.Name != "Root" {
		t.Fatalf("patch: %+v %v", updated, err)
	}
	patch.ShortName.Value = nil
	updated, err = r.Patch(ctx, root.ID, patch)
	if err != nil || updated.ShortName != nil {
		t.Fatal(err)
	}
	v := createValue(t, ctx, values, leaf.ID, "value")
	changed = leaf.EnumInput
	changed.EnumType = "integer"
	if _, err = r.Update(ctx, leaf.ID, changed); !errors.Is(err, catalog.ErrConflict) {
		t.Fatalf("changed populated type: %v", err)
	}
	if err = r.Delete(ctx, leaf.ID); !errors.Is(err, catalog.ErrConflict) {
		t.Fatalf("deleted enum with values: %v", err)
	}
	if err = values.Delete(ctx, v.ID); err != nil {
		t.Fatal(err)
	}
	if _, err = r.Update(ctx, leaf.ID, changed); err != nil {
		t.Fatal(err)
	}
	if err = r.Delete(ctx, leaf.ID); err != nil {
		t.Fatal(err)
	}
	if err = r.Delete(ctx, leaf.ID); !errors.Is(err, catalog.ErrNotFound) {
		t.Fatal(err)
	}
}

func TestEnumMigrationsAndSeedIntegration(t *testing.T) {
	ctx, pool := enumTestDB(t)
	if err := database.Seed(ctx, pool, filepath.Join("..", "db", "fixtures")); err != nil {
		t.Fatalf("seed after migration: %v", err)
	}
	r := catalog.NewEnumRepository(pool)
	items, err := r.List(ctx)
	if err != nil || len(items) == 0 {
		t.Fatalf("seed enums: %v", err)
	}
	applyEnumMigration(t, ctx, pool, filepath.Join("..", "..", "migrations", "005_enum_api_constraints.down.sql"))
	applyEnumMigration(t, ctx, pool, filepath.Join("..", "..", "migrations", "005_enum_api_constraints.up.sql"))
	if _, err = pool.Exec(ctx, "INSERT INTO enum_categories(name,enum_type) VALUES('invalid','unknown')"); err == nil {
		t.Fatal("invalid enum_type accepted")
	}
}

func TestEnumConcurrentHierarchyIntegration(t *testing.T) {
	ctx, pool := enumTestDB(t)
	r := catalog.NewEnumRepository(pool)
	a := createEnum(t, ctx, r, "A", "string", nil)
	b := createEnum(t, ctx, r, "B", "string", nil)
	a.ParentID = &b.ID
	b.ParentID = &a.ID
	start := make(chan struct{})
	result := make(chan error, 2)
	for _, v := range []catalog.Enum{a, b} {
		go func(v catalog.Enum) { <-start; _, err := r.Update(ctx, v.ID, v.EnumInput); result <- err }(v)
	}
	close(start)
	ok, conflict := 0, 0
	for range 2 {
		err := <-result
		if err == nil {
			ok++
		} else if errors.Is(err, catalog.ErrConflict) {
			conflict++
		} else {
			t.Fatal(err)
		}
	}
	if ok != 1 || conflict != 1 {
		t.Fatalf("success=%d conflict=%d", ok, conflict)
	}
}

func TestEnumLegacyCycleIntegration(t *testing.T) {
	ctx, pool := enumTestDB(t)
	r := catalog.NewEnumRepository(pool)
	a := createEnum(t, ctx, r, "A", "string", nil)
	b := createEnum(t, ctx, r, "B", "string", &a.ID)
	if _, err := pool.Exec(ctx, "UPDATE enum_categories SET parent_id=$1 WHERE category_id=$2", b.ID, a.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := r.Tree(ctx); !errors.Is(err, catalog.ErrConflict) {
		t.Fatalf("legacy cycle not detected: %v", err)
	}
	if _, err := r.Descendants(ctx, a.ID); err != nil {
		t.Fatal(err)
	}
}
