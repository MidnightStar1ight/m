package catalog

import (
	"context"
	"fmt"
	"github.com/jackc/pgx/v5"
	"reflect"
)

func validateClassParameter(ctx context.Context, tx pgx.Tx, id int32, old ClassParameter, v ClassParameterInput) error {
	var kind string
	if err := tx.QueryRow(ctx, "SELECT COALESCE(parameter_type,'') FROM parameter_type WHERE parameter_id=$1", *v.ParameterID).Scan(&kind); err != nil {
		if err == pgx.ErrNoRows {
			return invalid("parameter_id does not exist")
		}
		return err
	}
	switch kind {
	case "int", "real", "string", "date", "enum":
	default:
		return invalid("parameter_id refers to an unsupported parameter type")
	}
	if (kind == "enum") != (v.EnumID != nil) {
		return invalid("enum_id is required only for enum parameters")
	}
	if kind != "int" && kind != "real" && (v.MinValue != nil || v.MaxValue != nil) {
		return invalid("bounds are supported only for numeric parameters")
	}
	if id != 0 {
		a, b := old.ClassParameterInput, v
		a.Name = b.Name
		a.ShortName = b.ShortName
		a.ParentID = b.ParentID
		a.SortOrder = b.SortOrder
		a.IsRequired = b.IsRequired
		if !reflect.DeepEqual(a, b) {
			var used bool
			if err := tx.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM product_parameter_value WHERE class_id=$1)", id).Scan(&used); err != nil {
				return err
			}
			if used {
				return fmt.Errorf("%w: cannot change constraints of a parameter with values", ErrConflict)
			}
		}
	}
	return nil
}
func validateProductParameterValue(ctx context.Context, tx pgx.Tx, id int32, v ProductParameterValueInput) error {
	if err := v.Validate(); err != nil {
		return err
	}
	c, err := scanClassParameter(tx.QueryRow(ctx, "SELECT "+classparametersColumns+" FROM class_parameter WHERE class_id=$1", *v.ClassID))
	if err != nil {
		if err == ErrNotFound {
			return invalid("class_parameter_id does not exist")
		}
		return err
	}
	var category *int32
	if err = tx.QueryRow(ctx, "SELECT category_id FROM product WHERE product_id=$1 FOR SHARE", *v.ProductID).Scan(&category); err != nil {
		if err == pgx.ErrNoRows {
			return invalid("product_id does not exist")
		}
		return err
	}
	if category == nil || c.CategoryID == nil || *category != *c.CategoryID {
		return invalid("parameter must belong to the product's exact category; inheritance is not enabled")
	}
	var kind string
	if err = tx.QueryRow(ctx, "SELECT COALESCE(parameter_type,'') FROM parameter_type WHERE parameter_id=$1", c.ParameterID).Scan(&kind); err != nil {
		if err == pgx.ErrNoRows {
			return invalid("parameter has no valid type")
		}
		return err
	}
	switch kind {
	case "int":
		if v.IntValue == nil {
			return invalid("int_value required")
		}
	case "real":
		if v.FloatValue == nil {
			return invalid("float_value required")
		}
	case "string":
		if v.StringValue == nil {
			return invalid("string_value required")
		}
	case "date":
		if v.DateValue == nil {
			return invalid("date_value required")
		}
	case "enum":
		if v.EnumValueID == nil {
			return invalid("enum_value_id required")
		}
		var enumID *int32
		if err = tx.QueryRow(ctx, "SELECT category_id FROM enum_value WHERE value_id=$1 FOR SHARE", *v.EnumValueID).Scan(&enumID); err != nil {
			if err == pgx.ErrNoRows {
				return invalid("enum_value_id does not exist")
			}
			return err
		}
		if enumID == nil || c.EnumID == nil || *enumID != *c.EnumID {
			return invalid("value does not belong to the parameter's enum")
		}
	default:
		return invalid("unsupported parameter type")
	}
	if kind == "int" || kind == "real" {
		var n float64
		if kind == "int" {
			n = float64(*v.IntValue)
		} else {
			n = *v.FloatValue
		}
		if c.MinValue != nil && n < *c.MinValue || c.MaxValue != nil && n > *c.MaxValue {
			return invalid("value is outside the parameter bounds")
		}
	}
	var duplicate bool
	if err = tx.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM product_parameter_value WHERE product_id=$1 AND class_id=$2 AND parameter_id<>$3)", *v.ProductID, *v.ClassID, id).Scan(&duplicate); err != nil {
		return err
	}
	if duplicate {
		return fmt.Errorf("%w: product already has a value for this parameter", ErrConflict)
	}
	return nil
}
