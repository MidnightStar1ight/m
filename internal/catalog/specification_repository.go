package catalog

import (
	"context"
	"encoding/json"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type SpecificationRepository struct{ db *pgxpool.Pool }

func NewSpecificationRepository(db *pgxpool.Pool) *SpecificationRepository {
	return &SpecificationRepository{db: db}
}

func readSpecification(ctx context.Context, tx pgx.Tx, id int32) ([]SpecificationItem, error) {
	rows, err := tx.Query(ctx, "SELECT specification_id,product_id,component_id,quantity::text,for_quantity::text,ei_id FROM product_specification WHERE product_id=$1 ORDER BY specification_id", id)
	if err != nil {
		return nil, productStorageError(err, false)
	}
	defer rows.Close()
	out := make([]SpecificationItem, 0)
	for rows.Next() {
		var s SpecificationItem
		var q, f string
		if err = rows.Scan(&s.ID, &s.ProductID, &s.ComponentID, &q, &f, &s.UnitID); err != nil {
			return nil, err
		}
		s.Quantity = json.Number(q)
		s.ForQuantity = json.Number(f)
		out = append(out, s)
	}
	return out, productStorageError(rows.Err(), false)
}
func (r *SpecificationRepository) Specification(ctx context.Context, id int32) ([]SpecificationItem, error) {
	tx, err := r.db.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)
	if _, err = scanProduct(tx.QueryRow(ctx, "SELECT "+productColumns+" FROM product p WHERE product_id=$1", id)); err != nil {
		return nil, err
	}
	out, err := readSpecification(ctx, tx, id)
	if err != nil {
		return nil, err
	}
	return out, productStorageError(tx.Commit(ctx), false)
}
func (r *SpecificationRepository) ReplaceSpecification(ctx context.Context, id int32, input SpecificationInput) ([]SpecificationItem, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)
	if _, err = lockProductDraft(ctx, tx, id); err != nil {
		return nil, err
	}
	if _, err = tx.Exec(ctx, "DELETE FROM product_specification WHERE product_id=$1", id); err != nil {
		return nil, productStorageError(err, false)
	}
	for _, s := range input.Items {
		if _, err = tx.Exec(ctx, "INSERT INTO product_specification(product_id,component_id,quantity,for_quantity,ei_id) VALUES($1,$2,$3::numeric,$4::numeric,$5)", id, s.ComponentID, s.Quantity.String(), s.ForQuantity.String(), s.UnitID); err != nil {
			return nil, productStorageError(err, false)
		}
	}
	out, err := readSpecification(ctx, tx, id)
	if err != nil {
		return nil, err
	}
	return out, productStorageError(tx.Commit(ctx), false)
}

func (r *SpecificationRepository) BOM(ctx context.Context, id int32) ([]BOMItem, error) {
	rows, err := r.db.Query(ctx, "SELECT specification_id,product_id,component_id,quantity::text,for_quantity::text,ei_id,component_name,depth,product_path,normalized_quantity::text FROM find_bom($1)", id)
	if err != nil {
		return nil, productStorageError(err, false)
	}
	defer rows.Close()
	out := make([]BOMItem, 0)
	for rows.Next() {
		var b BOMItem
		var q, f, n string
		if err = rows.Scan(&b.ID, &b.ProductID, &b.ComponentID, &q, &f, &b.UnitID, &b.ComponentName, &b.Depth, &b.ProductPath, &n); err != nil {
			return nil, err
		}
		b.Quantity = json.Number(q)
		b.ForQuantity = json.Number(f)
		b.NormalizedQuantity = json.Number(n)
		out = append(out, b)
	}
	return out, productStorageError(rows.Err(), false)
}

// Requirements counts leaves only, summing repeated paths. Category filtering is
// applied after traversal; descendants are opt-in. Category totals are separated
// by unit. A leaf root counts itself; a draft root is allowed for previews.
func (r *SpecificationRepository) Requirements(ctx context.Context, id int32, input RequirementsInput) (Requirements, error) {
	var out Requirements
	if err := input.Validate(); err != nil {
		return out, err
	}
	tx, err := r.db.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		return out, err
	}
	defer tx.Rollback(ctx)
	out.Product, err = scanProduct(tx.QueryRow(ctx, "SELECT "+productColumns+" FROM product p WHERE product_id=$1", id))
	if err != nil {
		return out, err
	}
	if out.Product.UnitID == nil {
		return out, invalid("root product needs a unit")
	}
	out.UnitID = *out.Product.UnitID
	out.Quantity = input.Quantity
	out.GroupBy = input.GroupBy
	out.Data = make([]Requirement, 0)
	query := "SELECT component_id,component_name,category_id,ei_id,total_quantity::text FROM calc_bom($1,$2::numeric,$3,$4)"
	if input.GroupBy == "category" {
		query = "SELECT NULL::int,''::text,category_id,ei_id,total_quantity::text FROM calc_bom_by_class($1,$2::numeric,$3,$4)"
	}
	rows, err := tx.Query(ctx, query, id, input.Quantity.String(), input.CategoryID, input.IncludeDescendants)
	if err != nil {
		return out, productStorageError(err, false)
	}
	for rows.Next() {
		var v Requirement
		var q string
		if err = rows.Scan(&v.ComponentID, &v.ComponentName, &v.CategoryID, &v.UnitID, &q); err != nil {
			rows.Close()
			return out, err
		}
		v.TotalQuantity = json.Number(q)
		out.Data = append(out.Data, v)
	}
	rows.Close()
	if err = rows.Err(); err != nil {
		return out, productStorageError(err, false)
	}
	return out, productStorageError(tx.Commit(ctx), false)
}
