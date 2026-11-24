package categories_test

import (
	"context"
	"errors"
	"testing"

	"m/internal/catalog"
	"m/internal/httpapi/testutil"
)

func TestCategoryProducts(t *testing.T) {
	for _, tc := range []struct {
		target        string
		category      bool
		descendants   bool
		search        string
		limit, offset int
	}{
		{"/api/v1/categories/7/products?limit=10&page=3", true, true, "", 10, 20},
	} {
		for _, failure := range []bool{false, true} {
			name := tc.target
			if failure {
				name += "/failure"
			}
			t.Run(name, func(t *testing.T) {
				h, _, p := testHandler(t)
				calls := 0
				p.ListFunc = func(ctx context.Context, id *int32, descendants bool, search string, limit, offset int) ([]catalog.Product, int, error) {
					calls++
					if (id != nil) != tc.category || (id != nil && *id != 7) || descendants != tc.descendants || search != tc.search || limit != tc.limit || offset != tc.offset {
						t.Fatalf("wrong List arguments: %v, %v, %q, %d, %d", id, descendants, search, limit, offset)
					}
					if failure {
						return nil, 0, errors.New("list failed")
					}
					return []catalog.Product{{ID: 7, Name: "milk"}}, 23, nil
				}
				status := 200
				if failure {
					status = 500
				}
				w := testutil.Request(t, h, "GET", tc.target, "", status)
				if failure {
					testutil.AssertErrorCode(t, w, "internal_error")
				} else {
					var expected string
					if tc.offset == 0 {
						expected = `{"data":[{"id":7,"name":"milk"}],"pagination":{"page":1,"limit":20,"total":23}}`
					} else {
						expected = `{"data":[{"id":7,"name":"milk"}],"pagination":{"page":3,"limit":10,"total":23}}`
					}
					testutil.AssertJSON(t, w, expected)
				}
				if calls != 1 {
					t.Fatalf("List calls = %d", calls)
				}
			})
		}
	}
}
