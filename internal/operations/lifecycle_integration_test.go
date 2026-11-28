package operations_test

import (
	"fmt"
	"m/internal/httpapi/testutil"
	"m/internal/operations"
	"testing"
)

func TestHOIntegrationLifecycle(t *testing.T) {
	_, _, h := integrationDB(t)
	cat := request[operations.Category](t, h, "POST", "/api/v1/ho-categories", `{"name":"Возврат"}`, 201)
	cp := idPath("ho-categories", cat.ID)
	role := request[operations.Role](t, h, "POST", "/api/v1/ho-class-roles", fmt.Sprintf(`{"name":"Получатель","category_id":%d}`, cat.ID), 201)
	rp := idPath("ho-class-roles", role.ID)
	op := request[operations.HO](t, h, "POST", "/api/v1/ho", fmt.Sprintf(`{"category_id":%d,"name":"Возврат","operation_date":"2026-11-28T12:00:00+03:00"}`, cat.ID), 201)
	hp := idPath("ho", op.ID)
	ap := fmt.Sprintf("%s/roles/%d", hp, role.ID)
	roles := request[[]operations.Assignment](t, h, "GET", hp+"/roles", "", 200)
	if len(roles) != 1 || roles[0].SHDID != nil || roles[0].RoleID != role.ID {
		t.Fatalf("assignments: %+v", roles)
	}
	// A category with existing operations cannot change its role set.
	testutil.Request(t, h, "POST", "/api/v1/ho-class-roles", fmt.Sprintf(`{"name":"Лишняя","category_id":%d}`, cat.ID), 409)
	testutil.Request(t, h, "DELETE", rp, "", 409)
	testutil.Request(t, h, "PATCH", rp, `{"category_id":1}`, 409)
	testutil.Request(t, h, "PATCH", hp, `{"category_id":1}`, 409)
	testutil.Request(t, h, "DELETE", cp, "", 409)
	testutil.Request(t, h, "POST", "/api/v1/ho", `{"category_id":99999,"name":"Ошибка","operation_date":"2026-01-01T00:00:00Z"}`, 400)
	testutil.Request(t, h, "PUT", ap, `{"shd_id":99999}`, 400)
	testutil.Request(t, h, "PUT", hp+"/roles/99999", `{"shd_id":2}`, 404)
	testutil.Request(t, h, "PUT", "/api/v1/ho/99999/roles/1", `{"shd_id":2}`, 404)
	actor := request[operations.Assignment](t, h, "PUT", ap, `{"shd_id":2}`, 200)
	if actor.SHDID == nil || *actor.SHDID != 2 || actor.SHDName == nil {
		t.Fatalf("actor: %+v", actor)
	}
	testutil.Request(t, h, "DELETE", "/api/v1/shd/2", "", 409)
	renamed := request[operations.Role](t, h, "PUT", rp, fmt.Sprintf(`{"name":"Новый получатель","category_id":%d}`, cat.ID), 200)
	if renamed.Name != "Новый получатель" {
		t.Fatal(renamed)
	}
	actor = request[operations.Assignment](t, h, "GET", ap, "", 200)
	if actor.RoleName != renamed.Name {
		t.Fatal(actor)
	}
	actor = request[operations.Assignment](t, h, "PUT", ap, `{"shd_id":null}`, 200)
	if actor.SHDID != nil || actor.SHDName != nil {
		t.Fatal(actor)
	}
	// PUT replaces writable fields; PATCH leaves omitted fields intact.
	op = request[operations.HO](t, h, "PUT", hp, fmt.Sprintf(`{"name":"Исправлено","category_id":%d,"operation_date":"2026-12-01T00:00:00Z"}`, cat.ID), 200)
	op = request[operations.HO](t, h, "PATCH", hp, `{"name":"Окончательно"}`, 200)
	if op.CategoryID != cat.ID || op.OperationDate.Day() != 1 || op.Name != "Окончательно" {
		t.Fatal(op)
	}
	testutil.Request(t, h, "DELETE", hp, "", 204)
	testutil.Request(t, h, "GET", ap, "", 404)
	testutil.Request(t, h, "GET", hp+"/roles", "", 404)
	testutil.Request(t, h, "DELETE", rp, "", 204)
	testutil.Request(t, h, "DELETE", cp, "", 204)
}
func TestCategoryIntegrationHierarchyAndSHD(t *testing.T) {
	_, _, h := integrationDB(t)
	for _, base := range []string{"ho-categories", "shd-categories"} {
		t.Run(base, func(t *testing.T) {
			root := request[operations.Category](t, h, "POST", "/api/v1/"+base, `{"name":"Root"}`, 201)
			child := request[operations.Category](t, h, "POST", "/api/v1/"+base, fmt.Sprintf(`{"name":"Child","parent_id":%d}`, root.ID), 201)
			rp, cp := idPath(base, root.ID), idPath(base, child.ID)
			ancestors := request[[]operations.Category](t, h, "GET", cp+"/ancestors", "", 200)
			descendants := request[[]operations.Category](t, h, "GET", rp+"/descendants", "", 200)
			if len(ancestors) != 1 || ancestors[0].ID != root.ID || len(descendants) != 1 || descendants[0].ID != child.ID {
				t.Fatal("incorrect hierarchy")
			}
			nodes := request[[]*operations.CategoryNode](t, h, "GET", "/api/v1/"+base+"/tree", "", 200)
			found := false
			for _, n := range nodes {
				if n.ID == root.ID {
					found = len(n.Children) == 1 && n.Children[0].ID == child.ID && n.Children[0].Depth == 2
				}
			}
			if !found {
				t.Fatal("tree missing child")
			}
			testutil.Request(t, h, "PATCH", rp, fmt.Sprintf(`{"parent_id":%d}`, child.ID), 409)
			testutil.Request(t, h, "DELETE", rp, "", 409)
			testutil.Request(t, h, "GET", "/api/v1/"+base+"/99999/ancestors", "", 404)
			testutil.Request(t, h, "PUT", cp, `{"name":"Detached","parent_id":null}`, 200)
			testutil.Request(t, h, "PATCH", cp, fmt.Sprintf(`{"parent_id":%d}`, root.ID), 200)
			testutil.Request(t, h, "PATCH", cp, `{"parent_id":null}`, 200)
			testutil.Request(t, h, "DELETE", cp, "", 204)
			testutil.Request(t, h, "DELETE", rp, "", 204)
		})
	}
	actor := request[operations.SHD](t, h, "POST", "/api/v1/shd", `{"name":"Новый СХД","category_id":1}`, 201)
	path := idPath("shd", actor.ID)
	actor = request[operations.SHD](t, h, "PUT", path, `{"name":"Поставщик","category_id":2}`, 200)
	actor = request[operations.SHD](t, h, "PATCH", path, `{"name":"Изменён"}`, 200)
	if actor.CategoryID != 2 || actor.Name != "Изменён" {
		t.Fatal(actor)
	}
	testutil.Request(t, h, "DELETE", path, "", 204)
	testutil.Request(t, h, "GET", path, "", 404)
}
