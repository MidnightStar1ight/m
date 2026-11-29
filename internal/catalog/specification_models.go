package catalog

import (
	"encoding/json"
	"regexp"
	"strings"
)

type SpecificationItem struct {
	ID          int32       `json:"specification_id"`
	ProductID   int32       `json:"product_id"`
	ComponentID int32       `json:"component_id"`
	Quantity    json.Number `json:"quantity"`
	ForQuantity json.Number `json:"for_quantity"`
	UnitID      int32       `json:"ei_id"`
}
type SpecificationInput struct {
	Items []SpecificationPosition `json:"items"`
}
type SpecificationPosition struct {
	ComponentID int32       `json:"component_id"`
	Quantity    json.Number `json:"quantity"`
	ForQuantity json.Number `json:"for_quantity"`
	UnitID      int32       `json:"ei_id"`
}
type BOMItem struct {
	SpecificationItem
	ComponentName      string      `json:"component_name"`
	Depth              int         `json:"depth"`
	ProductPath        []int32     `json:"product_path"`
	NormalizedQuantity json.Number `json:"normalized_quantity"`
}
type RequirementsInput struct {
	Quantity           json.Number
	GroupBy            string
	CategoryID         *int32
	IncludeDescendants bool
}
type Requirement struct {
	ComponentID   *int32      `json:"component_id,omitempty"`
	ComponentName string      `json:"component_name,omitempty"`
	CategoryID    *int32      `json:"category_id"`
	UnitID        int32       `json:"ei_id"`
	TotalQuantity json.Number `json:"total_quantity"`
}
type Requirements struct {
	Product  Product       `json:"product"`
	Quantity json.Number   `json:"quantity"`
	UnitID   int32         `json:"ei_id"`
	GroupBy  string        `json:"group_by"`
	Data     []Requirement `json:"data"`
}

// NUMERIC(20,6) inputs use decimal notation and are never converted through float64.
var quantityPattern = regexp.MustCompile(`^(0|[1-9][0-9]{0,13})(\.[0-9]{1,6})?$`)

func validQuantity(n json.Number) bool {
	s := n.String()
	return quantityPattern.MatchString(s) && strings.Trim(s, "0.") != ""
}
func (v SpecificationInput) Validate() error {
	if v.Items == nil {
		return invalid("items must be an array")
	}
	if len(v.Items) > 1000 {
		return invalid("at most 1000 positions may be replaced at once")
	}
	seen := map[int32]bool{}
	for _, p := range v.Items {
		if p.ComponentID <= 0 || p.UnitID <= 0 {
			return invalid("component_id and ei_id must be positive")
		}
		if seen[p.ComponentID] {
			return invalid("duplicate component_id")
		}
		seen[p.ComponentID] = true
		if !validQuantity(p.Quantity) || !validQuantity(p.ForQuantity) {
			return invalid("quantity and for_quantity must be positive decimals with at most 14 integer and 6 fractional digits")
		}
	}
	return nil
}
func (v RequirementsInput) Validate() error {
	if !validQuantity(v.Quantity) {
		return invalid("quantity must be a positive decimal with at most 14 integer and 6 fractional digits")
	}
	if v.GroupBy != "category" && v.GroupBy != "component" {
		return invalid("group_by must be category or component")
	}
	if v.CategoryID != nil && *v.CategoryID <= 0 {
		return invalid("category_id must be positive")
	}
	if v.IncludeDescendants && v.CategoryID == nil {
		return invalid("include_descendants requires category_id")
	}
	return nil
}
