package catalog_test

import (
	"errors"
	"m/internal/catalog"
	"testing"
)

func TestParameterConcurrentWritesIntegration(t *testing.T) {
	f := newParameterFixture(t)
	c := f.class(t, "real")
	start := make(chan struct{})
	result := make(chan error, 2)
	for range 2 {
		go func() {
			<-start
			_, err := f.values.Create(f.ctx, catalog.ProductParameterValueInput{ProductID: &f.product, ClassID: &c.ID, FloatValue: ref(1.0)})
			result <- err
		}()
	}
	close(start)
	success, conflict := 0, 0
	for range 2 {
		err := <-result
		if err == nil {
			success++
		} else if errors.Is(err, catalog.ErrConflict) {
			conflict++
		} else {
			t.Fatal(err)
		}
	}
	if success != 1 || conflict != 1 {
		t.Fatalf("success=%d conflict=%d", success, conflict)
	}
	a := f.class(t, "string")
	b := f.class(t, "string")
	a.ParentID = &b.ID
	b.ParentID = &a.ID
	start = make(chan struct{})
	result = make(chan error, 2)
	for _, input := range []catalog.ClassParameter{a, b} {
		go func(v catalog.ClassParameter) {
			<-start
			_, err := f.classes.Update(f.ctx, v.ID, v.ClassParameterInput)
			result <- err
		}(input)
	}
	close(start)
	success, conflict = 0, 0
	for range 2 {
		err := <-result
		if err == nil {
			success++
		} else if errors.Is(err, catalog.ErrConflict) {
			conflict++
		} else {
			t.Fatal(err)
		}
	}
	if success != 1 || conflict != 1 {
		t.Fatalf("hierarchy success=%d conflict=%d", success, conflict)
	}
}
