package catalog

import "time"

type ParamTypeInput struct {
	Name          string  `json:"name"`
	ShortName     *string `json:"short_name"`
	UnitID        *int32  `json:"ei_id"`
	ParentID      *int32  `json:"parent_id"`
	SortOrder     *int32  `json:"sort_order"`
	ParameterType string  `json:"parameter_type"`
}

type ParamType struct {
	ID int32 `json:"id"`
	ParamTypeInput
}

type ParamTypeNode struct {
	ParamType
	Children []*ParamTypeNode `json:"children"`
	Depth    int              `json:"depth"`
}

type ClassParameterInput struct {
	Name        string   `json:"name"`
	ShortName   *string  `json:"short_name"`
	UnitID      *int32   `json:"ei_id"`
	ParentID    *int32   `json:"parent_id"`
	SortOrder   *int32   `json:"sort_order"`
	MinValue    *float64 `json:"min_value"`
	MaxValue    *float64 `json:"max_value"`
	IsRequired  bool     `json:"is_required"`
	ParameterID *int32   `json:"parameter_id"`
	CategoryID  *int32   `json:"category_id"`
	EnumID      *int32   `json:"enum_id"`
}

type ClassParameter struct {
	ID int32 `json:"id"`
	ClassParameterInput
}

type ClassParameterNode struct {
	ClassParameter
	Children []*ClassParameterNode `json:"children"`
	Depth    int                   `json:"depth"`
}

type ProductParameterValueInput struct {
	ProductID   *int32     `json:"product_id"`
	ClassID     *int32     `json:"class_parameter_id"`
	EnumValueID *int32     `json:"enum_value_id"`
	IntValue    *int32     `json:"int_value"`
	FloatValue  *float64   `json:"float_value"`
	StringValue *string    `json:"string_value"`
	DateValue   *time.Time `json:"date_value"`
}

type ProductParameterValue struct {
	ID int32 `json:"id"`
	ProductParameterValueInput
}

type ClassParameterFilter struct {
	CategoryID, ParameterID *int32
	Required                *bool
	Limit, Offset           int
}
type ProductParameterValueFilter struct {
	ProductID, ClassID *int32
	Limit, Offset      int
}

// ParameterValueData is used only inside a product's atomic value replacement.
type ParameterValueData struct {
	ClassID     *int32     `json:"class_parameter_id"`
	EnumValueID *int32     `json:"enum_value_id"`
	IntValue    *int32     `json:"int_value"`
	FloatValue  *float64   `json:"float_value"`
	StringValue *string    `json:"string_value"`
	DateValue   *time.Time `json:"date_value"`
}
type ReplaceParameterValuesInput struct {
	Values []ParameterValueData `json:"values"`
}
