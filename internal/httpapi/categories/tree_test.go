package categories_test

import (
	"context"
	"errors"
	"testing"

	"m/internal/catalog"
	"m/internal/httpapi/testutil"
)

func TestCategoryQueries(t *testing.T) {
	for _, route := range []string{"/api/v1/categories", "/api/v1/categories/tree", "/api/v1/catalog/tree", "/api/v1/categories/7/ancestors", "/api/v1/categories/7/descendants"} {
		for _, failure := range []bool{false, true} {
			name := route
			if failure {
				name += "/failure"
			}
			t.Run(name, func(t *testing.T) {
				h, c, _ := testHandler(t)
				calls := 0
				var repoErr error
				if failure {
					repoErr = errors.New("query failed")
				}
				result := []catalog.Category{{ID: 7, Name: "category"}}
				expected := `[{"id":7,"name":"category"}]`
				switch route {
				case "/api/v1/categories":
					c.ListFunc = func(context.Context) ([]catalog.Category, error) { calls++; return result, repoErr }
				case "/api/v1/categories/tree", "/api/v1/catalog/tree":
					c.TreeFunc = func(ctx context.Context, products bool) ([]*catalog.CategoryNode, error) {
						calls++
						if products != (route == "/api/v1/catalog/tree") {
							t.Fatalf("include products = %v", products)
						}
						return []*catalog.CategoryNode{{Category: result[0], Depth: 1}}, repoErr
					}
					expected = `[{"id":7,"name":"category","depth":1}]`
				default:
					query := func(ctx context.Context, id int32) ([]catalog.Category, error) {
						calls++
						if id != 7 {
							t.Fatalf("id = %d", id)
						}
						return result, repoErr
					}
					if route == "/api/v1/categories/7/ancestors" {
						c.AncestorsFunc = query
					} else {
						c.DescendantsFunc = query
					}
				}
				status := 200
				if failure {
					status = 500
				}
				w := testutil.Request(t, h, "GET", route, "", status)
				if failure {
					testutil.AssertErrorCode(t, w, "internal_error")
				} else {
					testutil.AssertJSON(t, w, expected)
				}
				if calls != 1 {
					t.Fatalf("query calls = %d", calls)
				}
			})
		}
	}
}
