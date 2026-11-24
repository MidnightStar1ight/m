package catalog

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrNotFound = errors.New("not found")
var ErrConflict = errors.New("conflict")

type ProductRepository struct{ db *pgxpool.Pool }

func NewProductRepository(db *pgxpool.Pool) *ProductRepository { return &ProductRepository{db: db} }

func (r *ProductRepository) List(ctx context.Context, categoryID *int32, includeDescendants bool, search string, limit, offset int) ([]Product, int, error) {
	query := `SELECT p.product_id,p.name,COALESCE(p.short_name,''),COALESCE(p.description,''),p.category_id,COUNT(*) OVER()
FROM product p WHERE ($1::int IS NULL OR p.category_id = ANY($2::int[])) AND ($3='' OR p.name ILIKE '%'||$3||'%') ORDER BY p.product_id LIMIT $4 OFFSET $5`
	ids := []int32(nil)
	if categoryID != nil {
		ids = []int32{*categoryID}
		if includeDescendants {
			var err error
			ids, err = r.categoryIDs(ctx, *categoryID)
			if err != nil {
				return nil, 0, err
			}
		}
	}
	rows, err := r.db.Query(ctx, query, categoryID, ids, search, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	var result []Product
	total := 0
	for rows.Next() {
		var p Product
		if err := rows.Scan(&p.ID, &p.Name, &p.ShortName, &p.Description, &p.CategoryID, &total); err != nil {
			return nil, 0, err
		}
		result = append(result, p)
	}
	return result, total, rows.Err()
}
func (r *ProductRepository) Get(ctx context.Context, id int32) (Product, error) {
	var p Product
	err := r.db.QueryRow(ctx, `SELECT product_id,name,COALESCE(short_name,''),COALESCE(description,''),category_id FROM product WHERE product_id=$1`, id).Scan(&p.ID, &p.Name, &p.ShortName, &p.Description, &p.CategoryID)
	if errors.Is(err, pgx.ErrNoRows) {
		return p, ErrNotFound
	}
	return p, err
}
func (r *ProductRepository) Create(ctx context.Context, p Product) (Product, error) {
	err := r.db.QueryRow(ctx, `INSERT INTO product(name,short_name,description,category_id) VALUES($1,NULLIF($2,''),NULLIF($3,''),$4) RETURNING product_id,name,COALESCE(short_name,''),COALESCE(description,''),category_id`, p.Name, p.ShortName, p.Description, p.CategoryID).Scan(&p.ID, &p.Name, &p.ShortName, &p.Description, &p.CategoryID)
	return p, err
}
func (r *ProductRepository) Update(ctx context.Context, id int32, p Product) (Product, error) {
	err := r.db.QueryRow(ctx, `UPDATE product SET name=$2,short_name=NULLIF($3,''),description=NULLIF($4,''),category_id=$5 WHERE product_id=$1 RETURNING product_id,name,COALESCE(short_name,''),COALESCE(description,''),category_id`, id, p.Name, p.ShortName, p.Description, p.CategoryID).Scan(&p.ID, &p.Name, &p.ShortName, &p.Description, &p.CategoryID)
	if errors.Is(err, pgx.ErrNoRows) {
		return p, ErrNotFound
	}
	return p, err
}
func (r *ProductRepository) Patch(ctx context.Context, id int32, fields map[string]any) (Product, error) {
	current, err := r.Get(ctx, id)
	if err != nil {
		return current, err
	}
	if v, ok := fields["name"].(string); ok {
		current.Name = v
	}
	if v, ok := fields["short_name"].(string); ok {
		current.ShortName = v
	}
	if v, ok := fields["description"].(string); ok {
		current.Description = v
	}
	if raw, ok := fields["category_id"]; ok {
		if raw == nil {
			current.CategoryID = nil
		} else if v, ok := raw.(float64); ok {
			x := int32(v)
			current.CategoryID = &x
		}
	}
	return r.Update(ctx, id, current)
}
func (r *ProductRepository) Delete(ctx context.Context, id int32) error {
	tag, err := r.db.Exec(ctx, `DELETE FROM product WHERE product_id=$1`, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *ProductRepository) categoryIDs(ctx context.Context, id int32) ([]int32, error) {
	rows, err := r.db.Query(ctx, `WITH RECURSIVE tree(id) AS (
        SELECT $1
        UNION ALL
        SELECT pc.category_id FROM product_categories pc JOIN tree t ON pc.parent_id=t.id
    ) SELECT id FROM tree`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var ids []int32
	for rows.Next() {
		var value int32
		if err := rows.Scan(&value); err != nil {
			return nil, err
		}
		ids = append(ids, value)
	}
	return ids, rows.Err()
}

type CategoryRepository struct{ db *pgxpool.Pool }

func NewCategoryRepository(db *pgxpool.Pool) *CategoryRepository { return &CategoryRepository{db: db} }
func (r *CategoryRepository) List(ctx context.Context) ([]Category, error) {
	rows, err := r.db.Query(ctx, `SELECT category_id,name,COALESCE(short_name,''),ei_id,parent_id,sort_order FROM product_categories ORDER BY COALESCE(parent_id,0),sort_order,category_id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Category
	for rows.Next() {
		var c Category
		if err := rows.Scan(&c.ID, &c.Name, &c.ShortName, &c.UnitID, &c.ParentID, &c.SortOrder); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}
func (r *CategoryRepository) Get(ctx context.Context, id int32) (Category, error) {
	var c Category
	err := r.db.QueryRow(ctx, `SELECT category_id,name,COALESCE(short_name,''),ei_id,parent_id,sort_order FROM product_categories WHERE category_id=$1`, id).Scan(&c.ID, &c.Name, &c.ShortName, &c.UnitID, &c.ParentID, &c.SortOrder)
	if errors.Is(err, pgx.ErrNoRows) {
		return c, ErrNotFound
	}
	return c, err
}
func (r *CategoryRepository) unique(ctx context.Context, c Category) error {
	var exists bool
	err := r.db.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM product_categories WHERE lower(name)=lower($1) AND COALESCE(parent_id,0)=COALESCE($2,0) AND category_id<>$3)`, c.Name, c.ParentID, c.ID).Scan(&exists)
	if err != nil {
		return err
	}
	if exists {
		return ErrConflict
	}
	return nil
}
func (r *CategoryRepository) Create(ctx context.Context, c Category) (Category, error) {
	if err := r.unique(ctx, c); err != nil {
		return c, err
	}
	err := r.db.QueryRow(ctx, `INSERT INTO product_categories(name,short_name,ei_id,parent_id,sort_order) VALUES($1,NULLIF($2,''),$3,$4,$5) RETURNING category_id,name,COALESCE(short_name,''),ei_id,parent_id,sort_order`, c.Name, c.ShortName, c.UnitID, c.ParentID, c.SortOrder).Scan(&c.ID, &c.Name, &c.ShortName, &c.UnitID, &c.ParentID, &c.SortOrder)
	return c, err
}
func (r *CategoryRepository) Update(ctx context.Context, id int32, c Category) (Category, error) {
	if id == c.ID {
		if c.ParentID != nil {
			ok, err := r.wouldCycle(ctx, id, *c.ParentID)
			if err != nil {
				return c, err
			}
			if ok {
				return c, ErrConflict
			}
		}
	}
	if err := r.unique(ctx, c); err != nil {
		return c, err
	}
	err := r.db.QueryRow(ctx, `UPDATE product_categories SET name=$2,short_name=NULLIF($3,''),ei_id=$4,parent_id=$5,sort_order=$6 WHERE category_id=$1 RETURNING category_id,name,COALESCE(short_name,''),ei_id,parent_id,sort_order`, id, c.Name, c.ShortName, c.UnitID, c.ParentID, c.SortOrder).Scan(&c.ID, &c.Name, &c.ShortName, &c.UnitID, &c.ParentID, &c.SortOrder)
	if errors.Is(err, pgx.ErrNoRows) {
		return c, ErrNotFound
	}
	return c, err
}
func (r *CategoryRepository) Patch(ctx context.Context, id int32, fields map[string]any) (Category, error) {
	c, err := r.Get(ctx, id)
	if err != nil {
		return c, err
	}
	if v, ok := fields["name"].(string); ok {
		c.Name = v
	}
	if v, ok := fields["short_name"].(string); ok {
		c.ShortName = v
	}
	if v, ok := fields["ei_id"].(float64); ok {
		x := int32(v)
		c.UnitID = &x
	}
	if raw, ok := fields["ei_id"]; ok && raw == nil {
		c.UnitID = nil
	}
	if v, ok := fields["parent_id"].(float64); ok {
		x := int32(v)
		c.ParentID = &x
	}
	if raw, ok := fields["parent_id"]; ok && raw == nil {
		c.ParentID = nil
	}
	if v, ok := fields["sort_order"].(float64); ok {
		x := int32(v)
		c.SortOrder = &x
	}
	if _, ok := fields["sort_order"]; ok && fields["sort_order"] == nil {
		c.SortOrder = nil
	}
	return r.Update(ctx, id, c)
}
func (r *CategoryRepository) Delete(ctx context.Context, id int32) error {
	var children int
	if err := r.db.QueryRow(ctx, `SELECT COUNT(*) FROM product_categories WHERE parent_id=$1`, id).Scan(&children); err != nil {
		return err
	}
	if children > 0 {
		return fmt.Errorf("category has children: %w", ErrConflict)
	}
	tag, err := r.db.Exec(ctx, `DELETE FROM product_categories WHERE category_id=$1`, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}
func (r *CategoryRepository) wouldCycle(ctx context.Context, id, parent int32) (bool, error) {
	var value bool
	err := r.db.QueryRow(ctx, `WITH RECURSIVE tree(id) AS (SELECT $1 UNION ALL SELECT pc.category_id FROM product_categories pc JOIN tree t ON pc.parent_id=t.id) SELECT EXISTS(SELECT 1 FROM tree WHERE id=$2)`, id, parent).Scan(&value)
	return value, err
}
func (r *CategoryRepository) categoryIDs(ctx context.Context, id int32) ([]int32, error) {
	rows, err := r.db.Query(ctx, `WITH RECURSIVE tree(id) AS (SELECT $1 UNION ALL SELECT pc.category_id FROM product_categories pc JOIN tree t ON pc.parent_id=t.id) SELECT id FROM tree`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var ids []int32
	for rows.Next() {
		var x int32
		if err := rows.Scan(&x); err != nil {
			return nil, err
		}
		ids = append(ids, x)
	}
	return ids, rows.Err()
}
func (r *CategoryRepository) Descendants(ctx context.Context, id int32) ([]Category, error) {
	return r.hierarchy(ctx, `WITH RECURSIVE tree(id,depth) AS (SELECT $1,0 UNION ALL SELECT pc.category_id,t.depth+1 FROM product_categories pc JOIN tree t ON pc.parent_id=t.id) SELECT pc.category_id,pc.name,COALESCE(pc.short_name,''),pc.ei_id,pc.parent_id,pc.sort_order,t.depth FROM tree t JOIN product_categories pc ON pc.category_id=t.id WHERE t.depth>0 ORDER BY t.depth,pc.sort_order,pc.category_id`, id)
}
func (r *CategoryRepository) Ancestors(ctx context.Context, id int32) ([]Category, error) {
	return r.hierarchy(ctx, `WITH RECURSIVE tree(id,depth) AS (SELECT $1,0 UNION ALL SELECT pc.parent_id,t.depth+1 FROM product_categories pc JOIN tree t ON pc.category_id=t.id WHERE pc.parent_id IS NOT NULL) SELECT pc.category_id,pc.name,COALESCE(pc.short_name,''),pc.ei_id,pc.parent_id,pc.sort_order,t.depth FROM tree t JOIN product_categories pc ON pc.category_id=t.id ORDER BY t.depth DESC`, id)
}
func (r *CategoryRepository) hierarchy(ctx context.Context, q string, id int32) ([]Category, error) {
	rows, err := r.db.Query(ctx, q, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Category
	for rows.Next() {
		var c Category
		var depth int
		if err := rows.Scan(&c.ID, &c.Name, &c.ShortName, &c.UnitID, &c.ParentID, &c.SortOrder, &depth); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}
func (r *CategoryRepository) Tree(ctx context.Context, withProducts bool) ([]*CategoryNode, error) {
	cats, err := r.List(ctx)
	if err != nil {
		return nil, err
	}
	nodes := map[int32]*CategoryNode{}
	for _, c := range cats {
		nodes[c.ID] = &CategoryNode{Category: c, Children: []*CategoryNode{}}
	}
	var roots []*CategoryNode
	for _, c := range cats {
		n := nodes[c.ID]
		if c.ParentID == nil {
			roots = append(roots, n)
		} else if p := nodes[*c.ParentID]; p != nil {
			p.Children = append(p.Children, n)
		} else {
			roots = append(roots, n)
		}
	}
	if withProducts {
		rows, err := r.db.Query(ctx, `SELECT product_id,name,COALESCE(short_name,''),COALESCE(description,''),category_id FROM product WHERE category_id IS NOT NULL ORDER BY product_id`)
		if err != nil {
			return nil, err
		}
		defer rows.Close()
		for rows.Next() {
			var p Product
			if err := rows.Scan(&p.ID, &p.Name, &p.ShortName, &p.Description, &p.CategoryID); err != nil {
				return nil, err
			}
			if p.CategoryID != nil {
				if n := nodes[*p.CategoryID]; n != nil {
					n.Products = append(n.Products, p)
				}
			}
		}
	}
	return roots, nil
}

type UnitRepository struct{ db *pgxpool.Pool }

func NewUnitRepository(db *pgxpool.Pool) *UnitRepository { return &UnitRepository{db: db} }
func (r *UnitRepository) List(ctx context.Context) ([]Unit, error) {
	rows, err := r.db.Query(ctx, `SELECT ei_id,name,COALESCE(short_name,'') FROM ei ORDER BY ei_id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Unit
	for rows.Next() {
		var u Unit
		if err := rows.Scan(&u.ID, &u.Name, &u.ShortName); err != nil {
			return nil, err
		}
		out = append(out, u)
	}
	return out, rows.Err()
}
func (r *UnitRepository) Get(ctx context.Context, id int32) (Unit, error) {
	var u Unit
	err := r.db.QueryRow(ctx, `SELECT ei_id,name,COALESCE(short_name,'') FROM ei WHERE ei_id=$1`, id).Scan(&u.ID, &u.Name, &u.ShortName)
	if errors.Is(err, pgx.ErrNoRows) {
		return u, ErrNotFound
	}
	return u, err
}
func (r *UnitRepository) Create(ctx context.Context, u Unit) (Unit, error) {
	err := r.db.QueryRow(ctx, `INSERT INTO ei(name,short_name) VALUES($1,NULLIF($2,'')) RETURNING ei_id,name,COALESCE(short_name,'')`, u.Name, u.ShortName).Scan(&u.ID, &u.Name, &u.ShortName)
	return u, err
}
func (r *UnitRepository) Update(ctx context.Context, id int32, u Unit) (Unit, error) {
	err := r.db.QueryRow(ctx, `UPDATE ei SET name=$2,short_name=NULLIF($3,'') WHERE ei_id=$1 RETURNING ei_id,name,COALESCE(short_name,'')`, id, u.Name, u.ShortName).Scan(&u.ID, &u.Name, &u.ShortName)
	if errors.Is(err, pgx.ErrNoRows) {
		return u, ErrNotFound
	}
	return u, err
}
func (r *UnitRepository) Delete(ctx context.Context, id int32) error {
	tag, err := r.db.Exec(ctx, `DELETE FROM ei WHERE ei_id=$1`, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}
func normalize(s string) string { return strings.TrimSpace(s) }
