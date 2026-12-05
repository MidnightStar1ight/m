package technology_test

import (
	"encoding/json"
	"fmt"
	"m/internal/catalog"
	database "m/internal/db/postgres"
	"m/internal/httpapi"
	"m/internal/technology"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func techAPI(t *testing.T) http.Handler {
	t.Helper()
	ctx, db := techTestDB(t)
	if e := database.Seed(ctx, db, "../db/fixtures"); e != nil {
		t.Fatal(e)
	}
	return httpapi.NewHandler(httpapi.Dependencies{Routes: technology.NewRouteRepository(db), GRC: technology.NewGRCRepository(db), OperationCategories: technology.NewOperationCategoryRepository(db), ProfessionCategories: technology.NewProfessionCategoryRepository(db), GRCCategories: technology.NewGRCCategoryRepository(db), Specifications: catalog.NewSpecificationRepository(db)})
}
func req(t *testing.T, h http.Handler, method, path, body string, status int) *httptest.ResponseRecorder {
	t.Helper()
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(method, "/api/v1"+path, strings.NewReader(body)))
	if w.Code != status {
		t.Fatalf("%s %s: %d want %d: %s", method, path, w.Code, status, w.Body.String())
	}
	return w
}
func decode[T any](t *testing.T, w *httptest.ResponseRecorder) T {
	t.Helper()
	var v T
	if e := json.Unmarshal(w.Body.Bytes(), &v); e != nil {
		t.Fatal(e)
	}
	return v
}

func TestTechnologyIntegrationCalculations(t *testing.T) {
	h := techAPI(t)
	direct := decode[struct {
		Data []technology.Operation `json:"data"`
	}](t, req(t, h, "GET", "/products/1/route", "", 200))
	if len(direct.Data) != 2 || len(direct.Data[0].Inputs) != 3 || direct.Data[1].Num != 20 {
		t.Fatal(direct)
	}
	tm := direct.Data[0].TMID
	req(t, h, "GET", fmt.Sprintf("/tm/%d", tm), "", 200)
	expanded := decode[struct {
		Data []technology.Expanded `json:"data"`
	}](t, req(t, h, "GET", "/products/1/route/expanded", "", 200))
	filler := 0
	for _, p := range expanded.Data {
		if p.ProductID == 38 {
			filler++
		}
		if len(p.Path) != p.Depth+1 {
			t.Fatal(p)
		}
	}
	if filler != 3 {
		t.Fatal(expanded)
	}
	for _, path := range []string{"/products/1/route/requirements?quantity=100", fmt.Sprintf("/tm/%d/requirements?quantity=100", tm)} {
		v := decode[technology.Materials](t, req(t, h, "GET", path, "", 200))
		if len(v.Data) != 3 || v.UnitID != 1 {
			t.Fatal(v)
		}
		found := false
		for _, m := range v.Data {
			if m.ProductID == 38 {
				found = true
				if n, _ := m.Quantity.Float64(); n != 24 {
					t.Fatal(v)
				}
			}
		}
		if !found {
			t.Fatal(v)
		}
	}
	labor := decode[technology.LaborResult](t, req(t, h, "GET", "/products/1/route/labor?quantity=100", "", 200))
	if len(labor.Data) != 2 || labor.TimeUnit != "person_minute" {
		t.Fatal(labor)
	}
	for _, v := range labor.Data {
		n, _ := v.Time.Float64()
		if v.ProfessionID == 1 && n != 31.95 || v.ProfessionID == 5 && n != 2.2 {
			t.Fatal(v)
		}
	}
	for _, path := range []string{"/products/99999/route", "/products/99999/route/expanded", "/products/99999/route/requirements?quantity=1", "/products/99999/route/labor?quantity=1", "/tm/99999", "/tm/99999/requirements?quantity=1"} {
		req(t, h, "GET", path, "", 404)
	}
}

const routeBody = `{"operations":[{"num":10,"operation_category_id":2,"profession_category_id":1,"grc_id":1,"qualification_id":16,"is_purchase":false,"setup_time":10,"run_time":0.01,"inputs":[{"input_product_id":27,"input_num":10,"quantity":80,"for_quantity":100},{"input_product_id":38,"input_num":10,"quantity":20,"for_quantity":100}]}]}`

func TestTechnologyIntegrationReplace(t *testing.T) {
	h := techAPI(t)
	path := "/products/48/route"
	req(t, h, "PUT", "/products/1/route", routeBody, 409)
	req(t, h, "PUT", "/products/99999/route", routeBody, 404)
	before := req(t, h, "GET", path, "", 200).Body.String()
	for _, bad := range []string{strings.Replace(routeBody, `"input_product_id":38`, `"input_product_id":99999`, 1), strings.Replace(routeBody, `"qualification_id":16`, `"qualification_id":1`, 1), strings.Replace(routeBody, `"input_product_id":38`, `"input_product_id":48`, 1)} {
		status := 400
		if strings.Contains(bad, `"qualification_id":1,`) || strings.Contains(bad, `"input_product_id":48`) {
			status = 409
		}
		req(t, h, "PUT", path, bad, status)
		if got := req(t, h, "GET", path, "", 200).Body.String(); got != before {
			t.Fatal("failed replacement changed route")
		}
	}
	req(t, h, "PUT", path, routeBody, 200)
	v := decode[technology.Materials](t, req(t, h, "GET", path+"/requirements?quantity=100", "", 200))
	if len(v.Data) != 2 {
		t.Fatal(v)
	}
	// Incomplete drafts can be saved/read, but calculations and freeze must fail.
	incomplete := strings.Replace(routeBody, `"input_product_id":27,"input_num":10,"quantity":80,"for_quantity":100},{"input_product_id":38,"input_num":10,"quantity":20,"for_quantity":100`, `"input_product_id":27,"input_num":10,"quantity":80,"for_quantity":100`, 1)
	var body technology.RouteInput
	json.Unmarshal([]byte(incomplete), &body)
	body.Operations[0].Inputs = []technology.Input{}
	raw, _ := json.Marshal(body)
	req(t, h, "PUT", path, string(raw), 200)
	req(t, h, "GET", path, "", 200)
	req(t, h, "GET", path+"/expanded", "", 409)
	req(t, h, "POST", "/products/48/freeze", "", 409)
	req(t, h, "PUT", path, `{"operations":[]}`, 200)
	req(t, h, "GET", path+"/requirements?quantity=1", "", 409)
	req(t, h, "PUT", path, routeBody, 200)
	req(t, h, "POST", "/products/48/freeze", "", 200)
	req(t, h, "PUT", path, routeBody, 409)
	copy := decode[catalog.Product](t, req(t, h, "POST", "/products/48/versions", `{"change_description":"New route version"}`, 201))
	req(t, h, "GET", fmt.Sprintf("/products/%d/route/requirements?quantity=100", copy.ID), "", 200)
}
