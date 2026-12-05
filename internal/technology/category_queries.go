package technology

import "context"

func (r *CategoryRepository) List(ctx context.Context) ([]Category, error) {
	return readList[Category](ctx, r.db, "SELECT category_id AS id,name,short_name,parent_id FROM "+r.table+" ORDER BY category_id")
}
func (r *CategoryRepository) Tree(ctx context.Context) ([]*CategoryNode, error) {
	items, err := r.List(ctx)
	if err != nil {
		return nil, err
	}
	nodes := make(map[int32]*CategoryNode, len(items))
	for _, v := range items {
		nodes[v.ID] = &CategoryNode{Category: v, Children: []*CategoryNode{}}
	}
	roots := make([]*CategoryNode, 0)
	state := make(map[int32]uint8, len(items))
	var depth func(*CategoryNode) error
	depth = func(n *CategoryNode) error {
		if state[n.ID] == 1 {
			return ErrConflict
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
	for _, v := range items {
		n := nodes[v.ID]
		if err := depth(n); err != nil {
			return nil, err
		}
		if v.ParentID != nil && nodes[*v.ParentID] != nil {
			p := nodes[*v.ParentID]
			p.Children = append(p.Children, n)
		} else {
			roots = append(roots, n)
		}
	}
	return roots, nil
}
func (r *CategoryRepository) Ancestors(ctx context.Context, id int32) ([]Category, error) {
	return r.hierarchy(ctx, id, true)
}
func (r *CategoryRepository) Descendants(ctx context.Context, id int32) ([]Category, error) {
	return r.hierarchy(ctx, id, false)
}
func (r *CategoryRepository) hierarchy(ctx context.Context, id int32, ancestors bool) ([]Category, error) {
	if _, err := r.Get(ctx, id); err != nil {
		return nil, err
	}
	join := "c.parent_id=t.category_id"
	if ancestors {
		join = "c.category_id=t.parent_id"
	}
	return readList[Category](ctx, r.db, "WITH RECURSIVE tree AS (SELECT c.*,0 AS depth,ARRAY[category_id] AS path FROM "+r.table+" c WHERE category_id=$1 UNION ALL SELECT c.*,t.depth+1,t.path||c.category_id FROM "+r.table+" c JOIN tree t ON "+join+" WHERE NOT c.category_id=ANY(t.path)) SELECT category_id AS id,name,short_name,parent_id FROM tree WHERE depth>0 ORDER BY depth,category_id", id)
}
