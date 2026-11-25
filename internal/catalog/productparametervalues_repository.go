package catalog

import (
	"context"
	"github.com/jackc/pgx/v5/pgxpool"
)

type ProductParameterValueRepository struct{ db *pgxpool.Pool }

func NewProductParameterValueRepository(db *pgxpool.Pool) *ProductParameterValueRepository {
	return &ProductParameterValueRepository{db: db}
}
func (r *ProductParameterValueRepository) Get(ctx context.Context, id int32) (ProductParameterValue, error) {
	return scanProductParameterValue(r.db.QueryRow(ctx, "SELECT "+productparametervaluesColumns+" FROM product_parameter_value WHERE parameter_id=$1", id))
}
func (r *ProductParameterValueRepository) Create(ctx context.Context, v ProductParameterValueInput) (ProductParameterValue, error) {
	return r.save(ctx, 0, v, nil)
}
func (r *ProductParameterValueRepository) Update(ctx context.Context, id int32, v ProductParameterValueInput) (ProductParameterValue, error) {
	return r.save(ctx, id, v, nil)
}
func (r *ProductParameterValueRepository) Patch(ctx context.Context, id int32, p ProductParameterValuePatch) (ProductParameterValue, error) {
	return r.save(ctx, id, ProductParameterValueInput{}, &p)
}
func (r *ProductParameterValueRepository) save(ctx context.Context, id int32, v ProductParameterValueInput, patch *ProductParameterValuePatch) (ProductParameterValue, error) {
	tx, err := beginParameterWrite(ctx, r.db)
	if err != nil {
		return ProductParameterValue{}, err
	}
	defer tx.Rollback(ctx)
	var current ProductParameterValue
	if id != 0 {
		current, err = scanProductParameterValue(tx.QueryRow(ctx, "SELECT "+productparametervaluesColumns+" FROM product_parameter_value WHERE parameter_id=$1", id))
		if err != nil {
			return ProductParameterValue{}, err
		}
		if patch != nil {
			v, err = patch.Apply(current.ProductParameterValueInput)
			if err != nil {
				return ProductParameterValue{}, err
			}
		}
	}
	if err = v.Validate(); err != nil {
		return ProductParameterValue{}, err
	}
	if err = validateProductParameterValue(ctx, tx, id, v); err != nil {
		return ProductParameterValue{}, err
	}
	var result ProductParameterValue
	if id == 0 {
		result, err = scanProductParameterValue(tx.QueryRow(ctx, "INSERT INTO product_parameter_value(product_id,class_id,value_id,int_value,float_value,string_value,date_value) VALUES($1,$2,$3,$4,$5,$6,$7) RETURNING "+productparametervaluesColumns, v.ProductID, v.ClassID, v.EnumValueID, v.IntValue, v.FloatValue, v.StringValue, v.DateValue))
	} else {
		result, err = scanProductParameterValue(tx.QueryRow(ctx, "UPDATE product_parameter_value SET product_id=$2,class_id=$3,value_id=$4,int_value=$5,float_value=$6,string_value=$7,date_value=$8 WHERE parameter_id=$1 RETURNING "+productparametervaluesColumns, id, v.ProductID, v.ClassID, v.EnumValueID, v.IntValue, v.FloatValue, v.StringValue, v.DateValue))
	}
	if err != nil {
		return ProductParameterValue{}, err
	}
	if err = tx.Commit(ctx); err != nil {
		return ProductParameterValue{}, parameterStorageError(err, false)
	}
	return result, nil
}
func (r *ProductParameterValueRepository) Delete(ctx context.Context, id int32) error {
	tx, err := beginParameterWrite(ctx, r.db)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if err = parameterExists(ctx, tx, "product_parameter_value", "parameter_id", id); err != nil {
		return err
	}

	if _, err = tx.Exec(ctx, "DELETE FROM product_parameter_value WHERE parameter_id=$1", id); err != nil {
		return parameterStorageError(err, true)
	}
	return parameterStorageError(tx.Commit(ctx), true)
}
