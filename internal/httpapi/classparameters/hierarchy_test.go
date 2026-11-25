package classparameters_test

import (
	"context"
	"errors"
	"m/internal/catalog"
	"m/internal/httpapi/testutil"
	"testing"
)

func TestHierarchy(t *testing.T) {
	for _, path := range []string{"tree", "7/ancestors", "7/descendants"} {
		for _, failure := range []bool{false, true} {
			t.Run(path+"/"+map[bool]string{false: "success", true: "failure"}[failure], func(t *testing.T) {
				h, m := testHandler(t)
				calls := 0
				var err error
				if failure {
					err = errors.New("failed")
				}
				query := func(ctx context.Context, id int32) ([]catalog.ClassParameter, error) {
					calls++
					if id != 7 {
						t.Fatalf("id=%d", id)
					}
					return []catalog.ClassParameter{}, err
				}
				switch path {
				case "tree":
					m.TreeFunc = func(context.Context) ([]*catalog.ClassParameterNode, error) {
						calls++
						return []*catalog.ClassParameterNode{}, err
					}
				case "7/ancestors":
					m.AncestorsFunc = query
				case "7/descendants":
					m.DescendantsFunc = query
				}
				status := 200
				if failure {
					status = 500
				}
				w := testutil.Request(t, h, "GET", "/api/v1/class-parameters/"+path, "", status)
				if failure {
					testutil.AssertErrorCode(t, w, "internal_error")
				} else {
					testutil.AssertJSON(t, w, "[]")
				}
				if calls != 1 {
					t.Fatalf("calls=%d", calls)
				}
			})
		}
	}
	for _, path := range []string{"0/ancestors", "0/descendants"} {
		h, _ := testHandler(t)
		testutil.Request(t, h, "GET", "/api/v1/class-parameters/"+path, "", 400)
	}
}
