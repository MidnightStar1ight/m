package catalog

import (
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

const enumColumns = "category_id,name,short_name,ei_id,parent_id,sort_order,COALESCE(enum_type,'')"
const enumValueColumns = "value_id,name,category_id,ei_id,string_value,image_value,int_value,float_value,sort_order,COALESCE(times_selected,0)"

func scanEnum(row pgx.Row) (Enum, error) {
	var v Enum
	err := row.Scan(&v.ID, &v.Name, &v.ShortName, &v.UnitID, &v.ParentID, &v.SortOrder, &v.EnumType)
	return v, enumStorageError(err, false)
}

func scanEnumValue(row pgx.Row) (EnumValue, error) {
	var v EnumValue
	err := row.Scan(&v.ID, &v.Name, &v.EnumID, &v.UnitID, &v.StringValue, &v.ImageValue, &v.IntValue, &v.FloatValue, &v.SortOrder, &v.TimesSelected)
	return v, enumStorageError(err, false)
}

func enumStorageError(err error, deleting bool) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case "23503":
			if deleting {
				return fmt.Errorf("%w: resource is in use", ErrConflict)
			}
			return invalid("referenced enum, parent or unit does not exist")
		case "23505":
			return fmt.Errorf("%w: duplicate resource", ErrConflict)
		case "23514", "23502", "22001", "22003":
			return invalid("field violates a database constraint")
		}
	}
	return err
}
