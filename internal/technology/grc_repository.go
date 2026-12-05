package technology

import (
	"context"
	"github.com/jackc/pgx/v5/pgxpool"
)

type GRCRepository struct{ db *pgxpool.Pool }

func NewGRCRepository(db *pgxpool.Pool) *GRCRepository { return &GRCRepository{db} }
func (r *GRCRepository) Get(ctx context.Context, id int32) (GRC, error) {
	return readOne[GRC](r.db.QueryRow(ctx, "SELECT to_jsonb(g) FROM (SELECT grc_id AS id,category_id,shd_id FROM grc WHERE grc_id=$1) g", id))
}
func (r *GRCRepository) Create(ctx context.Context, v GRCInput) (GRC, error) {
	if e := v.Validate(); e != nil {
		return GRC{}, e
	}
	return readOne[GRC](r.db.QueryRow(ctx, "WITH g AS (INSERT INTO grc(category_id,shd_id) VALUES($1,$2) RETURNING grc_id AS id,category_id,shd_id) SELECT to_jsonb(g) FROM g", v.CategoryID, v.SHDID))
}
func (r *GRCRepository) Update(ctx context.Context, id int32, v GRCInput) (GRC, error) {
	if e := v.Validate(); e != nil {
		return GRC{}, e
	}
	return readOne[GRC](r.db.QueryRow(ctx, "WITH g AS (UPDATE grc SET category_id=$2,shd_id=$3 WHERE grc_id=$1 RETURNING grc_id AS id,category_id,shd_id) SELECT to_jsonb(g) FROM g", id, v.CategoryID, v.SHDID))
}
func (r *GRCRepository) Patch(ctx context.Context, id int32, p GRCPatch) (GRC, error) {
	if e := p.Validate(); e != nil {
		return GRC{}, e
	}
	return readOne[GRC](r.db.QueryRow(ctx, "WITH g AS (UPDATE grc SET category_id=CASE WHEN $2 THEN $3 ELSE category_id END,shd_id=CASE WHEN $4 THEN $5 ELSE shd_id END WHERE grc_id=$1 RETURNING grc_id AS id,category_id,shd_id) SELECT to_jsonb(g) FROM g", id, p.CategoryID.Present, p.CategoryID.Value, p.SHDID.Present, p.SHDID.Value))
}
func (r *GRCRepository) Delete(ctx context.Context, id int32) error {
	return deleteRecord(ctx, r.db, "grc", "grc_id", id)
}
func (r *GRCRepository) List(ctx context.Context, f Filter) (Page[GRC], error) {
	if e := f.Validate(); e != nil {
		return Page[GRC]{}, e
	}
	return readPage[GRC](ctx, r.db, "SELECT grc_id AS id,category_id,shd_id FROM grc WHERE ($1::int IS NULL OR category_id=$1) AND ($2::int IS NULL OR shd_id=$2)", "id", f, f.CategoryID, f.SHDID)
}
func (r *GRCRepository) ForCategory(ctx context.Context, id int32, f Filter) (Page[GRC], error) {
	var ok bool
	if e := r.db.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM grc_categories WHERE category_id=$1)", id).Scan(&ok); e != nil {
		return Page[GRC]{}, e
	}
	if !ok {
		return Page[GRC]{}, ErrNotFound
	}
	f.CategoryID = &id
	return r.List(ctx, f)
}
func (r *GRCRepository) ForSHD(ctx context.Context, id int32, f Filter) (Page[GRC], error) {
	var ok bool
	if e := r.db.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM shd WHERE shd_id=$1)", id).Scan(&ok); e != nil {
		return Page[GRC]{}, e
	}
	if !ok {
		return Page[GRC]{}, ErrNotFound
	}
	f.SHDID = &id
	return r.List(ctx, f)
}
