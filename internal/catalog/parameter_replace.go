package catalog

import (
	"context"
	"fmt"
)

func (r *ProductParameterValueRepository) ReplaceForProduct(ctx context.Context, id int32, input ReplaceParameterValuesInput) ([]ProductParameterValue, error) {
	if input.Values == nil {
		return nil, invalid("values must be an array")
	}
	if len(input.Values) > 100 {
		return nil, invalid("at most 100 values may be replaced at once")
	}
	tx, err := beginParameterWrite(ctx, r.db)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)
	if _, err = lockProductDraft(ctx, tx, id); err != nil {
		return nil, err
	}
	var category *int32
	if err = tx.QueryRow(ctx, "SELECT category_id FROM product WHERE product_id=$1 FOR SHARE", id).Scan(&category); err != nil {
		return nil, parameterStorageError(err, false)
	}
	// This endpoint explicitly replaces every existing value, including legacy unassigned rows.
	if _, err = tx.Exec(ctx, "DELETE FROM product_parameter_value WHERE product_id=$1", id); err != nil {
		return nil, parameterStorageError(err, false)
	}
	result := make([]ProductParameterValue, 0, len(input.Values))
	for _, data := range input.Values {
		v := ProductParameterValueInput{ProductID: &id, ClassID: data.ClassID, EnumValueID: data.EnumValueID, IntValue: data.IntValue, FloatValue: data.FloatValue, StringValue: data.StringValue, DateValue: data.DateValue}
		if err = validateProductParameterValue(ctx, tx, 0, v); err != nil {
			return nil, err
		}
		value, err := scanProductParameterValue(tx.QueryRow(ctx, "INSERT INTO product_parameter_value(product_id,class_id,value_id,int_value,float_value,string_value,date_value) VALUES($1,$2,$3,$4,$5,$6,$7) RETURNING "+productparametervaluesColumns, id, v.ClassID, v.EnumValueID, v.IntValue, v.FloatValue, v.StringValue, v.DateValue))
		if err != nil {
			return nil, err
		}
		result = append(result, value)
	}
	var missing bool
	if err = tx.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM class_parameter c WHERE c.product_category_id=$1 AND c.is_required AND NOT EXISTS(SELECT 1 FROM product_parameter_value v WHERE v.product_id=$2 AND v.class_id=c.class_id))", category, id).Scan(&missing); err != nil {
		return nil, err
	}
	if missing {
		return nil, fmt.Errorf("%w: required parameters are missing", ErrInvalid)
	}
	if err = tx.Commit(ctx); err != nil {
		return nil, parameterStorageError(err, false)
	}
	return result, nil
}
