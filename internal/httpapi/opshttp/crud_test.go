package opshttp_test

import (
	"context"
	"errors"
	"m/internal/httpapi/opshttp"
	"m/internal/httpapi/testutil"
	"m/internal/operations"
	"net/http"
	"reflect"
	"testing"
)

type crudMock struct {
	calls []string
	input operations.SHDInput
	patch operations.SHDPatch
	err   error
}

func (m *crudMock) Get(_ context.Context, id int32) (operations.SHD, error) {
	m.calls = append(m.calls, "get")
	return operations.SHD{ID: id, SHDInput: m.input}, m.err
}
func (m *crudMock) Create(_ context.Context, v operations.SHDInput) (operations.SHD, error) {
	m.calls = append(m.calls, "create")
	m.input = v
	return operations.SHD{ID: 7, SHDInput: v}, m.err
}
func (m *crudMock) Update(_ context.Context, id int32, v operations.SHDInput) (operations.SHD, error) {
	m.calls = append(m.calls, "put")
	m.input = v
	return operations.SHD{ID: id, SHDInput: v}, m.err
}
func (m *crudMock) Patch(_ context.Context, id int32, v operations.SHDPatch) (operations.SHD, error) {
	m.calls = append(m.calls, "patch")
	m.patch = v
	return operations.SHD{ID: id, SHDInput: m.input}, m.err
}
func (m *crudMock) Delete(_ context.Context, id int32) error {
	m.calls = append(m.calls, "delete")
	return m.err
}
func TestCRUDDispatchAndErrors(t *testing.T) {
	m := &crudMock{input: operations.SHDInput{Name: "Actor", CategoryID: 2}}
	h := opshttp.CRUD[operations.SHD, operations.SHDInput, operations.SHDPatch]{Store: m, Resource: "shd"}
	mux := http.NewServeMux()
	h.Register(mux, "/api/v1/shd")
	testutil.Request(t, mux, "POST", "/api/v1/shd", `{"name":"Actor","category_id":2}`, 201)
	w := testutil.Request(t, mux, "GET", "/api/v1/shd/7", "", 200)
	testutil.AssertJSON(t, w, `{"id":7,"name":"Actor","category_id":2}`)
	testutil.Request(t, mux, "PUT", "/api/v1/shd/7", `{"name":"Changed","category_id":3}`, 200)
	testutil.Request(t, mux, "PATCH", "/api/v1/shd/7", `{"name":"Patch"}`, 200)
	if !m.patch.Name.Present || m.patch.Name.Value == nil || *m.patch.Name.Value != "Patch" || m.patch.CategoryID.Present {
		t.Fatal(m.patch)
	}
	if m.input.CategoryID != 3 {
		t.Fatal(m.input)
	}
	w = testutil.Request(t, mux, "DELETE", "/api/v1/shd/7", "", 204)
	if w.Body.Len() != 0 {
		t.Fatal("DELETE returned body")
	}
	if !reflect.DeepEqual(m.calls, []string{"create", "get", "put", "patch", "delete"}) {
		t.Fatal(m.calls)
	}
	for _, tc := range []struct {
		err    error
		status int
		code   string
	}{
		{operations.ErrNotFound, 404, "shd_not_found"}, {operations.ErrInvalid, 400, "validation_error"}, {operations.ErrConflict, 409, "shd_conflict"}, {errors.New("private SQL detail"), 500, "internal_error"},
	} {
		m.err = tc.err
		w := testutil.Request(t, mux, "GET", "/api/v1/shd/7", "", tc.status)
		testutil.AssertErrorCode(t, w, tc.code)
		if tc.status == 500 {
			testutil.AssertJSON(t, w, `{"error":{"code":"internal_error","message":"internal server error"}}`)
		}
	}
}
