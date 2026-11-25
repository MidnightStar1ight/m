package products_test

import (
	"context"
	"encoding/json"
	"errors"
	"m/internal/catalog"
	"m/internal/httpapi"
	"m/internal/httpapi/testutil"
	"testing"
)

type searchMock func(context.Context, catalog.ProductSearchInput) ([]catalog.Product, int, error)

func (f searchMock) Search(ctx context.Context, input catalog.ProductSearchInput) ([]catalog.Product, int, error) {
	return f(ctx, input)
}
func TestParameterSearch(t *testing.T) {
	for _, tc := range []struct {
		name   string
		err    error
		status int
		code   string
	}{{"success", nil, 200, ""}, {"invalid", catalog.ErrInvalid, 400, "validation_error"}, {"failure", errors.New("fail"), 500, "internal_error"}} {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			h := httpapi.NewHandler(httpapi.Dependencies{ProductSearch: searchMock(func(ctx context.Context, input catalog.ProductSearchInput) ([]catalog.Product, int, error) {
				calls++
				limit, offset, err := input.Pagination()
				if err != nil || limit != 10 || offset != 20 || len(input.Filters) != 1 || input.Filters[0].ClassID != 2 {
					t.Fatalf("input=%+v", input)
				}
				return []catalog.Product{}, 12, tc.err
			})})
			w := testutil.Request(t, h, "POST", "/api/v1/products/search", `{"filters":[{"class_parameter_id":2,"op":"eq","value":0}],"page":3,"limit":10}`, tc.status)
			if tc.code != "" {
				testutil.AssertErrorCode(t, w, tc.code)
			} else {
				testutil.AssertJSON(t, w, `{"data":[],"pagination":{"page":3,"limit":10,"total":12}}`)
			}
			if calls != 1 {
				t.Fatalf("calls=%d", calls)
			}
		})
	}
}
func TestInvalidSearch(t *testing.T) {
	for _, body := range []string{`null`, `[]`, `{} {}`, `{"unknown":1}`, `{"page":0}`, `{"include_descendants":true}`, `{"filters":[{"class_parameter_id":1,"op":"bad","value":1}]}`} {
		h := httpapi.NewHandler(httpapi.Dependencies{ProductSearch: searchMock(func(context.Context, catalog.ProductSearchInput) ([]catalog.Product, int, error) {
			t.Fatal("unexpected search")
			return nil, 0, nil
		})})
		testutil.Request(t, h, "POST", "/api/v1/products/search", body, 400)
	}
}
func TestSearchJSONRoundTrip(t *testing.T) {
	input := catalog.ProductSearchInput{Filters: []catalog.ProductParameterFilter{{ClassID: 1, Op: "eq", Value: json.RawMessage("0")}}}
	body, err := json.Marshal(input)
	if err != nil {
		t.Fatal(err)
	}
	var got catalog.ProductSearchInput
	if err = json.Unmarshal(body, &got); err != nil {
		t.Fatal(err)
	}
	if err = got.Validate(); err != nil {
		t.Fatalf("round trip rejected %s: %v", body, err)
	}
}
