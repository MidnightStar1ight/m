package catalog_test

import (
	"encoding/json"
	"fmt"
	"m/internal/catalog"
	database "m/internal/db/postgres"
	"m/internal/httpapi"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func lab5API(t *testing.T) http.Handler {
	t.Helper()
	ctx, db := enumTestDB(t)
	if err := database.Seed(ctx, db, "../db/fixtures"); err != nil {
		t.Fatal(err)
	}
	products := catalog.NewProductRepository(db)
	return httpapi.NewHandler(httpapi.Dependencies{
		Products: products, CategoryProducts: products, Categories: catalog.NewCategoryRepository(db),
		ProductSearch:          catalog.NewProductSearchRepository(db),
		ProductParameterValues: catalog.NewProductParameterValueRepository(db),
		Specifications:         catalog.NewSpecificationRepository(db),
	})
}
func lab5Request(t *testing.T, h http.Handler, method, path, body string, status int) *httptest.ResponseRecorder {
	t.Helper()
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != status {
		t.Fatalf("%s %s: status %d, want %d: %s", method, path, w.Code, status, w.Body.String())
	}
	return w
}
func lab5Product(t *testing.T, w *httptest.ResponseRecorder) catalog.Product {
	t.Helper()
	var p catalog.Product
	if err := json.Unmarshal(w.Body.Bytes(), &p); err != nil {
		t.Fatal(err)
	}
	return p
}
func TestSpecificationHTTPIntegrationCalculations(t *testing.T) {
	h := lab5API(t)
	var bom struct {
		Data []catalog.BOMItem `json:"data"`
	}
	if err := json.Unmarshal(lab5Request(t, h, "GET", "/api/v1/products/1/bom", "", 200).Body.Bytes(), &bom); err != nil {
		t.Fatal(err)
	}
	paths := 0
	for _, b := range bom.Data {
		if b.ComponentID == 38 {
			paths++
		}
		if len(b.ProductPath) != b.Depth+1 {
			t.Fatal("invalid BOM path")
		}
	}
	if paths != 3 {
		t.Fatalf("filler paths: %d", paths)
	}
	var req catalog.Requirements
	if err := json.Unmarshal(lab5Request(t, h, "GET", "/api/v1/products/1/requirements?quantity=100&group_by=component", "", 200).Body.Bytes(), &req); err != nil {
		t.Fatal(err)
	}
	if req.UnitID != 1 || req.Product.CreatedAt == nil || len(req.Data) != 3 {
		t.Fatalf("invalid requirements: %+v", req)
	}
	for _, v := range req.Data {
		if v.ComponentID != nil && *v.ComponentID == 38 {
			n, _ := v.TotalQuantity.Float64()
			if n != 24 {
				t.Fatal(v)
			}
		}
	}
	req = catalog.Requirements{}
	if err := json.Unmarshal(lab5Request(t, h, "GET", "/api/v1/products/1/requirements?quantity=100", "", 200).Body.Bytes(), &req); err != nil {
		t.Fatal(err)
	}
	if req.GroupBy != "category" || len(req.Data) != 1 || req.Data[0].ComponentID != nil {
		t.Fatal("category grouping not applied")
	}
	n, _ := req.Data[0].TotalQuantity.Float64()
	if n != 100 {
		t.Fatal(req)
	}
	lab5Request(t, h, "GET", "/api/v1/products/1/requirements?quantity=100&category_id=19&include_descendants=true", "", 200)
	lab5Request(t, h, "GET", "/api/v1/products/1/requirements?quantity=100&category_id=999", "", 404)
	for _, path := range []string{"bom", "specification", "versions", "requirements?quantity=1"} {
		lab5Request(t, h, "GET", "/api/v1/products/999/"+path, "", 404)
	}
	p := lab5Product(t, lab5Request(t, h, "GET", "/api/v1/products/48", "", 200))
	if p.UnitID == nil || p.PreviousVersionID == nil || *p.PreviousVersionID != 1 || p.CreatedAt == nil || p.FrozenAt != nil {
		t.Fatalf("missing metadata: %+v", p)
	}
	for _, target := range []string{"/api/v1/products?limit=100", "/api/v1/categories/6/products"} {
		w := lab5Request(t, h, "GET", target, "", 200)
		if !strings.Contains(w.Body.String(), "\"created_at\"") || !strings.Contains(w.Body.String(), "\"frozen_at\"") {
			t.Fatalf("metadata missing: %s", target)
		}
	}
	lab5Request(t, h, "POST", "/api/v1/products/search", `{"category_id":6}`, 200)
	lab5Request(t, h, "GET", "/api/v1/catalog/tree", "", 200)
}
func TestSpecificationHTTPIntegrationLifecycle(t *testing.T) {
	h := lab5API(t)
	// The fixtures already contain the next version of each original.
	lab5Request(t, h, "POST", "/api/v1/products/1/versions", `{"change_description":"duplicate"}`, 409)
	lab5Request(t, h, "POST", "/api/v1/products/48/versions", `{"change_description":"draft source"}`, 409)
	w := lab5Request(t, h, "POST", "/api/v1/products/1/modifications", `{"name":"Independent mix"}`, 201)
	mod := lab5Product(t, w)
	if mod.BaseProductID == nil || *mod.BaseProductID != 1 || mod.PreviousVersionID != nil || mod.FrozenAt != nil || w.Header().Get("Location") != fmt.Sprintf("/api/v1/products/%d", mod.ID) {
		t.Fatal(mod)
	}
	path := fmt.Sprintf("/api/v1/products/%d", mod.ID)
	original := lab5Request(t, h, "GET", path+"/specification", "", 200).Body.String()
	// The first row is valid; failure on the second must roll back deletion and insertion.
	lab5Request(t, h, "PUT", path+"/specification", `{"items":[{"component_id":27,"quantity":1,"for_quantity":1,"ei_id":1},{"component_id":999,"quantity":1,"for_quantity":1,"ei_id":1}]}`, 400)
	if got := lab5Request(t, h, "GET", path+"/specification", "", 200).Body.String(); got != original {
		t.Fatal("failed replacement changed composition")
	}
	lab5Request(t, h, "PUT", path+"/specification", `{"items":[{"component_id":48,"quantity":1,"for_quantity":1,"ei_id":1}]}`, 409)
	lab5Request(t, h, "PUT", path+"/specification", `{"items":[{"component_id":27,"quantity":0.123456,"for_quantity":1,"ei_id":1}]}`, 200)
	lab5Request(t, h, "POST", path+"/freeze", "", 200)
	lab5Request(t, h, "POST", path+"/freeze", "", 200)
	lab5Request(t, h, "PUT", path+"/specification", `{"items":[]}`, 409)
	lab5Request(t, h, "PATCH", path, `{"description":"blocked"}`, 409)
	lab5Request(t, h, "DELETE", path, "", 409)
	lab5Request(t, h, "PUT", path+"/parameter-values", `{"values":[]}`, 409)
	lab5Request(t, h, "DELETE", "/api/v1/product-parameter-values/1", "", 409)
	next := lab5Product(t, lab5Request(t, h, "POST", path+"/versions", `{"change_description":"Next revision"}`, 201))
	if next.PreviousVersionID == nil || *next.PreviousVersionID != mod.ID || next.BaseProductID == nil || *next.BaseProductID != 1 {
		t.Fatal(next)
	}
	nextPath := fmt.Sprintf("/api/v1/products/%d", next.ID)
	lab5Request(t, h, "PUT", nextPath+"/specification", `{"items":[]}`, 200)
	lab5Request(t, h, "POST", nextPath+"/freeze", "", 200)
	last := lab5Product(t, lab5Request(t, h, "POST", nextPath+"/versions", `{"change_description":"Third revision"}`, 201))
	var chain struct {
		Data []catalog.Product `json:"data"`
	}
	if err := json.Unmarshal(lab5Request(t, h, "GET", nextPath+"/versions", "", 200).Body.Bytes(), &chain); err != nil {
		t.Fatal(err)
	}
	if len(chain.Data) != 3 || chain.Data[0].ID != mod.ID || chain.Data[2].ID != last.ID {
		t.Fatal(chain)
	}
	lab5Request(t, h, "DELETE", fmt.Sprintf("/api/v1/products/%d", last.ID), "", 204)
}
func TestProductLab5HTTPIntegrationWrites(t *testing.T) {
	h := lab5API(t)
	p := lab5Product(t, lab5Request(t, h, "POST", "/api/v1/products", `{"name":"New draft","category_id":6,"ei_id":1}`, 201))
	path := fmt.Sprintf("/api/v1/products/%d", p.ID)
	lab5Request(t, h, "PATCH", path, `{"ei_id":null}`, 200)
	lab5Request(t, h, "POST", path+"/freeze", "", 400)
	lab5Request(t, h, "PATCH", path, `{"ei_id":999}`, 400)
	lab5Request(t, h, "PUT", path, `{"name":"Updated","category_id":6,"ei_id":1}`, 200)
	lab5Request(t, h, "POST", path+"/freeze", "", 200)
	lab5Request(t, h, "PUT", path, `{"name":"Updated","category_id":6,"ei_id":1}`, 409)
	lab5Request(t, h, "POST", "/api/v1/products/999/freeze", "", 404)
	for _, method := range []string{"POST", "PUT", "PATCH"} {
		target := path
		if method == "POST" {
			target = "/api/v1/products"
		}
		lab5Request(t, h, method, target, `{"name":"Forged","frozen_at":"2026-01-01T00:00:00Z"}`, 400)
	}
}
