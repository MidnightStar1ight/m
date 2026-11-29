package catalog

import (
	"context"
	"errors"
	"fmt"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

func parameterStorageError(err error, deleting bool) error {
	var p *pgconn.PgError
	if errors.As(err, &p) && p.Code == "23503" && !deleting {
		return invalid("referenced parameter, category, product, enum value or unit does not exist")
	}
	return productStorageError(err, deleting)
}

// Serialize lab3 writes and the checks preceding them.
// The product lock comes first to avoid deadlocks with product deletion cascades.
// SHARE ROW EXCLUSIVE also serializes writers before lab5 triggers update product;
// SHARE would allow competing writers to hold locks that prevent that update.
// These locks reduce write concurrency; arbitrary SQL can still bypass API validation.
func beginParameterWrite(ctx context.Context, db *pgxpool.Pool) (pgx.Tx, error) {
	tx, err := db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	if _, err = tx.Exec(ctx, "LOCK TABLE product IN SHARE ROW EXCLUSIVE MODE"); err != nil {
		tx.Rollback(ctx)
		return nil, err
	}
	if _, err = tx.Exec(ctx, "LOCK TABLE parameter_type, class_parameter, product_parameter_value IN SHARE ROW EXCLUSIVE MODE"); err != nil {
		tx.Rollback(ctx)
		return nil, err
	}
	return tx, nil
}
func parameterExists(ctx context.Context, tx pgx.Tx, table, column string, id int32) error {
	var found bool
	if err := tx.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM "+table+" WHERE "+column+"=$1)", id).Scan(&found); err != nil {
		return err
	}
	if !found {
		return ErrNotFound
	}
	return nil
}
func parameterParent(ctx context.Context, tx pgx.Tx, table, column string, id int32, parent *int32) error {
	if parent == nil {
		return nil
	}
	if err := parameterExists(ctx, tx, table, column, *parent); err != nil {
		if errors.Is(err, ErrNotFound) {
			return invalid("parent_id does not exist")
		}
		return err
	}
	var cycle bool
	err := tx.QueryRow(ctx, "WITH RECURSIVE chain(id,parent_id) AS (SELECT "+column+",parent_id FROM "+table+" WHERE "+column+"=$1 UNION SELECT e."+column+",e.parent_id FROM "+table+" e JOIN chain c ON e."+column+"=c.parent_id) SELECT EXISTS(SELECT 1 FROM chain WHERE id=$2)", *parent, id).Scan(&cycle)
	if err != nil {
		return err
	}
	if cycle {
		return fmt.Errorf("%w: cyclic parent", ErrConflict)
	}
	return nil
}

const paramtypesColumns = "parameter_id,name,short_name,ei_id,parent_id,sort_order,COALESCE(parameter_type,'')"

func scanParamType(row pgx.Row) (ParamType, error) {
	var v ParamType
	err := row.Scan(&v.ID, &v.Name, &v.ShortName, &v.UnitID, &v.ParentID, &v.SortOrder, &v.ParameterType)
	return v, parameterStorageError(err, false)
}

const classparametersColumns = "class_id,name,short_name,ei_id,parent_id,sort_order,min_value,max_value,is_required,parameter_id,product_category_id,enum_category_id"

func scanClassParameter(row pgx.Row) (ClassParameter, error) {
	var v ClassParameter
	err := row.Scan(&v.ID, &v.Name, &v.ShortName, &v.UnitID, &v.ParentID, &v.SortOrder, &v.MinValue, &v.MaxValue, &v.IsRequired, &v.ParameterID, &v.CategoryID, &v.EnumID)
	return v, parameterStorageError(err, false)
}

const productparametervaluesColumns = "parameter_id,product_id,class_id,value_id,int_value,float_value,string_value,date_value"

func scanProductParameterValue(row pgx.Row) (ProductParameterValue, error) {
	var v ProductParameterValue
	err := row.Scan(&v.ID, &v.ProductID, &v.ClassID, &v.EnumValueID, &v.IntValue, &v.FloatValue, &v.StringValue, &v.DateValue)
	return v, parameterStorageError(err, false)
}
