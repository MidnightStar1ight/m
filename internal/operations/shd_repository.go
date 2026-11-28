package operations

import (
	"context"
	"github.com/jackc/pgx/v5/pgxpool"
	"strings"
)

type SHDRepository struct{ db *pgxpool.Pool }

func NewSHDRepository(db *pgxpool.Pool) *SHDRepository { return &SHDRepository{db: db} }
func (r *SHDRepository) Get(ctx context.Context, id int32) (SHD, error) {
	return readOne[SHD](r.db.QueryRow(ctx, "SELECT to_jsonb(t) FROM (SELECT shd_id AS id,category_id,name FROM shd WHERE shd_id=$1) t", id))
}
func (r *SHDRepository) Create(ctx context.Context, v SHDInput) (SHD, error) {
	v.Name = strings.TrimSpace(v.Name)
	if err := v.Validate(); err != nil {
		return SHD{}, err
	}
	return readOne[SHD](r.db.QueryRow(ctx, "WITH changed AS (INSERT INTO shd (category_id,name) VALUES ($1,$2) RETURNING shd_id AS id,category_id,name) SELECT to_jsonb(changed) FROM changed", v.CategoryID, v.Name))
}
func (r *SHDRepository) Update(ctx context.Context, id int32, v SHDInput) (SHD, error) {
	v.Name = strings.TrimSpace(v.Name)
	if err := v.Validate(); err != nil {
		return SHD{}, err
	}
	return readOne[SHD](r.db.QueryRow(ctx, "WITH changed AS (UPDATE shd SET category_id=$2,name=$3 WHERE shd_id=$1 RETURNING shd_id AS id,category_id,name) SELECT to_jsonb(changed) FROM changed", id, v.CategoryID, v.Name))
}

// One UPDATE avoids losing concurrent edits to fields omitted by PATCH.
func (r *SHDRepository) Patch(ctx context.Context, id int32, p SHDPatch) (SHD, error) {
	if p.Name.Value != nil {
		name := strings.TrimSpace(*p.Name.Value)
		p.Name.Value = &name
	}
	if err := p.Validate(); err != nil {
		return SHD{}, err
	}
	return readOne[SHD](r.db.QueryRow(ctx, "WITH changed AS (UPDATE shd SET category_id=CASE WHEN $2::boolean THEN $3::integer ELSE category_id END,name=CASE WHEN $4::boolean THEN $5::varchar ELSE name END WHERE shd_id=$1 RETURNING shd_id AS id,category_id,name) SELECT to_jsonb(changed) FROM changed", id, p.CategoryID.Present, p.CategoryID.Value, p.Name.Present, p.Name.Value))
}
func (r *SHDRepository) Delete(ctx context.Context, id int32) error {
	return deleteRecord(ctx, r.db, "shd", "shd_id", id)
}
