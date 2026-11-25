package catalog

import (
	"context"
	"fmt"
)

func (r *ClassParameterRepository) List(ctx context.Context, f ClassParameterFilter) ([]ClassParameter, int, error) {
	return parameterPage(ctx, r.db, "class_parameter", classparametersColumns, "($1::int IS NULL OR product_category_id=$1) AND ($2::int IS NULL OR parameter_id=$2) AND ($3::boolean IS NULL OR is_required=$3)", "sort_order NULLS LAST,class_id", f.Limit, f.Offset, scanClassParameter, f.CategoryID, f.ParameterID, f.Required)
}
func (r *ClassParameterRepository) ListForCategory(ctx context.Context, id int32, f ClassParameterFilter) ([]ClassParameter, int, error) {
	var exists bool
	if err := r.db.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM product_categories WHERE category_id=$1)", id).Scan(&exists); err != nil {
		return nil, 0, err
	}
	if !exists {
		return nil, 0, ErrNotFound
	}
	f.CategoryID = &id
	return r.List(ctx, f)
}
func (r *ClassParameterRepository) Tree(ctx context.Context) ([]*ClassParameterNode, error) {
	items, err := parameterRows(ctx, r.db, "SELECT "+classparametersColumns+" FROM class_parameter ORDER BY sort_order NULLS LAST,class_id", scanClassParameter)
	if err != nil {
		return nil, err
	}
	nodes := make(map[int32]*ClassParameterNode, len(items))
	for _, v := range items {
		nodes[v.ID] = &ClassParameterNode{ClassParameter: v, Children: make([]*ClassParameterNode, 0)}
	}
	roots := make([]*ClassParameterNode, 0)
	for _, v := range items {
		n := nodes[v.ID]
		if v.ParentID != nil && nodes[*v.ParentID] != nil {
			p := nodes[*v.ParentID]
			p.Children = append(p.Children, n)
		} else {
			roots = append(roots, n)
		}
	}
	state := map[int32]uint8{}
	var depth func(*ClassParameterNode) error
	depth = func(n *ClassParameterNode) error {
		if state[n.ID] == 1 {
			return fmt.Errorf("%w: cyclic hierarchy", ErrConflict)
		}
		if state[n.ID] == 2 {
			return nil
		}
		state[n.ID] = 1
		n.Depth = 1
		if n.ParentID != nil {
			if p := nodes[*n.ParentID]; p != nil {
				if err := depth(p); err != nil {
					return err
				}
				n.Depth = p.Depth + 1
			}
		}
		state[n.ID] = 2
		return nil
	}
	for _, n := range nodes {
		if err := depth(n); err != nil {
			return nil, err
		}
	}
	return roots, nil
}
func (r *ClassParameterRepository) Ancestors(ctx context.Context, id int32) ([]ClassParameter, error) {
	return r.hierarchy(ctx, id, true)
}
func (r *ClassParameterRepository) Descendants(ctx context.Context, id int32) ([]ClassParameter, error) {
	return r.hierarchy(ctx, id, false)
}
func (r *ClassParameterRepository) hierarchy(ctx context.Context, id int32, ancestors bool) ([]ClassParameter, error) {
	if _, err := r.Get(ctx, id); err != nil {
		return nil, err
	}
	join := "e.parent_id=t.class_id"
	if ancestors {
		join = "e.class_id=t.parent_id"
	}
	return parameterRows(ctx, r.db, "WITH RECURSIVE tree AS (SELECT e.*,0 AS depth,ARRAY[e.class_id] AS path FROM class_parameter e WHERE class_id=$1 UNION ALL SELECT e.*,t.depth+1,t.path||e.class_id FROM class_parameter e JOIN tree t ON "+join+" WHERE NOT e.class_id=ANY(t.path)) SELECT "+classparametersColumns+" FROM tree WHERE depth>0 ORDER BY depth,sort_order NULLS LAST,class_id", scanClassParameter, id)
}
