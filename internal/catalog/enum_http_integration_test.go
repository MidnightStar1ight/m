package catalog_test

import (
	"encoding/json"
	"fmt"
	"testing"

	"m/internal/catalog"
	"m/internal/httpapi"
	"m/internal/httpapi/testutil"
)

func TestEnumHTTPIntegration(t *testing.T) {
	ctx, pool := enumTestDB(t)
	enums := catalog.NewEnumRepository(pool)
	values := catalog.NewEnumValueRepository(pool)
	h := httpapi.NewHandler(httpapi.Dependencies{Enums: enums, EnumValues: values, EnumValueLister: values})
	w := testutil.Request(t, h, "POST", "/api/v1/enums", `{"name":"Flavor","enum_type":"string"}`, 201)
	var e catalog.Enum
	if err := json.Unmarshal(w.Body.Bytes(), &e); err != nil {
		t.Fatal(err)
	}
	w = testutil.Request(t, h, "POST", "/api/v1/enum-values", fmt.Sprintf(`{"name":"Vanilla","enum_id":%d,"string_value":"vanilla"}`, e.ID), 201)
	var v catalog.EnumValue
	if err := json.Unmarshal(w.Body.Bytes(), &v); err != nil {
		t.Fatal(err)
	}
	testutil.Request(t, h, "GET", fmt.Sprintf("/api/v1/enums/%d/values", e.ID), "", 200)
	testutil.Request(t, h, "GET", "/api/v1/enums/99999/values", "", 404)
	testutil.Request(t, h, "POST", "/api/v1/enum-values", fmt.Sprintf(`{"name":"wrong","enum_id":%d,"int_value":1}`, e.ID), 400)
	testutil.Request(t, h, "PATCH", fmt.Sprintf("/api/v1/enums/%d", e.ID), `{"enum_type":"integer"}`, 409)
	testutil.Request(t, h, "PATCH", fmt.Sprintf("/api/v1/enum-values/%d", v.ID), `{"times_selected":99}`, 400)
	testutil.Request(t, h, "DELETE", fmt.Sprintf("/api/v1/enums/%d", e.ID), "", 409)
	testutil.Request(t, h, "DELETE", fmt.Sprintf("/api/v1/enum-values/%d", v.ID), "", 204)
	testutil.Request(t, h, "DELETE", fmt.Sprintf("/api/v1/enums/%d", e.ID), "", 204)
	if _, err := enums.Get(ctx, e.ID); err != catalog.ErrNotFound {
		t.Fatal(err)
	}
}
