package operations

import (
	"context"
	"github.com/jackc/pgx/v5/pgxpool"
	"strings"
)

type HORepository struct{ db *pgxpool.Pool }

func NewHORepository(db *pgxpool.Pool) *HORepository { return &HORepository{db: db} }
func (r *HORepository) Get(ctx context.Context, id int32) (HO, error) {
	return readOne[HO](r.db.QueryRow(ctx, "SELECT to_jsonb(t) FROM (SELECT ho_id AS id,category_id,name,operation_date FROM ho WHERE ho_id=$1) t", id))
}
func (r *HORepository) Create(ctx context.Context, v HOInput) (HO, error) {
	v.Name = strings.TrimSpace(v.Name)
	if err := v.Validate(); err != nil {
		return HO{}, err
	}
	return readOne[HO](r.db.QueryRow(ctx, "WITH changed AS (INSERT INTO ho (category_id,name,operation_date) VALUES ($1,$2,$3) RETURNING ho_id AS id,category_id,name,operation_date) SELECT to_jsonb(changed) FROM changed", v.CategoryID, v.Name, v.OperationDate))
}
func (r *HORepository) Update(ctx context.Context, id int32, v HOInput) (HO, error) {
	v.Name = strings.TrimSpace(v.Name)
	if err := v.Validate(); err != nil {
		return HO{}, err
	}
	return readOne[HO](r.db.QueryRow(ctx, "WITH changed AS (UPDATE ho SET category_id=$2,name=$3,operation_date=$4 WHERE ho_id=$1 RETURNING ho_id AS id,category_id,name,operation_date) SELECT to_jsonb(changed) FROM changed", id, v.CategoryID, v.Name, v.OperationDate))
}

// One UPDATE avoids losing concurrent edits to fields omitted by PATCH.
func (r *HORepository) Patch(ctx context.Context, id int32, p HOPatch) (HO, error) {
	if p.Name.Value != nil {
		name := strings.TrimSpace(*p.Name.Value)
		p.Name.Value = &name
	}
	if err := p.Validate(); err != nil {
		return HO{}, err
	}
	return readOne[HO](r.db.QueryRow(ctx, "WITH changed AS (UPDATE ho SET category_id=CASE WHEN $2::boolean THEN $3::integer ELSE category_id END,name=CASE WHEN $4::boolean THEN $5::varchar ELSE name END,operation_date=CASE WHEN $6::boolean THEN $7::timestamptz ELSE operation_date END WHERE ho_id=$1 RETURNING ho_id AS id,category_id,name,operation_date) SELECT to_jsonb(changed) FROM changed", id, p.CategoryID.Present, p.CategoryID.Value, p.Name.Present, p.Name.Value, p.OperationDate.Present, p.OperationDate.Value))
}
func (r *HORepository) Delete(ctx context.Context, id int32) error {
	return deleteRecord(ctx, r.db, "ho", "ho_id", id)
}
