package catalog

import (
	"context"
	"github.com/jackc/pgx/v5"
	"strings"
	"unicode/utf8"
)

func (r *SpecificationRepository) Modification(ctx context.Context, id int32, name string) (Product, error) {
	name = strings.TrimSpace(name)
	if name == "" || utf8.RuneCountInString(name) > 50 {
		return Product{}, invalid("name must contain 1 to 50 characters")
	}
	return r.copyVersion(ctx, id, "SELECT create_modification($1,$2)", name)
}
func (r *SpecificationRepository) NewVersion(ctx context.Context, id int32, description string) (Product, error) {
	description = strings.TrimSpace(description)
	if description == "" {
		return Product{}, invalid("change_description is required")
	}
	return r.copyVersion(ctx, id, "SELECT register_change($1,$2)", description)
}
func (r *SpecificationRepository) copyVersion(ctx context.Context, id int32, query, value string) (Product, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return Product{}, err
	}
	defer tx.Rollback(ctx)
	var newID int32
	if err = tx.QueryRow(ctx, query, id, value).Scan(&newID); err != nil {
		return Product{}, productStorageError(err, false)
	}
	p, err := scanProduct(tx.QueryRow(ctx, "SELECT "+productColumns+" FROM product p WHERE product_id=$1", newID))
	if err != nil {
		return p, err
	}
	return p, productStorageError(tx.Commit(ctx), false)
}
func (r *SpecificationRepository) Freeze(ctx context.Context, id int32) (Product, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return Product{}, err
	}
	defer tx.Rollback(ctx)
	if _, err = tx.Exec(ctx, "SELECT freeze_product($1)", id); err != nil {
		return Product{}, productStorageError(err, false)
	}
	p, err := scanProduct(tx.QueryRow(ctx, "SELECT "+productColumns+" FROM product p WHERE product_id=$1", id))
	if err != nil {
		return p, err
	}
	return p, productStorageError(tx.Commit(ctx), false)
}

// Versions returns the entire linear chain, oldest first, even when id points
// into its middle. Modification branches have their own independent chains.
func (r *SpecificationRepository) Versions(ctx context.Context, id int32) ([]Product, error) {
	tx, err := r.db.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)
	if _, err = scanProduct(tx.QueryRow(ctx, "SELECT "+productColumns+" FROM product p WHERE product_id=$1", id)); err != nil {
		return nil, err
	}
	rows, err := tx.Query(ctx, `WITH RECURSIVE ancestors AS (
  SELECT product_id,previous_version_id FROM product WHERE product_id=$1
  UNION SELECT p.product_id,p.previous_version_id FROM product p JOIN ancestors a ON a.previous_version_id=p.product_id
 ), chain AS (
  SELECT product_id,0 AS depth FROM ancestors WHERE previous_version_id IS NULL
  UNION ALL SELECT p.product_id,c.depth+1 FROM product p JOIN chain c ON p.previous_version_id=c.product_id
 ) SELECT `+productColumns+" FROM chain c JOIN product p USING(product_id) ORDER BY c.depth", id)
	if err != nil {
		return nil, productStorageError(err, false)
	}
	out := make([]Product, 0)
	for rows.Next() {
		p, err := scanProduct(rows)
		if err != nil {
			rows.Close()
			return nil, err
		}
		out = append(out, p)
	}
	rows.Close()
	if err = rows.Err(); err != nil {
		return nil, productStorageError(err, false)
	}
	return out, productStorageError(tx.Commit(ctx), false)
}
