package technology_test

import (
	"fmt"
	"m/internal/technology"
	"testing"
)

func TestTechnologyIntegrationCategories(t *testing.T) {
	h := techAPI(t)
	for _, base := range []string{"/operation-categories", "/profession-categories", "/grc-categories"} {
		req(t, h, "GET", base, "", 200)
		req(t, h, "GET", base+"/tree", "", 200)
		root := decode[technology.Category](t, req(t, h, "POST", base, `{"name":"Test","short_name":"T"}`, 201))
		path := fmt.Sprintf("%s/%d", base, root.ID)
		child := decode[technology.Category](t, req(t, h, "POST", base, fmt.Sprintf(`{"name":"Child","parent_id":%d}`, root.ID), 201))
		req(t, h, "GET", path, "", 200)
		req(t, h, "GET", path+"/descendants", "", 200)
		req(t, h, "GET", fmt.Sprintf("%s/%d/ancestors", base, child.ID), "", 200)
		req(t, h, "PATCH", path, fmt.Sprintf(`{"parent_id":%d}`, child.ID), 409)
		req(t, h, "DELETE", path, "", 409)
		v := decode[technology.Category](t, req(t, h, "PATCH", path, `{"short_name":null}`, 200))
		if v.ShortName != nil || v.Name != "Test" {
			t.Fatal(v)
		}
		req(t, h, "PUT", path, `{"name":"Renamed","short_name":"R"}`, 200)
		req(t, h, "DELETE", fmt.Sprintf("%s/%d", base, child.ID), "", 204)
		req(t, h, "DELETE", path, "", 204)
		req(t, h, "GET", path, "", 404)
		req(t, h, "POST", base, `{"name":"bad","parent_id":99999}`, 400)
		req(t, h, "PATCH", base+"/1", `{"name":null}`, 400)
		req(t, h, "DELETE", base+"/1", "", 409)
	}
}
func TestTechnologyIntegrationGRC(t *testing.T) {
	h := techAPI(t)
	p := decode[technology.Page[technology.GRC]](t, req(t, h, "GET", "/grc?shd_id=6&limit=1&page=2", "", 200))
	if p.Pagination.Total != 2 || len(p.Data) != 1 || p.Data[0].ID != 2 {
		t.Fatal(p)
	}
	req(t, h, "GET", "/grc-categories/1/grc", "", 200)
	req(t, h, "GET", "/shd/6/grc", "", 200)
	req(t, h, "GET", "/grc-categories/99999/grc", "", 404)
	req(t, h, "GET", "/shd/99999/grc", "", 404)
	req(t, h, "GET", "/shd/6/grc?shd_id=6", "", 400)
	req(t, h, "GET", "/grc?limit=101", "", 400)
	g := decode[technology.GRC](t, req(t, h, "POST", "/grc", `{"category_id":1,"shd_id":6}`, 201))
	path := fmt.Sprintf("/grc/%d", g.ID)
	v := decode[technology.GRC](t, req(t, h, "PATCH", path, `{"shd_id":7}`, 200))
	if v.CategoryID != 1 || v.SHDID != 7 {
		t.Fatal(v)
	}
	req(t, h, "PUT", path, `{"category_id":2,"shd_id":6}`, 200)
	req(t, h, "GET", path, "", 200)
	req(t, h, "DELETE", path, "", 204)
	req(t, h, "GET", path, "", 404)
	req(t, h, "DELETE", "/grc/1", "", 409)
	req(t, h, "POST", "/grc", `{"category_id":99999,"shd_id":6}`, 400)
}
