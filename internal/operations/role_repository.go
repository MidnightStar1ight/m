package operations

import (
	"context"
	"github.com/jackc/pgx/v5/pgxpool"
	"strings"
)

type RoleRepository struct{ db *pgxpool.Pool }

func NewRoleRepository(db *pgxpool.Pool) *RoleRepository { return &RoleRepository{db: db} }
func (r *RoleRepository) Get(ctx context.Context, id int32) (Role, error) {
	return readOne[Role](r.db.QueryRow(ctx, "SELECT to_jsonb(t) FROM (SELECT role_id AS id,category_id,name FROM ho_class_role WHERE role_id=$1) t", id))
}
func (r *RoleRepository) Create(ctx context.Context, v RoleInput) (Role, error) {
	v.Name = strings.TrimSpace(v.Name)
	if err := v.Validate(); err != nil {
		return Role{}, err
	}
	return readOne[Role](r.db.QueryRow(ctx, "WITH changed AS (INSERT INTO ho_class_role (category_id,name) VALUES ($1,$2) RETURNING role_id AS id,category_id,name) SELECT to_jsonb(changed) FROM changed", v.CategoryID, v.Name))
}
func (r *RoleRepository) Update(ctx context.Context, id int32, v RoleInput) (Role, error) {
	v.Name = strings.TrimSpace(v.Name)
	if err := v.Validate(); err != nil {
		return Role{}, err
	}
	return readOne[Role](r.db.QueryRow(ctx, "WITH changed AS (UPDATE ho_class_role SET category_id=$2,name=$3 WHERE role_id=$1 RETURNING role_id AS id,category_id,name) SELECT to_jsonb(changed) FROM changed", id, v.CategoryID, v.Name))
}

// One UPDATE avoids losing concurrent edits to fields omitted by PATCH.
func (r *RoleRepository) Patch(ctx context.Context, id int32, p RolePatch) (Role, error) {
	if p.Name.Value != nil {
		name := strings.TrimSpace(*p.Name.Value)
		p.Name.Value = &name
	}
	if err := p.Validate(); err != nil {
		return Role{}, err
	}
	return readOne[Role](r.db.QueryRow(ctx, "WITH changed AS (UPDATE ho_class_role SET category_id=CASE WHEN $2::boolean THEN $3::integer ELSE category_id END,name=CASE WHEN $4::boolean THEN $5::varchar ELSE name END WHERE role_id=$1 RETURNING role_id AS id,category_id,name) SELECT to_jsonb(changed) FROM changed", id, p.CategoryID.Present, p.CategoryID.Value, p.Name.Present, p.Name.Value))
}
func (r *RoleRepository) Delete(ctx context.Context, id int32) error {
	return deleteRecord(ctx, r.db, "ho_class_role", "role_id", id)
}
