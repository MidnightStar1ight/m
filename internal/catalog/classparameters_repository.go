package catalog

import (
	"context"
	"fmt"
	"github.com/jackc/pgx/v5/pgxpool"
)

type ClassParameterRepository struct{ db *pgxpool.Pool }

func NewClassParameterRepository(db *pgxpool.Pool) *ClassParameterRepository {
	return &ClassParameterRepository{db: db}
}
func (r *ClassParameterRepository) Get(ctx context.Context, id int32) (ClassParameter, error) {
	return scanClassParameter(r.db.QueryRow(ctx, "SELECT "+classparametersColumns+" FROM class_parameter WHERE class_id=$1", id))
}
func (r *ClassParameterRepository) Create(ctx context.Context, v ClassParameterInput) (ClassParameter, error) {
	return r.save(ctx, 0, v, nil)
}
func (r *ClassParameterRepository) Update(ctx context.Context, id int32, v ClassParameterInput) (ClassParameter, error) {
	return r.save(ctx, id, v, nil)
}
func (r *ClassParameterRepository) Patch(ctx context.Context, id int32, p ClassParameterPatch) (ClassParameter, error) {
	return r.save(ctx, id, ClassParameterInput{}, &p)
}
func (r *ClassParameterRepository) save(ctx context.Context, id int32, v ClassParameterInput, patch *ClassParameterPatch) (ClassParameter, error) {
	tx, err := beginParameterWrite(ctx, r.db)
	if err != nil {
		return ClassParameter{}, err
	}
	defer tx.Rollback(ctx)
	var current ClassParameter
	if id != 0 {
		current, err = scanClassParameter(tx.QueryRow(ctx, "SELECT "+classparametersColumns+" FROM class_parameter WHERE class_id=$1", id))
		if err != nil {
			return ClassParameter{}, err
		}
		if patch != nil {
			v, err = patch.Apply(current.ClassParameterInput)
			if err != nil {
				return ClassParameter{}, err
			}
		}
	}
	if err = v.Validate(); err != nil {
		return ClassParameter{}, err
	}
	if err = parameterParent(ctx, tx, "class_parameter", "class_id", id, v.ParentID); err != nil {
		return ClassParameter{}, err
	}
	if err = validateClassParameter(ctx, tx, id, current, v); err != nil {
		return ClassParameter{}, err
	}
	var result ClassParameter
	if id == 0 {
		result, err = scanClassParameter(tx.QueryRow(ctx, "INSERT INTO class_parameter(name,short_name,ei_id,parent_id,sort_order,min_value,max_value,is_required,parameter_id,product_category_id,enum_category_id) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11) RETURNING "+classparametersColumns, v.Name, v.ShortName, v.UnitID, v.ParentID, v.SortOrder, v.MinValue, v.MaxValue, v.IsRequired, v.ParameterID, v.CategoryID, v.EnumID))
	} else {
		result, err = scanClassParameter(tx.QueryRow(ctx, "UPDATE class_parameter SET name=$2,short_name=$3,ei_id=$4,parent_id=$5,sort_order=$6,min_value=$7,max_value=$8,is_required=$9,parameter_id=$10,product_category_id=$11,enum_category_id=$12 WHERE class_id=$1 RETURNING "+classparametersColumns, id, v.Name, v.ShortName, v.UnitID, v.ParentID, v.SortOrder, v.MinValue, v.MaxValue, v.IsRequired, v.ParameterID, v.CategoryID, v.EnumID))
	}
	if err != nil {
		return ClassParameter{}, err
	}
	if err = tx.Commit(ctx); err != nil {
		return ClassParameter{}, parameterStorageError(err, false)
	}
	return result, nil
}
func (r *ClassParameterRepository) Delete(ctx context.Context, id int32) error {
	tx, err := beginParameterWrite(ctx, r.db)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if err = parameterExists(ctx, tx, "class_parameter", "class_id", id); err != nil {
		return err
	}
	var used bool
	if err = tx.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM class_parameter WHERE parent_id=$1 UNION ALL SELECT 1 FROM product_parameter_value WHERE class_id=$1)", id).Scan(&used); err != nil {
		return err
	}
	if used {
		return fmt.Errorf("%w: resource has children or is in use", ErrConflict)
	}

	if _, err = tx.Exec(ctx, "DELETE FROM class_parameter WHERE class_id=$1", id); err != nil {
		return parameterStorageError(err, true)
	}
	return parameterStorageError(tx.Commit(ctx), true)
}
