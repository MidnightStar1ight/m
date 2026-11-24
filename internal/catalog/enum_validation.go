package catalog

import (
	"errors"
	"fmt"
	"math"
	"strings"
	"unicode/utf8"
)

var ErrInvalid = errors.New("invalid input")

func invalid(message string) error { return fmt.Errorf("%w: %s", ErrInvalid, message) }

func validName(name string) error {
	if strings.TrimSpace(name) == "" || utf8.RuneCountInString(name) > 50 {
		return invalid("name must contain 1 to 50 characters")
	}
	return nil
}

func validID(id *int32) bool { return id == nil || *id > 0 }

func (v EnumInput) Validate() error {
	if err := validName(v.Name); err != nil {
		return err
	}
	if v.ShortName != nil && utf8.RuneCountInString(*v.ShortName) > 20 {
		return invalid("short_name must not exceed 20 characters")
	}
	if !validID(v.UnitID) || !validID(v.ParentID) {
		return invalid("ei_id and parent_id must be positive or null")
	}
	switch v.EnumType {
	case "string", "integer", "float", "image":
	default:
		return invalid("enum_type must be string, integer, float or image")
	}
	return nil
}

func (v EnumValueInput) validateFields() error {
	if err := validName(v.Name); err != nil {
		return err
	}
	if v.EnumID == nil || *v.EnumID <= 0 {
		return invalid("enum_id is required and must be positive")
	}
	if !validID(v.UnitID) {
		return invalid("ei_id must be positive or null")
	}
	if v.StringValue != nil && utf8.RuneCountInString(*v.StringValue) > 20 {
		return invalid("string_value must not exceed 20 characters")
	}
	if v.ImageValue != nil && strings.TrimSpace(*v.ImageValue) == "" {
		return invalid("image_value must not be blank")
	}
	if v.FloatValue != nil && (math.IsNaN(*v.FloatValue) || math.IsInf(*v.FloatValue, 0)) {
		return invalid("float_value must be finite")
	}
	return nil
}

func (v EnumValueInput) Validate() error {
	if err := v.validateFields(); err != nil {
		return err
	}
	count := 0
	if v.StringValue != nil {
		count++
	}
	if v.ImageValue != nil {
		count++
	}
	if v.IntValue != nil {
		count++
	}
	if v.FloatValue != nil {
		count++
	}
	if count != 1 {
		return invalid("exactly one value field is required")
	}
	return nil
}

func (v EnumValueInput) ValidateForType(kind string) error {
	if err := v.Validate(); err != nil {
		return err
	}
	switch {
	case kind == "string" && v.StringValue != nil,
		kind == "integer" && v.IntValue != nil,
		kind == "float" && v.FloatValue != nil,
		kind == "image" && v.ImageValue != nil:
		return nil
	default:
		return invalid("value field does not match enum_type")
	}
}
