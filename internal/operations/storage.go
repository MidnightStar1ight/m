package operations

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrNotFound = errors.New("resource not found")
	ErrInvalid  = errors.New("invalid input")
	ErrConflict = errors.New("resource conflict")
)

func storageError(err error, deleting bool) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	var e *pgconn.PgError
	if errors.As(err, &e) {
		switch e.Code {
		case "P0002":
			return ErrNotFound
		case "23503":
			if deleting {
				return fmt.Errorf("%w: resource is in use", ErrConflict)
			}
			return invalid("referenced category, parent or SHD does not exist")
		case "23505":
			return fmt.Errorf("%w: duplicate resource", ErrConflict)
		case "23514":
			return fmt.Errorf("%w: %s", ErrConflict, e.Message)
		case "40001", "40P01":
			return fmt.Errorf("%w: concurrent change; retry the request", ErrConflict)
		case "23502", "22001", "22003", "22007", "22008":
			return invalid("field violates a database constraint")
		}
	}
	return err
}

func readOne[T any](row pgx.Row) (T, error) {
	var result T
	var data []byte
	if err := row.Scan(&data); err != nil {
		return result, storageError(err, false)
	}
	err := json.Unmarshal(data, &result)
	return result, err
}

// Count and page share a statement snapshot, including pages beyond the last row.
func readPage[T any](ctx context.Context, db *pgxpool.Pool, query, order string, f Filter, args ...any) (Page[T], error) {
	result := Page[T]{Data: []T{}, Pagination: Pagination{Page: f.Offset/f.Limit + 1, Limit: f.Limit}}
	n := len(args)
	args = append(args, f.Limit, f.Offset)
	sql := fmt.Sprintf("WITH matched AS MATERIALIZED (%s), page AS (SELECT * FROM matched ORDER BY %s LIMIT $%d OFFSET $%d) SELECT (SELECT count(*) FROM matched), COALESCE((SELECT jsonb_agg(to_jsonb(p) ORDER BY %s) FROM page p),'[]'::jsonb)", query, order, n+1, n+2, order)
	var data []byte
	err := db.QueryRow(ctx, sql, args...).Scan(&result.Pagination.Total, &data)
	if err != nil {
		return result, storageError(err, false)
	}
	err = json.Unmarshal(data, &result.Data)
	return result, err
}

func readList[T any](ctx context.Context, db *pgxpool.Pool, query string, args ...any) ([]T, error) {
	rows, err := db.Query(ctx, "SELECT to_jsonb(t) FROM ("+query+") t", args...)
	if err != nil {
		return nil, storageError(err, false)
	}
	defer rows.Close()
	result := make([]T, 0)
	for rows.Next() {
		v, err := readOne[T](rows)
		if err != nil {
			return nil, err
		}
		result = append(result, v)
	}
	return result, storageError(rows.Err(), false)
}

func deleteRecord(ctx context.Context, db *pgxpool.Pool, table, key string, id int32) error {
	result, err := db.Exec(ctx, "DELETE FROM "+table+" WHERE "+key+"=$1", id)
	if err != nil {
		return storageError(err, true)
	}
	if result.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}
