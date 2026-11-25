package catalog

import "time"

type ProductParameterValuePatch struct {
	ProductID   PatchField[int32]     `json:"product_id"`
	ClassID     PatchField[int32]     `json:"class_parameter_id"`
	EnumValueID PatchField[int32]     `json:"enum_value_id"`
	IntValue    PatchField[int32]     `json:"int_value"`
	FloatValue  PatchField[float64]   `json:"float_value"`
	StringValue PatchField[string]    `json:"string_value"`
	DateValue   PatchField[time.Time] `json:"date_value"`
}

func (p ProductParameterValuePatch) Apply(v ProductParameterValueInput) (ProductParameterValueInput, error) {
	if !p.ProductID.Present && !p.ClassID.Present && !p.EnumValueID.Present && !p.IntValue.Present && !p.FloatValue.Present && !p.StringValue.Present && !p.DateValue.Present {
		return v, invalid("patch must contain at least one writable field")
	}
	if p.ProductID.Present {
		if p.ProductID.Value == nil {
			return v, invalid("product_id cannot be null")
		}
		v.ProductID = p.ProductID.Value
	}
	if p.ClassID.Present {
		if p.ClassID.Value == nil {
			return v, invalid("class_parameter_id cannot be null")
		}
		v.ClassID = p.ClassID.Value
	}
	if p.EnumValueID.Present {
		v.EnumValueID = p.EnumValueID.Value
	}
	if p.IntValue.Present {
		v.IntValue = p.IntValue.Value
	}
	if p.FloatValue.Present {
		v.FloatValue = p.FloatValue.Value
	}
	if p.StringValue.Present {
		v.StringValue = p.StringValue.Value
	}
	if p.DateValue.Present {
		v.DateValue = p.DateValue.Value
	}
	return v, nil
}
func (p ProductParameterValuePatch) Validate() error {
	id := int32(1)
	v, err := p.Apply(ProductParameterValueInput{ProductID: &id, ClassID: &id})
	if err != nil {
		return err
	}
	return v.validateFields()
}
