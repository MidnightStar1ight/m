package catalog

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

type EnumValueRepository struct{ db *pgxpool.Pool }

func NewEnumValueRepository(db *pgxpool.Pool) *EnumValueRepository {
	return &EnumValueRepository{db: db}
}
func (r *EnumValueRepository) Get(ctx context.Context, id int32) (EnumValue, error) {
	return scanEnumValue(r.db.QueryRow(ctx, "SELECT "+enumValueColumns+" FROM enum_value WHERE value_id=$1", id))
}
func (r *EnumValueRepository) Create(ctx context.Context, v EnumValueInput) (EnumValue, error) {
	return r.save(ctx, 0, v, nil)
}
func (r *EnumValueRepository) Update(ctx context.Context, id int32, v EnumValueInput) (EnumValue, error) {
	return r.save(ctx, id, v, nil)
}
func (r *EnumValueRepository) Patch(ctx context.Context, id int32, p EnumValuePatch) (EnumValue, error) {
	return r.save(ctx, id, EnumValueInput{}, &p)
}

func (r *EnumValueRepository) save(ctx context.Context, id int32, v EnumValueInput, patch *EnumValuePatch) (EnumValue, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return EnumValue{}, err
	}
	defer tx.Rollback(ctx)
	if id != 0 {
		current, err := scanEnumValue(tx.QueryRow(ctx, "SELECT "+enumValueColumns+" FROM enum_value WHERE value_id=$1 FOR UPDATE", id))
		if err != nil {
			return EnumValue{}, err
		}
		if patch != nil {
			v, err = patch.Apply(current.EnumValueInput)
			if err != nil {
				return EnumValue{}, err
			}
		}
	}
	if err = v.Validate(); err != nil {
		return EnumValue{}, err
	}
	var kind string
	// Share the enum lock with other value writers but exclude enum type changes.
	err = tx.QueryRow(ctx, "SELECT COALESCE(enum_type,'') FROM enum_categories WHERE category_id=$1 FOR SHARE", *v.EnumID).Scan(&kind)
	if err != nil {
		if enumStorageError(err, false) == ErrNotFound {
			return EnumValue{}, invalid("enum_id does not exist")
		}
		return EnumValue{}, err
	}
	if err = v.ValidateForType(kind); err != nil {
		return EnumValue{}, err
	}
	var result EnumValue
	if id == 0 {
		result, err = scanEnumValue(tx.QueryRow(ctx, "INSERT INTO enum_value(name,category_id,ei_id,string_value,image_value,int_value,float_value,sort_order) VALUES($1,$2,$3,$4,$5,$6,$7,$8) RETURNING "+enumValueColumns, v.Name, v.EnumID, v.UnitID, v.StringValue, v.ImageValue, v.IntValue, v.FloatValue, v.SortOrder))
	} else {
		result, err = scanEnumValue(tx.QueryRow(ctx, "UPDATE enum_value SET name=$2,category_id=$3,ei_id=$4,string_value=$5,image_value=$6,int_value=$7,float_value=$8,sort_order=$9 WHERE value_id=$1 RETURNING "+enumValueColumns, id, v.Name, v.EnumID, v.UnitID, v.StringValue, v.ImageValue, v.IntValue, v.FloatValue, v.SortOrder))
	}
	if err != nil {
		return EnumValue{}, err
	}
	if err = tx.Commit(ctx); err != nil {
		return EnumValue{}, enumStorageError(err, false)
	}
	return result, nil
}

func (r *EnumValueRepository) Delete(ctx context.Context, id int32) error {
	tag, err := r.db.Exec(ctx, "DELETE FROM enum_value WHERE value_id=$1", id)
	if err != nil {
		return enumStorageError(err, true)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}
