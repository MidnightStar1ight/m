package catalog

import (
	"math"
	"unicode/utf8"
)

func finite(v *float64) bool   { return v == nil || (!math.IsNaN(*v) && !math.IsInf(*v, 0)) }
func requiredID(v *int32) bool { return v != nil && *v > 0 }
func validateParameterName(name string, short *string, unit, parent *int32) error {
	if err := validName(name); err != nil {
		return err
	}
	if short != nil && utf8.RuneCountInString(*short) > 20 {
		return invalid("short_name must not exceed 20 characters")
	}
	if !validID(unit) || !validID(parent) {
		return invalid("ei_id and parent_id must be positive or null")
	}
	return nil
}
func (v ParamTypeInput) Validate() error {
	if err := validateParameterName(v.Name, v.ShortName, v.UnitID, v.ParentID); err != nil {
		return err
	}
	switch v.ParameterType {
	case "int", "real", "string", "date", "enum":
		return nil
	}
	return invalid("parameter_type must be int, real, string, date or enum")
}
func (v ClassParameterInput) Validate() error {
	if err := validateParameterName(v.Name, v.ShortName, v.UnitID, v.ParentID); err != nil {
		return err
	}
	if !requiredID(v.ParameterID) || !requiredID(v.CategoryID) || !validID(v.EnumID) {
		return invalid("parameter_id and category_id are required positive IDs; enum_id must be positive or null")
	}
	if !finite(v.MinValue) || !finite(v.MaxValue) {
		return invalid("bounds must be finite")
	}
	if v.MinValue != nil && v.MaxValue != nil && *v.MinValue > *v.MaxValue {
		return invalid("min_value must not exceed max_value")
	}
	return nil
}
func (v ProductParameterValueInput) validateFields() error {
	if !requiredID(v.ProductID) || !requiredID(v.ClassID) || !validID(v.EnumValueID) {
		return invalid("product_id and class_parameter_id are required positive IDs; enum_value_id must be positive or null")
	}
	if !finite(v.FloatValue) {
		return invalid("float_value must be finite")
	}
	if v.StringValue != nil && utf8.RuneCountInString(*v.StringValue) > 50 {
		return invalid("string_value must not exceed 50 characters")
	}
	return nil
}
func (v ProductParameterValueInput) Validate() error {
	if err := v.validateFields(); err != nil {
		return err
	}
	count := 0
	if v.IntValue != nil {
		count++
	}
	if v.FloatValue != nil {
		count++
	}
	if v.StringValue != nil {
		count++
	}
	if v.DateValue != nil {
		count++
	}
	if v.EnumValueID != nil {
		count++
	}
	if count != 1 {
		return invalid("exactly one value field is required")
	}
	return nil
}
