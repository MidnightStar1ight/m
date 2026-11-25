package catalog_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"m/internal/catalog"
	"m/internal/httpapi/testutil"
	"testing"
	"time"
)

func raw(v string) json.RawMessage { return json.RawMessage(v) }
func TestProductParameterSearchIntegration(t *testing.T) {
	f := newParameterFixture(t)
	num := f.class(t, "real")
	text := f.class(t, "string")
	date := f.class(t, "date")
	choice := f.class(t, "enum")
	integer := f.class(t, "int")
	ev := createValue(t, f.ctx, catalog.NewEnumValueRepository(f.db), *choice.EnumID, "vanilla")
	for _, input := range []catalog.ProductParameterValueInput{
		{ProductID: &f.product, ClassID: &num.ID, FloatValue: ref(24.0)},
		{ProductID: &f.second, ClassID: &num.ID, FloatValue: ref(10.0)},
		{ProductID: &f.product, ClassID: &text.ID, StringValue: ref("Milk_100%")},
		{ProductID: &f.product, ClassID: &date.ID, DateValue: ref(time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC))},
		{ProductID: &f.product, ClassID: &choice.ID, EnumValueID: &ev.ID},
		{ProductID: &f.product, ClassID: &integer.ID, IntValue: ref(int32(2))},
	} {
		if _, err := f.values.Create(f.ctx, input); err != nil {
			t.Fatal(err)
		}
	}
	// A duplicate legacy row must not duplicate a product in search output.
	if _, err := f.db.Exec(f.ctx, "INSERT INTO product_parameter_value(product_id,class_id,float_value) VALUES($1,$2,24)", f.product, num.ID); err != nil {
		t.Fatal(err)
	}
	var childProduct int32
	if err := f.db.QueryRow(f.ctx, "INSERT INTO product(name,category_id) VALUES('Legacy child',$1) RETURNING product_id", f.child).Scan(&childProduct); err != nil {
		t.Fatal(err)
	}
	if _, err := f.db.Exec(f.ctx, "INSERT INTO product_parameter_value(product_id,float_value) VALUES($1,100)", childProduct); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name    string
		filters []catalog.ProductParameterFilter
		total   int
	}{
		{"all", nil, 3},
		{"and", []catalog.ProductParameterFilter{{ClassID: num.ID, Op: "gte", Value: raw("20")}, {ClassID: text.ID, Op: "contains", Value: raw(`"milk_100%"`)}, {ClassID: choice.ID, Op: "in", Values: []json.RawMessage{raw(fmt.Sprint(ev.ID))}}}, 1},
		{"boundaries", []catalog.ProductParameterFilter{{ClassID: num.ID, Op: "between", Min: raw("10"), Max: raw("24")}}, 2},
		{"date", []catalog.ProductParameterFilter{{ClassID: date.ID, Op: "eq", Value: raw(`"2026-01-02T03:00:00+03:00"`)}}, 1},
		{"integer", []catalog.ProductParameterFilter{{ClassID: integer.ID, Op: "lt", Value: raw("3")}}, 1},
		{"string case sensitive", []catalog.ProductParameterFilter{{ClassID: text.ID, Op: "eq", Value: raw(`"milk_100%"`)}}, 0},
		{"contains literal", []catalog.ProductParameterFilter{{ClassID: text.ID, Op: "contains", Value: raw(`"_100%"`)}}, 1},
		{"sql is data", []catalog.ProductParameterFilter{{ClassID: text.ID, Op: "contains", Value: raw(`"' OR 1=1 --"`)}}, 0},
		{"missing", []catalog.ProductParameterFilter{{ClassID: num.ID, Op: "gt", Value: raw("99")}}, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			input := catalog.ProductSearchInput{Filters: tc.filters}
			items, total, err := f.search.Search(f.ctx, input)
			if err != nil || total != tc.total || len(items) != tc.total {
				t.Fatalf("items=%+v total=%d err=%v", items, total, err)
			}
			for i := 1; i < len(items); i++ {
				if items[i-1].ID >= items[i].ID {
					t.Fatal("duplicate or unstable order")
				}
			}
			body, err := json.Marshal(input)
			if err != nil {
				t.Fatal(err)
			}
			w := testutil.Request(t, f.handler(), "POST", "/api/v1/products/search", string(body), 200)
			var response struct {
				Data       []catalog.Product
				Pagination struct{ Total int }
			}
			if err = json.Unmarshal(w.Body.Bytes(), &response); err != nil || response.Pagination.Total != tc.total {
				t.Fatalf("HTTP response=%s %v", w.Body.String(), err)
			}
		})
	}
	items, total, err := f.search.Search(f.ctx, catalog.ProductSearchInput{CategoryID: &f.category, IncludeDescendants: true, Limit: ref(1), Page: ref(99)})
	if err != nil || total != 3 || len(items) != 0 {
		t.Fatalf("page=%+v %d %v", items, total, err)
	}
	_, total, err = f.search.Search(f.ctx, catalog.ProductSearchInput{CategoryID: &f.category})
	if err != nil || total != 2 {
		t.Fatalf("category=%d %v", total, err)
	}
	for _, filter := range []catalog.ProductParameterFilter{
		{ClassID: 99999, Op: "eq", Value: raw("1")},
		{ClassID: num.ID, Op: "contains", Value: raw(`"x"`)},
		{ClassID: num.ID, Op: "between", Min: raw("50"), Max: raw("1")},
		{ClassID: date.ID, Op: "eq", Value: raw(`"2026-01-02"`)},
		{ClassID: num.ID, Op: "eq", Value: raw("null")},
		{ClassID: integer.ID, Op: "eq", Value: raw("1.5")},
		{ClassID: choice.ID, Op: "eq", Value: raw("99999")},
	} {
		if _, _, err := f.search.Search(f.ctx, catalog.ProductSearchInput{Filters: []catalog.ProductParameterFilter{filter}}); !errors.Is(err, catalog.ErrInvalid) {
			t.Fatalf("accepted %+v: %v", filter, err)
		}
	}
}
