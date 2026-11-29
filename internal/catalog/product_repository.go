package catalog

import (
	"context"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type ProductRepository struct{ db *pgxpool.Pool }

func NewProductRepository(db *pgxpool.Pool) *ProductRepository { return &ProductRepository{db: db} }

func (r *ProductRepository) List(ctx context.Context, categoryID *int32, includeDescendants bool, search string, limit, offset int) ([]Product, int, error) {
	rows, err := r.db.Query(ctx, "WITH RECURSIVE cats(id) AS (SELECT category_id FROM product_categories WHERE category_id=$1 UNION SELECT c.category_id FROM product_categories c JOIN cats t ON c.parent_id=t.id WHERE $2) SELECT "+productColumns+",COUNT(*) OVER() FROM product p WHERE ($1::int IS NULL OR p.category_id IN (SELECT id FROM cats)) AND ($3='' OR p.name ILIKE '%'||$3||'%') ORDER BY p.product_id LIMIT $4 OFFSET $5", categoryID, includeDescendants, search, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	out := make([]Product, 0)
	total := 0
	for rows.Next() {
		var p Product
		if err = rows.Scan(append(productTargets(&p), &total)...); err != nil {
			return nil, 0, err
		}
		out = append(out, p)
	}
	return out, total, rows.Err()
}
func (r *ProductRepository) Get(ctx context.Context, id int32) (Product, error) {
	return scanProduct(r.db.QueryRow(ctx, "SELECT "+productColumns+" FROM product p WHERE product_id=$1", id))
}
func (r *ProductRepository) Create(ctx context.Context, p Product) (Product, error) {
	if err := ValidateProduct(p); err != nil {
		return Product{}, err
	}
	return scanProduct(r.db.QueryRow(ctx, "INSERT INTO product AS p(name,short_name,description,category_id,ei_id) VALUES($1,NULLIF($2,''),NULLIF($3,''),$4,$5) RETURNING "+productColumns, p.Name, p.ShortName, p.Description, p.CategoryID, p.UnitID))
}

// Lock before reading or writing so that PATCH cannot overwrite concurrent changes.
// Frozen no-op writes are rejected here too (the DB allows internal no-op updates).
func lockProductDraft(ctx context.Context, tx pgx.Tx, id int32) (Product, error) {
	// Parameter writes lock product in SHARE ROW EXCLUSIVE mode first.
	// Acquire our write lock before any row lock to avoid a lock-upgrade deadlock.
	if _, err := tx.Exec(ctx, "LOCK TABLE product IN ROW EXCLUSIVE MODE"); err != nil {
		return Product{}, productStorageError(err, false)
	}
	p, err := scanProduct(tx.QueryRow(ctx, "SELECT "+productColumns+" FROM product p WHERE product_id=$1 FOR UPDATE", id))
	if err != nil {
		return p, err
	}
	if p.FrozenAt != nil {
		return p, ErrConflict
	}
	return p, nil
}
func updateProduct(ctx context.Context, tx pgx.Tx, id int32, p Product) (Product, error) {
	if err := ValidateProduct(p); err != nil {
		return Product{}, err
	}
	return scanProduct(tx.QueryRow(ctx, "UPDATE product AS p SET name=$2,short_name=NULLIF($3,''),description=NULLIF($4,''),category_id=$5,ei_id=$6 WHERE product_id=$1 RETURNING "+productColumns, id, p.Name, p.ShortName, p.Description, p.CategoryID, p.UnitID))
}
func (r *ProductRepository) Update(ctx context.Context, id int32, p Product) (Product, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return Product{}, err
	}
	defer tx.Rollback(ctx)
	if _, err = lockProductDraft(ctx, tx, id); err != nil {
		return Product{}, err
	}
	p, err = updateProduct(ctx, tx, id, p)
	if err != nil {
		return p, err
	}
	return p, productStorageError(tx.Commit(ctx), false)
}
func (r *ProductRepository) Patch(ctx context.Context, id int32, fields map[string]any) (Product, error) {
	if err := ValidateProductPatch(fields); err != nil {
		return Product{}, err
	}
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return Product{}, err
	}
	defer tx.Rollback(ctx)
	p, err := lockProductDraft(ctx, tx, id)
	if err != nil {
		return p, err
	}
	for key, value := range fields {
		switch key {
		case "name":
			p.Name = value.(string)
		case "short_name":
			p.ShortName = value.(string)
		case "description":
			p.Description = value.(string)
		case "category_id", "ei_id":
			var id *int32
			if value != nil {
				n := int32(value.(float64))
				id = &n
			}
			if key == "category_id" {
				p.CategoryID = id
			} else {
				p.UnitID = id
			}
		}
	}
	p, err = updateProduct(ctx, tx, id, p)
	if err != nil {
		return p, err
	}
	return p, productStorageError(tx.Commit(ctx), false)
}
func (r *ProductRepository) Delete(ctx context.Context, id int32) error {
	tag, err := r.db.Exec(ctx, "DELETE FROM product WHERE product_id=$1", id)
	if err != nil {
		return productStorageError(err, true)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}
