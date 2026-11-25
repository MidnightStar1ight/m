package catalog

import "encoding/json"

type ProductParameterFilter struct {
	ClassID int32             `json:"class_parameter_id"`
	Op      string            `json:"op"`
	Value   json.RawMessage   `json:"value,omitempty"`
	Values  []json.RawMessage `json:"values,omitempty"`
	Min     json.RawMessage   `json:"min,omitempty"`
	Max     json.RawMessage   `json:"max,omitempty"`
}
type ProductSearchInput struct {
	CategoryID         *int32                   `json:"category_id"`
	IncludeDescendants bool                     `json:"include_descendants"`
	Search             string                   `json:"search"`
	Filters            []ProductParameterFilter `json:"filters"`
	Page               *int                     `json:"page"`
	Limit              *int                     `json:"limit"`
}

func (v ProductSearchInput) Pagination() (int, int, error) {
	page, limit := 1, 20
	if v.Page != nil {
		page = *v.Page
	}
	if v.Limit != nil {
		limit = *v.Limit
	}
	if page < 1 || limit < 1 || limit > 100 || (page-1) > int(^uint(0)>>1)/limit {
		return 0, 0, invalid("invalid pagination")
	}
	return limit, (page - 1) * limit, nil
}
func (v ProductSearchInput) Validate() error {
	if !validID(v.CategoryID) || v.IncludeDescendants && v.CategoryID == nil {
		return invalid("include_descendants requires a positive category_id")
	}
	if _, _, err := v.Pagination(); err != nil {
		return err
	}
	if len(v.Filters) > 32 {
		return invalid("at most 32 filters are supported")
	}
	for _, f := range v.Filters {
		if f.ClassID < 1 {
			return invalid("class_parameter_id must be positive")
		}
		switch f.Op {
		case "eq", "gt", "gte", "lt", "lte", "contains":
			if len(f.Value) == 0 || len(f.Values) != 0 || len(f.Min) != 0 || len(f.Max) != 0 {
				return invalid("operator requires value only")
			}
		case "between":
			if len(f.Min) == 0 || len(f.Max) == 0 || len(f.Value) != 0 || len(f.Values) != 0 {
				return invalid("between requires min and max only")
			}
		case "in":
			if len(f.Values) < 1 || len(f.Values) > 100 || len(f.Value) != 0 || len(f.Min) != 0 || len(f.Max) != 0 {
				return invalid("in requires 1 to 100 values only")
			}
		default:
			return invalid("unsupported operator")
		}
	}
	return nil
}
