package catalog

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"github.com/jackc/pgx/v5"
	"math"
	"strings"
	"time"
)

func searchScalar(raw json.RawMessage, kind string) (any, error) {
	if len(raw) == 0 || bytes.Equal(bytes.TrimSpace(raw), []byte("null")) {
		return nil, invalid("filter value cannot be null")
	}
	switch kind {
	case "int", "enum":
		var v int32
		if err := json.Unmarshal(raw, &v); err != nil {
			return nil, invalid("integer filter value required")
		}
		if kind == "enum" && v <= 0 {
			return nil, invalid("enum value ID must be positive")
		}
		return v, nil
	case "real":
		var v float64
		if err := json.Unmarshal(raw, &v); err != nil || math.IsNaN(v) || math.IsInf(v, 0) {
			return nil, invalid("finite numeric filter value required")
		}
		return v, nil
	case "string":
		var v string
		if err := json.Unmarshal(raw, &v); err != nil {
			return nil, invalid("string filter value required")
		}
		return v, nil
	case "date":
		var v time.Time
		if err := json.Unmarshal(raw, &v); err != nil {
			return nil, invalid("RFC3339 date with timezone required")
		}
		return v, nil
	}
	return nil, invalid("unsupported parameter type")
}
func productFilterSQL(ctx context.Context, tx pgx.Tx, f ProductParameterFilter, kind string, enumID *int32, args *[]any) (string, error) {
	columns := map[string]string{"int": "v.int_value", "real": "v.float_value", "string": "v.string_value", "date": "v.date_value", "enum": "v.value_id"}
	col, ok := columns[kind]
	if !ok {
		return "", invalid("unsupported parameter type")
	}
	numeric := kind == "int" || kind == "real" || kind == "date"
	if !(f.Op == "eq" || numeric && (f.Op == "gt" || f.Op == "gte" || f.Op == "lt" || f.Op == "lte" || f.Op == "between") || kind == "string" && f.Op == "contains" || kind == "enum" && f.Op == "in") {
		return "", invalid("operator does not support this parameter type")
	}
	add := func(raw json.RawMessage) (string, any, error) {
		value, err := searchScalar(raw, kind)
		if err != nil {
			return "", nil, err
		}
		if kind == "enum" {
			var valid bool
			if err = tx.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM enum_value WHERE value_id=$1 AND category_id=$2)", value, enumID).Scan(&valid); err != nil {
				return "", nil, err
			}
			if !valid {
				return "", nil, invalid("enum value does not belong to the parameter's enum")
			}
		}
		*args = append(*args, value)
		return fmt.Sprintf("$%d", len(*args)), value, nil
	}
	if f.Op == "in" {
		placeholders := make([]string, 0, len(f.Values))
		for _, raw := range f.Values {
			p, _, err := add(raw)
			if err != nil {
				return "", err
			}
			placeholders = append(placeholders, p)
		}
		return col + " IN (" + strings.Join(placeholders, ",") + ")", nil
	}
	if f.Op == "between" {
		a, low, err := add(f.Min)
		if err != nil {
			return "", err
		}
		b, high, err := add(f.Max)
		if err != nil {
			return "", err
		}
		valid := false
		switch l := low.(type) {
		case int32:
			valid = l <= high.(int32)
		case float64:
			valid = l <= high.(float64)
		case time.Time:
			valid = !l.After(high.(time.Time))
		}
		if !valid {
			return "", invalid("min must not exceed max")
		}
		return col + " BETWEEN " + a + " AND " + b, nil
	}
	p, _, err := add(f.Value)
	if err != nil {
		return "", err
	}
	if f.Op == "contains" {
		return "strpos(lower(" + col + "),lower(" + p + "::text))>0", nil
	}
	operators := map[string]string{"eq": "=", "gt": ">", "gte": ">=", "lt": "<", "lte": "<="}
	return col + operators[f.Op] + p, nil
}
