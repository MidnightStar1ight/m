package operations

import (
	"context"
	"github.com/jackc/pgx/v5/pgxpool"
	"strings"
)

func requireRecord(ctx context.Context, db *pgxpool.Pool, table, key string, id int32) error {
	var exists bool
	if err := db.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM "+table+" WHERE "+key+"=$1)", id).Scan(&exists); err != nil {
		return err
	}
	if !exists {
		return ErrNotFound
	}
	return nil
}

// Category selection includes the root itself. UNION also terminates on legacy cycles.
func categorySelection(table string) string {
	return "WITH RECURSIVE selected AS (SELECT category_id FROM " + table + " WHERE category_id=$1 UNION SELECT c.category_id FROM " + table + " c JOIN selected p ON c.parent_id=p.category_id WHERE $2::boolean) "
}

// List applies all filters with AND. Dates are [date_from,date_to), with RFC 3339
// offsets converted to instants. Category descendants are opt-in. SHD and role
// filters must match the same assignment; EXISTS prevents duplicate HO rows.
// Search is a case-insensitive literal substring of the operation name.
func (r *HORepository) List(ctx context.Context, f Filter) (Page[HO], error) {
	if err := f.Validate(); err != nil {
		return Page[HO]{}, err
	}
	q := categorySelection("ho_categories") +
		"SELECT h.ho_id AS id,h.category_id,h.name,h.operation_date FROM ho h WHERE " +
		"($1::int IS NULL OR h.category_id IN (SELECT category_id FROM selected)) " +
		"AND strpos(lower(h.name),lower($3))>0 " +
		"AND ($4::timestamptz IS NULL OR h.operation_date >= $4) " +
		"AND ($5::timestamptz IS NULL OR h.operation_date < $5) " +
		"AND (($6::int IS NULL AND $7::int IS NULL) OR EXISTS (SELECT 1 FROM ho_role_assignment a WHERE a.ho_id=h.ho_id AND ($6::int IS NULL OR a.shd_id=$6) AND ($7::int IS NULL OR a.role_id=$7)))"
	return readPage[HO](ctx, r.db, q, "operation_date,id", f, f.CategoryID, f.IncludeDescendants, strings.TrimSpace(f.Search), f.DateFrom, f.DateTo, f.SHDID, f.RoleID)
}
func (r *HORepository) ForCategory(ctx context.Context, id int32, f Filter) (Page[HO], error) {
	if err := requireRecord(ctx, r.db, "ho_categories", "category_id", id); err != nil {
		return Page[HO]{}, err
	}
	f.CategoryID = &id
	return r.List(ctx, f)
}
func (r *HORepository) ForSHD(ctx context.Context, id int32, f Filter) (Page[HO], error) {
	if err := requireRecord(ctx, r.db, "shd", "shd_id", id); err != nil {
		return Page[HO]{}, err
	}
	f.SHDID = &id
	return r.List(ctx, f)
}

func (r *SHDRepository) List(ctx context.Context, f Filter) (Page[SHD], error) {
	if err := f.Validate(); err != nil {
		return Page[SHD]{}, err
	}
	q := categorySelection("shd_categories") + "SELECT shd_id AS id,category_id,name FROM shd WHERE ($1::int IS NULL OR category_id IN (SELECT category_id FROM selected)) AND strpos(lower(name),lower($3))>0"
	return readPage[SHD](ctx, r.db, q, "id", f, f.CategoryID, f.IncludeDescendants, strings.TrimSpace(f.Search))
}
func (r *SHDRepository) ForCategory(ctx context.Context, id int32, f Filter) (Page[SHD], error) {
	if err := requireRecord(ctx, r.db, "shd_categories", "category_id", id); err != nil {
		return Page[SHD]{}, err
	}
	f.CategoryID = &id
	return r.List(ctx, f)
}
func (r *RoleRepository) List(ctx context.Context, f Filter) (Page[Role], error) {
	if err := f.Validate(); err != nil {
		return Page[Role]{}, err
	}
	return readPage[Role](ctx, r.db, "SELECT role_id AS id,category_id,name FROM ho_class_role WHERE ($1::int IS NULL OR category_id=$1) AND strpos(lower(name),lower($2))>0", "id", f, f.CategoryID, strings.TrimSpace(f.Search))
}
func (r *RoleRepository) ForCategory(ctx context.Context, id int32, f Filter) (Page[Role], error) {
	if err := requireRecord(ctx, r.db, "ho_categories", "category_id", id); err != nil {
		return Page[Role]{}, err
	}
	f.CategoryID = &id
	return r.List(ctx, f)
}
