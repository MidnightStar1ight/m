package catalog

import (
	"context"
	"fmt"
	"github.com/jackc/pgx/v5/pgxpool"
)

type ParamTypeRepository struct{ db *pgxpool.Pool }

func NewParamTypeRepository(db *pgxpool.Pool) *ParamTypeRepository {
	return &ParamTypeRepository{db: db}
}
func (r *ParamTypeRepository) Get(ctx context.Context, id int32) (ParamType, error) {
	return scanParamType(r.db.QueryRow(ctx, "SELECT "+paramtypesColumns+" FROM parameter_type WHERE parameter_id=$1", id))
}
func (r *ParamTypeRepository) Create(ctx context.Context, v ParamTypeInput) (ParamType, error) {
	return r.save(ctx, 0, v, nil)
}
func (r *ParamTypeRepository) Update(ctx context.Context, id int32, v ParamTypeInput) (ParamType, error) {
	return r.save(ctx, id, v, nil)
}
func (r *ParamTypeRepository) Patch(ctx context.Context, id int32, p ParamTypePatch) (ParamType, error) {
	return r.save(ctx, id, ParamTypeInput{}, &p)
}
func (r *ParamTypeRepository) save(ctx context.Context, id int32, v ParamTypeInput, patch *ParamTypePatch) (ParamType, error) {
	tx, err := beginParameterWrite(ctx, r.db)
	if err != nil {
		return ParamType{}, err
	}
	defer tx.Rollback(ctx)
	var current ParamType
	if id != 0 {
		current, err = scanParamType(tx.QueryRow(ctx, "SELECT "+paramtypesColumns+" FROM parameter_type WHERE parameter_id=$1", id))
		if err != nil {
			return ParamType{}, err
		}
		if patch != nil {
			v, err = patch.Apply(current.ParamTypeInput)
			if err != nil {
				return ParamType{}, err
			}
		}
	}
	if err = v.Validate(); err != nil {
		return ParamType{}, err
	}
	if err = parameterParent(ctx, tx, "parameter_type", "parameter_id", id, v.ParentID); err != nil {
		return ParamType{}, err
	}
	if id != 0 && current.ParameterType != v.ParameterType {
		var used bool
		if err = tx.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM class_parameter WHERE parameter_id=$1)", id).Scan(&used); err != nil {
			return ParamType{}, err
		}
		if used {
			return ParamType{}, fmt.Errorf("%w: type is used by class parameters", ErrConflict)
		}
	}
	var result ParamType
	if id == 0 {
		result, err = scanParamType(tx.QueryRow(ctx, "INSERT INTO parameter_type(name,short_name,ei_id,parent_id,sort_order,parameter_type) VALUES($1,$2,$3,$4,$5,$6) RETURNING "+paramtypesColumns, v.Name, v.ShortName, v.UnitID, v.ParentID, v.SortOrder, v.ParameterType))
	} else {
		result, err = scanParamType(tx.QueryRow(ctx, "UPDATE parameter_type SET name=$2,short_name=$3,ei_id=$4,parent_id=$5,sort_order=$6,parameter_type=$7 WHERE parameter_id=$1 RETURNING "+paramtypesColumns, id, v.Name, v.ShortName, v.UnitID, v.ParentID, v.SortOrder, v.ParameterType))
	}
	if err != nil {
		return ParamType{}, err
	}
	if err = tx.Commit(ctx); err != nil {
		return ParamType{}, parameterStorageError(err, false)
	}
	return result, nil
}
func (r *ParamTypeRepository) Delete(ctx context.Context, id int32) error {
	tx, err := beginParameterWrite(ctx, r.db)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if err = parameterExists(ctx, tx, "parameter_type", "parameter_id", id); err != nil {
		return err
	}
	var used bool
	if err = tx.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM parameter_type WHERE parent_id=$1 UNION ALL SELECT 1 FROM class_parameter WHERE parameter_id=$1)", id).Scan(&used); err != nil {
		return err
	}
	if used {
		return fmt.Errorf("%w: resource has children or is in use", ErrConflict)
	}

	if _, err = tx.Exec(ctx, "DELETE FROM parameter_type WHERE parameter_id=$1", id); err != nil {
		return parameterStorageError(err, true)
	}
	return parameterStorageError(tx.Commit(ctx), true)
}
