package catalog

import (
	"errors"
	"fmt"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"math"
	"strings"
	"unicode/utf8"
)

const productColumns = "p.product_id,p.name,COALESCE(p.short_name,''),COALESCE(p.description,''),p.category_id,p.ei_id,p.base_product_id,p.previous_version_id,p.created_at,p.frozen_at,p.change_description"

func productTargets(p *Product) []any {
	return []any{&p.ID, &p.Name, &p.ShortName, &p.Description, &p.CategoryID, &p.UnitID, &p.BaseProductID, &p.PreviousVersionID, &p.CreatedAt, &p.FrozenAt, &p.ChangeDescription}
}
func scanProduct(row pgx.Row) (Product, error) {
	var p Product
	err := row.Scan(productTargets(&p)...)
	return p, productStorageError(err, false)
}
func productStorageError(err error, deleting bool) error {
	var p *pgconn.PgError
	if errors.As(err, &p) {
		switch p.Code {
		case "P0002":
			return fmt.Errorf("%w: %s", ErrNotFound, p.Message)
		case "40001", "40P01":
			return fmt.Errorf("%w: concurrent product change; retry the request", ErrConflict)
		case "23514":
			if strings.Contains(p.Message, "frozen") || strings.Contains(p.Message, "cannot be changed") ||
				p.Message == "route contains operations disconnected from its final result" ||
				p.Message == "manufacturing operation needs input resources" {
				return fmt.Errorf("%w: %s", ErrConflict, p.Message)
			}
		}
	}
	return enumStorageError(err, deleting)
}

// ProductInput contains only fields editable by the client. Origin and timestamps
// are managed exclusively by the version/modification/freeze operations.
type ProductInput struct {
	// Legacy clients may send id; POST ignores it and PUT uses the path ID.
	ID          int32  `json:"id,omitempty"`
	Name        string `json:"name"`
	ShortName   string `json:"short_name"`
	Description string `json:"description"`
	CategoryID  *int32 `json:"category_id"`
	UnitID      *int32 `json:"ei_id"`
}

func (v ProductInput) Product() Product {
	return Product{Name: v.Name, ShortName: v.ShortName, Description: v.Description, CategoryID: v.CategoryID, UnitID: v.UnitID}
}
func ValidateProduct(p Product) error {
	if strings.TrimSpace(p.Name) == "" || utf8.RuneCountInString(p.Name) > 50 {
		return invalid("name must contain 1 to 50 characters")
	}
	if utf8.RuneCountInString(p.ShortName) > 20 {
		return invalid("short_name must contain at most 20 characters")
	}
	if (p.CategoryID != nil && *p.CategoryID <= 0) || (p.UnitID != nil && *p.UnitID <= 0) {
		return invalid("category_id and ei_id must be positive")
	}
	return nil
}
func ValidateProductPatch(fields map[string]any) error {
	if len(fields) == 0 {
		return invalid("patch must not be empty")
	}
	for key, value := range fields {
		switch key {
		case "name", "short_name", "description":
			s, ok := value.(string)
			if !ok {
				return invalid(key + " must be a string")
			}
			if key == "name" && (strings.TrimSpace(s) == "" || utf8.RuneCountInString(s) > 50) {
				return invalid("invalid name")
			}
			if key == "short_name" && utf8.RuneCountInString(s) > 20 {
				return invalid("short_name is too long")
			}
		case "ei_id", "category_id":
			if value == nil {
				continue
			}
			n, ok := value.(float64)
			if !ok || n < 1 || n > math.MaxInt32 || math.Trunc(n) != n {
				return invalid(key + " must be a positive integer or null")
			}
		default:
			return invalid("unknown or read-only field: " + key)
		}
	}
	return nil
}
