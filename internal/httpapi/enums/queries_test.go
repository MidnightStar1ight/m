package enums_test

import (
	"context"
	"encoding/json"
	"errors"
	"m/internal/catalog"
	"m/internal/httpapi/testutil"
	"testing"
)

func TestQueries(t *testing.T) {
	for _, route := range []string{"/api/v1/enums", "/api/v1/enums/tree", "/api/v1/enums/7/ancestors", "/api/v1/enums/7/descendants"} {
		for _, failure := range []bool{false, true} {
			name := route
			if failure {
				name += "/failure"
			}
			t.Run(name, func(t *testing.T) {
				h, m := testHandler(t)
				calls := 0
				var err error
				if failure {
					err = errors.New("query failed")
				}
				items := []catalog.Enum{{ID: 7, EnumInput: catalog.EnumInput{Name: "Flavor", EnumType: "string"}}}
				var want any = items
				switch route {
				case "/api/v1/enums":
					m.ListFunc = func(context.Context) ([]catalog.Enum, error) { calls++; return items, err }
				case "/api/v1/enums/tree":
					nodes := []*catalog.EnumNode{{Enum: items[0], Children: []*catalog.EnumNode{}, Depth: 1}}
					want = nodes
					m.TreeFunc = func(context.Context) ([]*catalog.EnumNode, error) { calls++; return nodes, err }
				default:
					f := func(ctx context.Context, id int32) ([]catalog.Enum, error) {
						calls++
						if id != 7 {
							t.Fatalf("id=%d", id)
						}
						return items, err
					}
					if route == "/api/v1/enums/7/ancestors" {
						m.AncestorsFunc = f
					} else {
						m.DescendantsFunc = f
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
					b, _ := json.Marshal(want)
					testutil.AssertJSON(t, w, string(b))
				}
				if calls != 1 {
					t.Fatalf("calls=%d", calls)
				}
			})
		}
	}
}
