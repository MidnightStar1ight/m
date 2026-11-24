package catalog

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

type EnumRepository struct{ db *pgxpool.Pool }

func NewEnumRepository(db *pgxpool.Pool) *EnumRepository { return &EnumRepository{db: db} }

func (r *EnumRepository) Get(ctx context.Context, id int32) (Enum, error) {
	return scanEnum(r.db.QueryRow(ctx, "SELECT "+enumColumns+" FROM enum_categories WHERE category_id=$1", id))
}

func (r *EnumRepository) Create(ctx context.Context, v EnumInput) (Enum, error) {
	return r.save(ctx, 0, v, nil)
}
func (r *EnumRepository) Update(ctx context.Context, id int32, v EnumInput) (Enum, error) {
	return r.save(ctx, id, v, nil)
}
func (r *EnumRepository) Patch(ctx context.Context, id int32, p EnumPatch) (Enum, error) {
	return r.save(ctx, id, EnumInput{}, &p)
}

func (r *EnumRepository) save(ctx context.Context, id int32, v EnumInput, patch *EnumPatch) (Enum, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return Enum{}, err
	}
	defer tx.Rollback(ctx)
	// Serialize hierarchy writes so simultaneous reparenting cannot create a cycle.
	if _, err = tx.Exec(ctx, "SELECT pg_advisory_xact_lock(197043, 1)"); err != nil {
		return Enum{}, err
	}
	var current Enum
	if id != 0 {
		current, err = scanEnum(tx.QueryRow(ctx, "SELECT "+enumColumns+" FROM enum_categories WHERE category_id=$1 FOR UPDATE", id))
		if err != nil {
			return Enum{}, err
		}
		if patch != nil {
			v, err = patch.Apply(current.EnumInput)
			if err != nil {
				return Enum{}, err
			}
		}
	}
	if err = v.Validate(); err != nil {
		return Enum{}, err
	}
	if v.ParentID != nil {
		var exists, cycle bool
		err = tx.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM enum_categories WHERE category_id=$1)", *v.ParentID).Scan(&exists)
		if err != nil {
			return Enum{}, err
		}
		if !exists {
			return Enum{}, invalid("parent_id does not exist")
		}
		if id != 0 {
			err = tx.QueryRow(ctx, `WITH RECURSIVE children(id) AS (
SELECT $1::int UNION SELECT e.category_id FROM enum_categories e JOIN children c ON e.parent_id=c.id
) SELECT EXISTS(SELECT 1 FROM children WHERE id=$2)`, id, *v.ParentID).Scan(&cycle)
			if err != nil {
				return Enum{}, err
			}
			if cycle {
				return Enum{}, fmt.Errorf("%w: cyclic enum parent", ErrConflict)
			}
		}
	}
	if id != 0 && current.EnumType != v.EnumType {
		// Values acquire a shared row lock on their enum before writing.
		var used bool
		err = tx.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM enum_value WHERE category_id=$1)", id).Scan(&used)
		if err != nil {
			return Enum{}, err
		}
		if used {
			return Enum{}, fmt.Errorf("%w: cannot change the type of a populated enum", ErrConflict)
		}
	}
	var result Enum
	if id == 0 {
		result, err = scanEnum(tx.QueryRow(ctx, "INSERT INTO enum_categories(name,short_name,ei_id,parent_id,sort_order,enum_type) VALUES($1,$2,$3,$4,$5,$6) RETURNING "+enumColumns, v.Name, v.ShortName, v.UnitID, v.ParentID, v.SortOrder, v.EnumType))
	} else {
		result, err = scanEnum(tx.QueryRow(ctx, "UPDATE enum_categories SET name=$2,short_name=$3,ei_id=$4,parent_id=$5,sort_order=$6,enum_type=$7 WHERE category_id=$1 RETURNING "+enumColumns, id, v.Name, v.ShortName, v.UnitID, v.ParentID, v.SortOrder, v.EnumType))
	}
	if err != nil {
		return Enum{}, err
	}
	if err = tx.Commit(ctx); err != nil {
		return Enum{}, enumStorageError(err, false)
	}
	return result, nil
}

func (r *EnumRepository) Delete(ctx context.Context, id int32) error {
	tag, err := r.db.Exec(ctx, "DELETE FROM enum_categories WHERE category_id=$1", id)
	if err != nil {
		return enumStorageError(err, true)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}
