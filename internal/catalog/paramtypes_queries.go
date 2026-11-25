package catalog

import (
	"context"
	"fmt"
)

func (r *ParamTypeRepository) List(ctx context.Context) ([]ParamType, error) {
	return parameterRows(ctx, r.db, "SELECT "+paramtypesColumns+" FROM parameter_type ORDER BY sort_order NULLS LAST,parameter_id", scanParamType)
}
func (r *ParamTypeRepository) Tree(ctx context.Context) ([]*ParamTypeNode, error) {
	items, err := parameterRows(ctx, r.db, "SELECT "+paramtypesColumns+" FROM parameter_type ORDER BY sort_order NULLS LAST,parameter_id", scanParamType)
	if err != nil {
		return nil, err
	}
	nodes := make(map[int32]*ParamTypeNode, len(items))
	for _, v := range items {
		nodes[v.ID] = &ParamTypeNode{ParamType: v, Children: make([]*ParamTypeNode, 0)}
	}
	roots := make([]*ParamTypeNode, 0)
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
	var depth func(*ParamTypeNode) error
	depth = func(n *ParamTypeNode) error {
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
func (r *ParamTypeRepository) Ancestors(ctx context.Context, id int32) ([]ParamType, error) {
	return r.hierarchy(ctx, id, true)
}
func (r *ParamTypeRepository) Descendants(ctx context.Context, id int32) ([]ParamType, error) {
	return r.hierarchy(ctx, id, false)
}
func (r *ParamTypeRepository) hierarchy(ctx context.Context, id int32, ancestors bool) ([]ParamType, error) {
	if _, err := r.Get(ctx, id); err != nil {
		return nil, err
	}
	join := "e.parent_id=t.parameter_id"
	if ancestors {
		join = "e.parameter_id=t.parent_id"
	}
	return parameterRows(ctx, r.db, "WITH RECURSIVE tree AS (SELECT e.*,0 AS depth,ARRAY[e.parameter_id] AS path FROM parameter_type e WHERE parameter_id=$1 UNION ALL SELECT e.*,t.depth+1,t.path||e.parameter_id FROM parameter_type e JOIN tree t ON "+join+" WHERE NOT e.parameter_id=ANY(t.path)) SELECT "+paramtypesColumns+" FROM tree WHERE depth>0 ORDER BY depth,sort_order NULLS LAST,parameter_id", scanParamType, id)
}
