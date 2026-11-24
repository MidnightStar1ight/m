package catalog

import "encoding/json"

// PatchField distinguishes an omitted field from an explicit JSON null.
type PatchField[T any] struct {
	Present bool
	Value   *T
}

func (f *PatchField[T]) UnmarshalJSON(data []byte) error {
	f.Present = true
	return json.Unmarshal(data, &f.Value)
}

type EnumPatch struct {
	Name      PatchField[string] `json:"name"`
	ShortName PatchField[string] `json:"short_name"`
	UnitID    PatchField[int32]  `json:"ei_id"`
	ParentID  PatchField[int32]  `json:"parent_id"`
	SortOrder PatchField[int32]  `json:"sort_order"`
	EnumType  PatchField[string] `json:"enum_type"`
}

func (p EnumPatch) Apply(v EnumInput) (EnumInput, error) {
	if !p.Name.Present && !p.ShortName.Present && !p.UnitID.Present && !p.ParentID.Present && !p.SortOrder.Present && !p.EnumType.Present {
		return v, invalid("patch must contain at least one writable field")
	}
	if p.Name.Present {
		if p.Name.Value == nil {
			return v, invalid("name cannot be null")
		}
		v.Name = *p.Name.Value
	}
	if p.ShortName.Present {
		v.ShortName = p.ShortName.Value
	}
	if p.UnitID.Present {
		v.UnitID = p.UnitID.Value
	}
	if p.ParentID.Present {
		v.ParentID = p.ParentID.Value
	}
	if p.SortOrder.Present {
		v.SortOrder = p.SortOrder.Value
	}
	if p.EnumType.Present {
		if p.EnumType.Value == nil {
			return v, invalid("enum_type cannot be null")
		}
		v.EnumType = *p.EnumType.Value
	}
	return v, nil
}

func (p EnumPatch) Validate() error {
	v, err := p.Apply(EnumInput{Name: "valid", EnumType: "string"})
	if err != nil {
		return err
	}
	return v.Validate()
}

type EnumValuePatch struct {
	Name        PatchField[string]  `json:"name"`
	EnumID      PatchField[int32]   `json:"enum_id"`
	UnitID      PatchField[int32]   `json:"ei_id"`
	StringValue PatchField[string]  `json:"string_value"`
	ImageValue  PatchField[string]  `json:"image_value"`
	IntValue    PatchField[int32]   `json:"int_value"`
	FloatValue  PatchField[float64] `json:"float_value"`
	SortOrder   PatchField[int32]   `json:"sort_order"`
}

func (p EnumValuePatch) Apply(v EnumValueInput) (EnumValueInput, error) {
	if !p.Name.Present && !p.EnumID.Present && !p.UnitID.Present && !p.StringValue.Present && !p.ImageValue.Present && !p.IntValue.Present && !p.FloatValue.Present && !p.SortOrder.Present {
		return v, invalid("patch must contain at least one writable field")
	}
	if p.Name.Present {
		if p.Name.Value == nil {
			return v, invalid("name cannot be null")
		}
		v.Name = *p.Name.Value
	}
	if p.EnumID.Present {
		if p.EnumID.Value == nil {
			return v, invalid("enum_id cannot be null")
		}
		v.EnumID = p.EnumID.Value
	}
	if p.UnitID.Present {
		v.UnitID = p.UnitID.Value
	}
	if p.StringValue.Present {
		v.StringValue = p.StringValue.Value
	}
	if p.ImageValue.Present {
		v.ImageValue = p.ImageValue.Value
	}
	if p.IntValue.Present {
		v.IntValue = p.IntValue.Value
	}
	if p.FloatValue.Present {
		v.FloatValue = p.FloatValue.Value
	}
	if p.SortOrder.Present {
		v.SortOrder = p.SortOrder.Value
	}
	return v, nil
}

func (p EnumValuePatch) Validate() error {
	id := int32(1)
	v, err := p.Apply(EnumValueInput{Name: "valid", EnumID: &id})
	if err != nil {
		return err
	}
	return v.validateFields()
}
