package technology

import (
	"encoding/json"
	"regexp"
	"strings"
)

type Input struct {
	ProductID   int32       `json:"input_product_id"`
	Num         int32       `json:"input_num"`
	Quantity    json.Number `json:"quantity"`
	ForQuantity json.Number `json:"for_quantity"`
}
type OperationFields struct {
	Num             int32       `json:"num"`
	CategoryID      int32       `json:"operation_category_id"`
	ProfessionID    *int32      `json:"profession_category_id"`
	GRCID           *int32      `json:"grc_id"`
	QualificationID *int32      `json:"qualification_id"`
	IsPurchase      bool        `json:"is_purchase"`
	SetupTime       json.Number `json:"setup_time"`
	RunTime         json.Number `json:"run_time"`
}
type Position struct {
	OperationFields
	Inputs []Input `json:"inputs"`
}
type Operation struct {
	TMID      int32 `json:"tm_id"`
	ProductID int32 `json:"product_id"`
	Position
}
type RouteInput struct {
	Operations []Position `json:"operations"`
}
type Expanded struct {
	TMID      int32 `json:"tm_id"`
	ProductID int32 `json:"product_id"`
	OperationFields
	Depth    int         `json:"depth"`
	Path     []int32     `json:"tm_path"`
	Quantity json.Number `json:"normalized_quantity"`
}
type Material struct {
	ProductID int32       `json:"product_id"`
	UnitID    int32       `json:"ei_id"`
	Quantity  json.Number `json:"total_quantity"`
}
type Labor struct {
	ProfessionID    int32       `json:"profession_category_id"`
	QualificationID int32       `json:"qualification_id"`
	Time            json.Number `json:"total_time"`
}
type Materials struct {
	ProductID int32       `json:"product_id"`
	TMID      *int32      `json:"tm_id,omitempty"`
	Quantity  json.Number `json:"quantity"`
	UnitID    int32       `json:"ei_id"`
	Data      []Material  `json:"data"`
}
type LaborResult struct {
	ProductID int32       `json:"product_id"`
	Quantity  json.Number `json:"quantity"`
	TimeUnit  string      `json:"time_unit"`
	Data      []Labor     `json:"data"`
}

// Match NUMERIC(20,6) exactly; no rounding through float64 or implicit exponent conversion.
var decimalPattern = regexp.MustCompile(`^(0|[1-9][0-9]{0,13})(\.[0-9]{1,6})?$`)

func decimal(n json.Number, positive bool) bool {
	return decimalPattern.MatchString(n.String()) && (!positive || strings.Trim(n.String(), "0.") != "")
}
func ValidateQuantity(n json.Number) error {
	if !decimal(n, true) {
		return invalid("quantity must be a positive decimal with at most 14 integer and 6 fractional digits")
	}
	return nil
}
func (v RouteInput) Validate() error {
	if v.Operations == nil {
		return invalid("operations must be an array")
	}
	if len(v.Operations) > 1000 {
		return invalid("at most 1000 operations allowed")
	}
	seen := map[int32]bool{}
	edges := 0
	for _, p := range v.Operations {
		if p.Num <= 0 || p.CategoryID <= 0 {
			return invalid("num and operation_category_id must be positive")
		}
		if seen[p.Num] {
			return invalid("duplicate operation num")
		}
		seen[p.Num] = true
		if !decimal(p.SetupTime, false) || !decimal(p.RunTime, false) {
			return invalid("times must be nonnegative NUMERIC(20,6) decimals")
		}
		if p.IsPurchase {
			if p.ProfessionID != nil || p.GRCID != nil || p.QualificationID != nil || decimal(p.SetupTime, true) || decimal(p.RunTime, true) || len(p.Inputs) > 0 {
				return invalid("purchase operations cannot have labor, GRC, profession, qualification or inputs")
			}
		} else {
			for _, id := range []*int32{p.ProfessionID, p.GRCID, p.QualificationID} {
				if id == nil || *id <= 0 {
					return invalid("manufacturing requires positive profession_category_id, grc_id and qualification_id")
				}
			}
		}
		inputs := map[[2]int32]bool{}
		for _, i := range p.Inputs {
			edges++
			if edges > 10000 {
				return invalid("at most 10000 inputs allowed")
			}
			if i.ProductID <= 0 || i.Num <= 0 {
				return invalid("input product and num must be positive")
			}
			key := [2]int32{i.ProductID, i.Num}
			if inputs[key] {
				return invalid("duplicate input position")
			}
			inputs[key] = true
			if !decimal(i.Quantity, true) || !decimal(i.ForQuantity, true) {
				return invalid("input quantities must be positive NUMERIC(20,6) decimals")
			}
		}
	}
	return nil
}
