package technology

import (
	"context"
	"github.com/jackc/pgx/v5/pgxpool"
	"strings"
)

type CategoryRepository struct {
	db    *pgxpool.Pool
	table string
}

func NewOperationCategoryRepository(db *pgxpool.Pool) *CategoryRepository {
	return &CategoryRepository{db: db, table: "operation_categories"}
}
func NewProfessionCategoryRepository(db *pgxpool.Pool) *CategoryRepository {
	return &CategoryRepository{db: db, table: "profession_categories"}
}
func NewGRCCategoryRepository(db *pgxpool.Pool) *CategoryRepository {
	return &CategoryRepository{db: db, table: "grc_categories"}
}
func (r *CategoryRepository) Get(ctx context.Context, id int32) (Category, error) {
	return readOne[Category](r.db.QueryRow(ctx, "SELECT to_jsonb(t) FROM (SELECT category_id AS id,name,short_name,parent_id FROM "+r.table+" WHERE category_id=$1) t", id))
}
func (r *CategoryRepository) Create(ctx context.Context, v CategoryInput) (Category, error) {
	v.Name = strings.TrimSpace(v.Name)
	if err := v.Validate(); err != nil {
		return Category{}, err
	}
	return readOne[Category](r.db.QueryRow(ctx, "WITH changed AS (INSERT INTO "+r.table+" (name,parent_id,short_name) VALUES ($1,$2,$3) RETURNING category_id AS id,name,short_name,parent_id) SELECT to_jsonb(changed) FROM changed", v.Name, v.ParentID, v.ShortName))
}
func (r *CategoryRepository) Update(ctx context.Context, id int32, v CategoryInput) (Category, error) {
	v.Name = strings.TrimSpace(v.Name)
	if err := v.Validate(); err != nil {
		return Category{}, err
	}
	return readOne[Category](r.db.QueryRow(ctx, "WITH changed AS (UPDATE "+r.table+" SET name=$2,parent_id=$3,short_name=$4 WHERE category_id=$1 RETURNING category_id AS id,name,short_name,parent_id) SELECT to_jsonb(changed) FROM changed", id, v.Name, v.ParentID, v.ShortName))
}

// One UPDATE avoids losing concurrent edits to fields omitted by PATCH.
func (r *CategoryRepository) Patch(ctx context.Context, id int32, p CategoryPatch) (Category, error) {
	if p.Name.Value != nil {
		name := strings.TrimSpace(*p.Name.Value)
		p.Name.Value = &name
	}
	if err := p.Validate(); err != nil {
		return Category{}, err
	}
	return readOne[Category](r.db.QueryRow(ctx, "WITH changed AS (UPDATE "+r.table+" SET name=CASE WHEN $2::boolean THEN $3::varchar ELSE name END,parent_id=CASE WHEN $4::boolean THEN $5::integer ELSE parent_id END,short_name=CASE WHEN $6::boolean THEN $7::varchar ELSE short_name END WHERE category_id=$1 RETURNING category_id AS id,name,short_name,parent_id) SELECT to_jsonb(changed) FROM changed", id, p.Name.Present, p.Name.Value, p.ParentID.Present, p.ParentID.Value, p.ShortName.Present, p.ShortName.Value))
}
func (r *CategoryRepository) Delete(ctx context.Context, id int32) error {
	return deleteRecord(ctx, r.db, r.table, "category_id", id)
}
