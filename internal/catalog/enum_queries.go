package catalog

import (
	"context"
	"fmt"
)

func (r *EnumRepository) List(ctx context.Context) ([]Enum, error) {
	rows, err := r.db.Query(ctx, "SELECT "+enumColumns+" FROM enum_categories ORDER BY sort_order NULLS LAST,category_id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := make([]Enum, 0)
	for rows.Next() {
		v, err := scanEnum(rows)
		if err != nil {
			return nil, err
		}
		result = append(result, v)
	}
	return result, rows.Err()
}

func (r *EnumRepository) Tree(ctx context.Context) ([]*EnumNode, error) {
	items, err := r.List(ctx)
	if err != nil {
		return nil, err
	}
	nodes := make(map[int32]*EnumNode, len(items))
	parents := make(map[int32]*EnumNode, len(items))
	for _, item := range items {
		nodes[item.ID] = &EnumNode{Enum: item, Children: make([]*EnumNode, 0)}
	}
	roots := make([]*EnumNode, 0)
	for _, item := range items {
		n := nodes[item.ID]
		if item.ParentID != nil && nodes[*item.ParentID] != nil {
			p := nodes[*item.ParentID]
			parents[item.ID] = p
			p.Children = append(p.Children, n)
		} else {
			roots = append(roots, n)
		}
	}
	// Detect legacy cycles before exposing an object graph to the JSON encoder.
	state := make(map[int32]uint8, len(items))
	var depth func(*EnumNode) error
	depth = func(n *EnumNode) error {
		if state[n.ID] == 1 {
			return fmt.Errorf("%w: cyclic enum hierarchy", ErrConflict)
		}
		if state[n.ID] == 2 {
			return nil
		}
		state[n.ID] = 1
		n.Depth = 1
		if p := parents[n.ID]; p != nil {
			if err := depth(p); err != nil {
				return err
			}
			n.Depth = p.Depth + 1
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

func (r *EnumRepository) Descendants(ctx context.Context, id int32) ([]Enum, error) {
	return r.hierarchy(ctx, id, false)
}
func (r *EnumRepository) Ancestors(ctx context.Context, id int32) ([]Enum, error) {
	return r.hierarchy(ctx, id, true)
}

func (r *EnumRepository) hierarchy(ctx context.Context, id int32, ancestors bool) ([]Enum, error) {
	if _, err := r.Get(ctx, id); err != nil {
		return nil, err
	}
	join := "e.parent_id=t.category_id"
	if ancestors {
		join = "e.category_id=t.parent_id"
	}
	rows, err := r.db.Query(ctx, `WITH RECURSIVE tree AS (
SELECT e.*,0 AS depth,ARRAY[e.category_id] AS path FROM enum_categories e WHERE category_id=$1
UNION ALL
SELECT e.*,t.depth+1,t.path||e.category_id FROM enum_categories e JOIN tree t ON `+join+`
WHERE NOT e.category_id=ANY(t.path)
) SELECT `+enumColumns+` FROM tree WHERE depth>0 ORDER BY depth,sort_order NULLS LAST,category_id`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := make([]Enum, 0)
	for rows.Next() {
		v, err := scanEnum(rows)
		if err != nil {
			return nil, err
		}
		result = append(result, v)
	}
	return result, rows.Err()
}
